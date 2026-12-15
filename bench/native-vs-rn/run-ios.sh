#!/usr/bin/env bash
# run-ios.sh builds both apps for the iOS Simulator (Release), installs
# them on the simulator SIM_UDID, and measures them the same way. Results:
# results/ios/*.jsonl, then summarize.py.
#
#   bench/native-vs-rn/run-ios.sh
#   SKIP_BUILD=1 COLD_RUNS=20 SCENARIO_RUNS=5 bench/native-vs-rn/run-ios.sh
set -euo pipefail
source "$(dirname "$0")/env.sh"
export LANG=en_US.UTF-8

COLD_RUNS="${COLD_RUNS:-12}"
SCENARIO_RUNS="${SCENARIO_RUNS:-3}"
OUT="$RESULTS/ios"
mkdir -p "$OUT"
TERN=land.tern.spike.nativetodo
RN=land.tern.bench.rntodo
DRIVER="$(dirname "$0")/ios-driver"

xcrun simctl boot "$SIM_UDID" 2>/dev/null || true
if [ -z "${SKIP_BUILD:-}" ]; then
	"$(dirname "$0")/build.sh" ios
fi
(cd "$DRIVER" && xcodegen generate >/dev/null && xcodebuild -project BenchDriver.xcodeproj -scheme BenchDriver \
	-sdk iphonesimulator -destination "id=$SIM_UDID" -derivedDataPath "$DERIVED/driver" \
	SYMROOT="$DERIVED/driver/products" OBJROOT="$DERIVED/driver/obj" build-for-testing >"$TMPDIR/driver-build.log" 2>&1) ||
	{ tail -20 "$TMPDIR/driver-build.log"; exit 1; }
xcrun simctl install "$SIM_UDID" "$TERN_APP/dist/ios/iphonesimulator/Todos.app"
xcrun simctl install "$SIM_UDID" "$DERIVED/rn/products/Release-iphonesimulator/RNTodo.app"
xcrun simctl ui "$SIM_UDID" appearance light

probe_log() { echo "$(xcrun simctl get_app_container "$SIM_UDID" "$1" data)/Documents/probe.jsonl"; }

# Cold starts: the probe's first frame that shows the status line, since the
# process started, and since the launch command (simctl launch, measured on
# the Mac's clock, which the simulator shares). Memory 3 s later.
cold() { # BUNDLE ARGS LABEL
	local f="$OUT/cold-$1-$3.jsonl"
	: > "$f"
	xcrun simctl terminate "$SIM_UDID" "$1" 2>/dev/null || true
	xcrun simctl launch "$SIM_UDID" "$1" -probe $2 >/dev/null # warm-up
	sleep 3
	for i in $(seq 1 "$COLD_RUNS"); do
		xcrun simctl terminate "$SIM_UDID" "$1" 2>/dev/null || true
		sleep 1
		t0=$(python3 -c 'import time; print(time.time())')
		out=$(xcrun simctl launch "$SIM_UDID" "$1" -probe $2)
		pid=${out##*: }
		sleep 4
		log=$(probe_log "$1")
		first=$(grep '"first_frame"' "$log" | head -1)
		idle=$(grep '"idle"' "$log" | head -1)
		fp=$(footprint -p "$pid" 2>/dev/null | sed -n 's/.*Footprint: \([0-9.]*\) \([KMG]B\).*/\1 \2/p' | head -1)
		python3 - "$first" "$idle" "$t0" "$i" "$3" "$1" "$fp" >> "$f" <<'PY'
import json, sys
first, idle, t0, run, label, app, fp = sys.argv[1:]
p = json.loads(first) if first else {}
m = json.loads(idle) if idle else {}
v, unit = (fp.split() + ["", ""])[:2] if fp else ("", "")
ext = float(v) * {"KB": 1 / 1024, "MB": 1, "GB": 1024}.get(unit, 0) if v else None
print(json.dumps({"run": int(run), "label": label, "app": app, "probe": p,
    "launch_to_frame_ms": (p["wall"] - float(t0)) * 1000 if p else None,
    "footprint_mb": m.get("footprint_mb"), "footprint_cli_mb": ext}))
PY
		echo "  $1 $3 run $i: $(tail -1 "$f" | cut -c1-160)"
	done
}

scenario() { # BUNDLE RUN
	xcrun simctl terminate "$SIM_UDID" "$1" 2>/dev/null || true
	TEST_RUNNER_BENCH_BUNDLE="$1" TEST_RUNNER_BENCH_ARGS="-probe -todos 500 -probe-type Hallo_Welt,_1000_Zeilen" \
		xcodebuild test-without-building -xctestrun "$(ls "$DERIVED"/driver/products/*.xctestrun | head -1)" \
		-destination "id=$SIM_UDID" -derivedDataPath "$DERIVED/driver" >"$TMPDIR/drive-$1.log" 2>&1 ||
		{ grep -E "error|failed" "$TMPDIR/drive-$1.log" | head -5; }
	cp "$(probe_log "$1")" "$OUT/scenario-$1-$2.jsonl"
	xcrun simctl terminate "$SIM_UDID" "$1" 2>/dev/null || true
}

for app in $TERN $RN; do
	echo "cold starts: $app"
	cold "$app" "" default
	cold "$app" "-todos 500 -tab rows" rows
done
for run in $(seq 1 "$SCENARIO_RUNS"); do
	for app in $TERN $RN; do
		echo "scenario $run: $app"
		scenario "$app" "$run"
	done
done
python3 "$(dirname "$0")/summarize.py" ios

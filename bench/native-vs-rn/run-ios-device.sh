#!/usr/bin/env bash
# run-ios-device.sh builds both apps as signed Release builds for an iPhone,
# installs them with devicectl and measures them as run-ios.sh does on the
# Simulator: cold starts (the probe's first frame since the process
# started, and the footprint 3 s later) and the XCUITest scenario. Results:
# results/ios-device/*.jsonl, results/ios-device-build.json, then
# summarize.py ios-device.
#
#   DEVICE=<udid> TEAM=<team id> bench/native-vs-rn/run-ios-device.sh
#
# Only the two apps (land.tern.spike.nativetodo, land.tern.bench.rntodo)
# and the driver (land.tern.bench.driver*) are installed on the phone.
set -euo pipefail
source "$(dirname "$0")/env.sh"
export LANG=en_US.UTF-8

DEVICE="${DEVICE:-00008130-000150860421401C}"
TEAM="${TEAM:-VYGZ53L7LH}"
COLD_RUNS="${COLD_RUNS:-12}"
SCENARIO_RUNS="${SCENARIO_RUNS:-3}"
OUT="$RESULTS/ios-device"
mkdir -p "$OUT"
TERN=land.tern.spike.nativetodo
RN=land.tern.bench.rntodo
DRIVER="$(dirname "$0")/ios-driver"
TERN_DEV_APP="$TERN_APP/dist/ios/iphoneos/Todos.app"
RN_DEV_APP="$DERIVED/rn-device/products/Release-iphoneos/RNTodo.app"
SIGN=(DEVELOPMENT_TEAM="$TEAM" CODE_SIGN_STYLE=Automatic -allowProvisioningUpdates)

if [ -z "${SKIP_BUILD:-}" ]; then
	(cd "$TERN_APP" && go tool tern native build -device -team "$TEAM" >"$TMPDIR/tern-device.log" 2>&1) ||
		{ tail -20 "$TMPDIR/tern-device.log"; exit 1; }
	(cd "$RN_APP/ios" && xcodebuild -workspace RNTodo.xcworkspace -scheme RNTodo -configuration Release \
		-sdk iphoneos -destination generic/platform=iOS -derivedDataPath "$DERIVED/rn-device" \
		SYMROOT="$DERIVED/rn-device/products" OBJROOT="$DERIVED/rn-device/obj" "${SIGN[@]}" build \
		>"$TMPDIR/rn-device.log" 2>&1) || { grep error: "$TMPDIR/rn-device.log" | head; exit 1; }
	(cd "$DRIVER" && xcodegen generate >/dev/null && xcodebuild -project BenchDriver.xcodeproj -scheme BenchDriver \
		-sdk iphoneos -destination generic/platform=iOS -derivedDataPath "$DERIVED/driver-device" \
		SYMROOT="$DERIVED/driver-device/products" OBJROOT="$DERIVED/driver-device/obj" \
		CODE_SIGNING_ALLOWED=YES "${SIGN[@]}" build-for-testing >"$TMPDIR/driver-device.log" 2>&1) ||
		{ grep error: "$TMPDIR/driver-device.log" | head; exit 1; }
fi

# Sizes: the signed .app as installed, and zipped as an .ipa's Payload.
size() { # APP -> "app_kb zip_kb"
	local z
	z="$TMPDIR/size-$$.zip"
	rm -f "$z"
	(cd "$(dirname "$1")" && mkdir -p "$TMPDIR/payload-$$/Payload" && cp -R "$1" "$TMPDIR/payload-$$/Payload/" &&
		ditto -c -k --sequesterRsrc "$TMPDIR/payload-$$" "$z")
	echo "$(du -sk "$1" | cut -f1) $(($(stat -f %z "$z") / 1024))"
	rm -rf "$z" "$TMPDIR/payload-$$"
}
read -r tapp tzip <<<"$(size "$TERN_DEV_APP")"
read -r rapp rzip <<<"$(size "$RN_DEV_APP")"
cat >"$RESULTS/ios-device-build.json" <<EOF
{
    "platform": "ios-device",
    "size": {
        "tern": {"app_kb": $tapp, "zip_kb": $tzip},
        "rn": {"app_kb": $rapp, "zip_kb": $rzip}
    },
    "date": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
EOF

xcrun devicectl device install app --device "$DEVICE" "$TERN_DEV_APP" >/dev/null
xcrun devicectl device install app --device "$DEVICE" "$RN_DEV_APP" >/dev/null

fetch() { # BUNDLE DEST
	rm -f "$2"
	xcrun devicectl device copy from --device "$DEVICE" --domain-type appDataContainer \
		--domain-identifier "$1" --source Documents/probe.jsonl --destination "$2" >/dev/null 2>&1 || true
}
launch() { # BUNDLE ARGS...
	local b="$1"
	shift
	xcrun devicectl device process launch --device "$DEVICE" --terminate-existing "$b" -- "$@" >/dev/null
}

cold() { # BUNDLE ARGS LABEL
	local f="$OUT/cold-$1-$3.jsonl" tmp="$TMPDIR/probe-$$.jsonl"
	: >"$f"
	launch "$1" -probe $2 # warm-up
	sleep 4
	for i in $(seq 1 "$COLD_RUNS"); do
		launch "$1" -probe $2
		sleep 5
		fetch "$1" "$tmp"
		first=$(grep '"first_frame"' "$tmp" | head -1 || true)
		idle=$(grep '"idle"' "$tmp" | head -1 || true)
		python3 - "$first" "$idle" "$i" "$3" "$1" >>"$f" <<'PY'
import json, sys
first, idle, run, label, app = sys.argv[1:]
p = json.loads(first) if first else {}
m = json.loads(idle) if idle else {}
print(json.dumps({"run": int(run), "label": label, "app": app, "probe": p,
    "launch_to_frame_ms": None, "footprint_mb": m.get("footprint_mb"), "footprint_cli_mb": None}))
PY
		echo "  $1 $3 run $i: $(tail -1 "$f" | cut -c1-160)"
	done
}

scenario() { # BUNDLE RUN
	TEST_RUNNER_BENCH_BUNDLE="$1" TEST_RUNNER_BENCH_ARGS="-probe -todos 500 -probe-type Hallo_Welt,_1000_Zeilen" \
		xcodebuild test-without-building -xctestrun "$(ls "$DERIVED"/driver-device/products/*.xctestrun | head -1)" \
		-destination "id=$DEVICE" -derivedDataPath "$DERIVED/driver-device" >"$TMPDIR/drive-device-$1.log" 2>&1 ||
		{ grep -E "error|failed" "$TMPDIR/drive-device-$1.log" | head -5; }
	fetch "$1" "$OUT/scenario-$1-$2.jsonl"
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
python3 "$(dirname "$0")/summarize.py" ios-device

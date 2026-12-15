#!/usr/bin/env bash
# dev-loop-ios.sh measures the development loop on the iOS Simulator: the
# time from saving a source file until the change is on screen.
#
#   Tern Native:  tern native dev (Vite + the dev host's QuickJS). The time
#                 is from the save to the line "vN on screen" that tern
#                 native dev prints when the dev host reports the new views
#                 applied (so it includes that report's trip back).
#   React Native: Metro and Fast Refresh in a Debug build. The time is from
#                 the save to the probe's "status_changed" (the end of the
#                 main run-loop pass that shows the new text), on the Mac's
#                 clock, which the simulator shares.
#
# Each save changes the status line's "insgesamt" to "insgesamt!" and back.
# Results: results/ios-devloop.jsonl. Leaves the Debug build of the React
# Native app installed: run-ios.sh installs the Release build again.
set -euo pipefail
source "$(dirname "$0")/env.sh"
export LANG=en_US.UTF-8
SAVES="${SAVES:-10}"
TERN_PORT="${TERN_PORT:-8791}"
ONLY="${ONLY:-}" # tern or rn: measure only that one, adding to the results
out="$RESULTS/ios-devloop.jsonl"
[ -n "$ONLY" ] || : > "$out"
now() { python3 -c 'import time; print(time.time())'; }

stamp() { # prefix every line with the Mac's time
	python3 -u -c '
import sys, time
for line in sys.stdin:
    print(f"{time.time():.4f} {line}", end="", flush=True)'
}

toggle() { # FILE: insgesamt <-> insgesamt!
	if grep -q 'insgesamt!' "$1"; then sed -i '' 's/insgesamt!/insgesamt/' "$1"; else sed -i '' 's/ insgesamt/ insgesamt!/' "$1"; fi
}

svelte="$TERN_APP/src/App.svelte"
if [ "$ONLY" != rn ]; then
# Tern Native.
log="$TMPDIR/tern-dev.log"
: > "$log"
(cd "$TERN_APP" && go tool tern native dev -sim "$SIM_UDID" -port "$TERN_PORT" 2>&1 | stamp > "$log") &
dev=$!
trap 'lsof -ti tcp:$TERN_PORT | xargs kill 2>/dev/null || true; sed -i "" "s/insgesamt!/insgesamt/" "$svelte" "$RN_APP/App.tsx"' EXIT
for _ in $(seq 120); do grep -q "on screen" "$log" && break; sleep 1; done
sleep 3
for i in $(seq "$SAVES"); do
	n=$(grep -c "on screen" "$log" || true)
	t0=$(now)
	toggle "$svelte"
	for _ in $(seq 100); do [ "$(grep -c "on screen" "$log")" -gt "$n" ] && break; sleep 0.05; done
	line=$(grep "on screen" "$log" | tail -1)
	python3 - "$t0" "$line" >> "$out" <<'PY'
import json, re, sys
t0, line = float(sys.argv[1]), sys.argv[2]
t = float(line.split()[0])
m = re.search(r"(\d+) ms after the build started", re.sub(r"\x1b\[[0-9;]*m", "", line))
print(json.dumps({"app": "land.tern.spike.nativetodo", "ms": (t - t0) * 1000,
    "tern_reported_ms": int(m.group(1)) if m else None}))
PY
	echo "  tern save $i: $(tail -1 "$out")"
	sleep 2
done
# Stop tern native dev by its port (the PID above is the pipeline's shell).
lsof -ti tcp:"$TERN_PORT" | xargs kill 2>/dev/null || true
wait $dev 2>/dev/null || true
sed -i '' 's/insgesamt!/insgesamt/' "$svelte"
fi
[ "$ONLY" = tern ] && exit 0

# React Native: a Debug build against Metro.
if lsof -ti tcp:"$RCT_METRO_PORT" >/dev/null; then echo "port $RCT_METRO_PORT is busy"; exit 1; fi
(cd "$RN_APP/ios" && xcodebuild -workspace RNTodo.xcworkspace -scheme RNTodo -configuration Debug \
	-sdk iphonesimulator -destination "id=$SIM_UDID" -derivedDataPath "$DERIVED/rn-debug" \
	SYMROOT="$DERIVED/rn-debug/products" OBJROOT="$DERIVED/rn-debug/obj" build >"$TMPDIR/rn-debug.log" 2>&1) ||
	{ tail -20 "$TMPDIR/rn-debug.log"; exit 1; }
xcrun simctl install "$SIM_UDID" "$DERIVED/rn-debug/products/Debug-iphonesimulator/RNTodo.app"
mlog="$TMPDIR/metro.log"
(cd "$RN_APP" && npx react-native start --port "$RCT_METRO_PORT" > "$mlog" 2>&1) &
metro=$!
trap 'lsof -ti tcp:$TERN_PORT | xargs kill 2>/dev/null || true; lsof -ti tcp:$RCT_METRO_PORT | xargs kill 2>/dev/null || true; sed -i "" "s/insgesamt!/insgesamt/" "$svelte" "$RN_APP/App.tsx"' EXIT
for _ in $(seq 60); do curl -s "http://127.0.0.1:$RCT_METRO_PORT/status" | grep -q running && break; sleep 1; done
xcrun simctl terminate "$SIM_UDID" land.tern.bench.rntodo 2>/dev/null || true
xcrun simctl launch "$SIM_UDID" land.tern.bench.rntodo -probe-watch >/dev/null
plog="$(xcrun simctl get_app_container "$SIM_UDID" land.tern.bench.rntodo data)/Documents/probe.jsonl"
for _ in $(seq 120); do grep -q status_changed "$plog" 2>/dev/null && break; sleep 1; done
sleep 5
for i in $(seq "$SAVES"); do
	n=$(grep -c status_changed "$plog")
	t0=$(now)
	toggle "$RN_APP/App.tsx"
	for _ in $(seq 200); do [ "$(grep -c status_changed "$plog")" -gt "$n" ] && break; sleep 0.05; done
	line=$(grep status_changed "$plog" | tail -1)
	python3 - "$t0" "$line" >> "$out" <<'PY'
import json, sys
t0, e = float(sys.argv[1]), json.loads(sys.argv[2])
print(json.dumps({"app": "land.tern.bench.rntodo", "ms": (e["wall"] - t0) * 1000}))
PY
	echo "  rn save $i: $(tail -1 "$out")"
	sleep 2
done
sed -i '' 's/insgesamt!/insgesamt/' "$RN_APP/App.tsx"

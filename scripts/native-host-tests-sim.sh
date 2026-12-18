#!/usr/bin/env bash
# Runs the iOS host tests on the same simulator model CI boots
# (.github/workflows/native-hosts.yml): an iPhone 17e, the smallest
# current screen, so a test that passes here passes there. Run it before
# merging work that touches the hosts or the native examples.
#
#   scripts/native-host-tests-sim.sh
#
# It creates a simulator named "Tern Host Tests" once and reuses it. Set
# TERN_SIM_HOME to keep its data off the internal disk: the device folder
# is moved there and linked back.
set -euo pipefail

name="Tern Host Tests"
type="com.apple.CoreSimulator.SimDeviceType.iPhone-17e"
repo="$(cd "$(dirname "$0")/.." && pwd)"

udid=$(xcrun simctl list devices -j | python3 -c '
import json, sys
d = json.load(sys.stdin)["devices"]
print(next((x["udid"] for r in d for x in d[r] if x["name"] == sys.argv[1] and x.get("isAvailable", True)), ""))' "$name")

if [ -z "$udid" ]; then
	runtime=$(xcrun simctl list runtimes -j | python3 -c '
import json, sys
rs = [r for r in json.load(sys.stdin)["runtimes"] if r["platform"] == "iOS" and r["isAvailable"]]
print(sorted(rs, key=lambda r: [int(p) for p in r["version"].split(".")])[-1]["identifier"])')
	udid=$(xcrun simctl create "$name" "$type" "$runtime")
	echo "created $name ($udid)"
	if [ -n "${TERN_SIM_HOME:-}" ]; then
		devs="$HOME/Library/Developer/CoreSimulator/Devices"
		mkdir -p "$TERN_SIM_HOME"
		mv "$devs/$udid" "$TERN_SIM_HOME/$udid"
		ln -s "$TERN_SIM_HOME/$udid" "$devs/$udid"
	fi
fi

state=$(xcrun simctl list devices -j | python3 -c '
import json, sys
d = json.load(sys.stdin)["devices"]
print(next(x["state"] for r in d for x in d[r] if x["udid"] == sys.argv[1]))' "$udid")
if [ "$state" != Booted ]; then xcrun simctl boot "$udid"; fi
xcrun simctl bootstatus "$udid" >/dev/null

exec "$repo/scripts/native-host-tests.sh" ios -sim "$udid"

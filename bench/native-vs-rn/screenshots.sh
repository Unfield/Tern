#!/usr/bin/env bash
# screenshots.sh ios|android takes the three screens of both apps (light)
# and pairs them: screenshots/<platform>-<screen>.png, Tern Native on the
# left, React Native on the right. The apps must be installed (run-ios.sh
# or run-android.sh).
set -euo pipefail
source "$(dirname "$0")/env.sh"
platform="${1:?ios or android}"
dir="$(cd "$(dirname "$0")" && pwd)/screenshots"
tmp="$TMPDIR/shots"
mkdir -p "$dir" "$tmp"
for screen in todos rows form; do
	for app in land.tern.spike.nativetodo land.tern.bench.rntodo; do
		if [ "$platform" = ios ]; then
			xcrun simctl terminate "$SIM_UDID" "$app" 2>/dev/null || true
			xcrun simctl launch "$SIM_UDID" "$app" -tab "$screen" >/dev/null
			sleep 3
			xcrun simctl io "$SIM_UDID" screenshot "$tmp/$app.png" >/dev/null 2>&1
		else
			act=$app/land.tern.host.TernActivity
			[ "$app" = land.tern.bench.rntodo ] && act=$app/.MainActivity
			"$ADB" shell am start -S -W -n "$act" --es args "\"-tab $screen\"" >/dev/null
			sleep 3
			"$ADB" exec-out screencap -p > "$tmp/$app.png"
		fi
	done
	swift "$(dirname "$0")/pair.swift" "$tmp/land.tern.spike.nativetodo.png" "$tmp/land.tern.bench.rntodo.png" "$dir/$platform-$screen.png"
	echo "$dir/$platform-$screen.png"
done

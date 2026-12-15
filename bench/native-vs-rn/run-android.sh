#!/usr/bin/env bash
# run-android.sh builds both apps for Android (release, arm64), installs
# them on the emulator (or the device adb sees, SERIAL=...), and measures
# them the same way. Results: results/android-*.jsonl, then summarize.py.
#
#   bench/native-vs-rn/run-android.sh            # build, install, measure
#   SKIP_BUILD=1 bench/native-vs-rn/run-android.sh
#   COLD_RUNS=20 SCENARIO_RUNS=5 bench/native-vs-rn/run-android.sh
#
# Start the emulator first, for example:
#   $ANDROID_HOME/emulator/emulator -avd tern36 -partition-size 4096 -no-snapshot-save
set -euo pipefail
source "$(dirname "$0")/env.sh"

COLD_RUNS="${COLD_RUNS:-12}"
SCENARIO_RUNS="${SCENARIO_RUNS:-3}"
OUT="$RESULTS/android"
mkdir -p "$OUT"
adb() { "$ADB" ${SERIAL:+-s "$SERIAL"} "$@"; }

TERN_PKG=land.tern.spike.nativetodo
TERN_ACT=$TERN_PKG/land.tern.host.TernActivity
RN_PKG=land.tern.bench.rntodo
RN_ACT=$RN_PKG/.MainActivity
TERN_APK="$TERN_APP/dist/android/Todos.apk"
RN_APK="$RN_APP/android/app/build/outputs/apk/release/app-release.apk"

if [ -z "${SKIP_BUILD:-}" ]; then
	"$(dirname "$0")/build.sh" android
fi
adb install -r "$TERN_APK" >/dev/null
adb install -r "$RN_APK" >/dev/null

DENSITY=$(adb shell wm density | sed -n 's/.*: //p' | tail -1)
SCALE=$(python3 -c "print($DENSITY/160)")
SIZE=$(adb shell wm size | sed -n 's/.*: //p' | tail -1)
W=${SIZE%x*}
H=${SIZE#*x}
px() { python3 -c "print(round($1*$SCALE))"; }

# start PKG/ACT ARGS: a cold start (the process is killed first). Prints
# am's TotalTime.
start() {
	adb shell am start -S -W -n "$1" --es args "\"$2\"" | sed -n 's/TotalTime: //p'
}

# find TEXT: the centre of the first element (top to bottom) whose text or
# content-desc is TEXT, from uiautomator's dump, as "x y" in pixels.
find_el() {
	adb shell uiautomator dump /sdcard/bench-ui.xml >/dev/null
	adb shell cat /sdcard/bench-ui.xml | python3 -c '
import re, sys
want = sys.argv[1]
best = None
for m in re.finditer(r"<node [^>]*>", sys.stdin.read()):
    n = m.group(0)
    t = re.search(r" text=\"([^\"]*)\"", n).group(1)
    d = re.search(r"content-desc=\"([^\"]*)\"", n).group(1)
    cls = re.search(r"class=\"([^\"]*)\"", n).group(1)
    if want == "EditText" and cls.endswith("EditText") or want in (t, d):
        x1, y1, x2, y2 = map(int, re.search(r"bounds=\"\[(\d+),(\d+)\]\[(\d+),(\d+)\]\"", n).groups())
        c = ((x1 + x2) // 2, (y1 + y2) // 2)
        if best is None or c[1] < best[1]:
            best = c
if best: print(best[0], best[1])
' "$1"
}

tap() { adb shell input tap "$1" "$2"; }

meminfo() { # PKG LABEL: PSS and RSS from dumpsys meminfo, as a JSON line
	adb shell dumpsys meminfo "$1" | python3 -c '
import json, re, sys
s = sys.stdin.read()
m = re.search(r"TOTAL PSS:\s+(\d+)\s+TOTAL RSS:\s+(\d+)", s) or re.search(r"TOTAL\s+(\d+)\s+\d+\s+\d+\s+\d+\s+\d+\s+\d+\s+\d+\s+\d+\s+(\d+)", s)
pss, rss = (int(m.group(1)), int(m.group(2))) if m else (-1, -1)
print(json.dumps({"event": "meminfo", "app": sys.argv[1], "when": sys.argv[2], "pss_mb": pss / 1024, "rss_mb": rss / 1024}))
' "$1" "$2"
}

cpu_ticks() { # PKG: utime+stime of the app's process, in ms
	local pid
	pid=$(adb shell pidof "$1" | tr -d '\r')
	adb shell cat "/proc/$pid/stat" | awk '{print ($14+$15)*10}'
}

# Cold starts: TotalTime from am start (to the first frame the activity
# draws) and "Fully drawn" (the probe reports it at the first frame that
# shows the todo list's status line), for the default props and for the
# 1000-row tab.
cold() { # PKG ACT ARGS LABEL
	local f="$OUT/cold-$1-$4.jsonl"
	: > "$f"
	start "$2" "-probe $3" >/dev/null # warm-up: the first start after an install verifies the code
	sleep 2
	for i in $(seq 1 "$COLD_RUNS"); do
		adb logcat -c
		total=$(start "$2" "-probe $3" | tr -d '\r')
		sleep 3.5
		drawn=$(adb logcat -d -s ActivityTaskManager:I | sed -n "s/.*Fully drawn $1[^+]*+\([0-9ms]*\).*/\1/p" | head -1)
		probe=$(adb logcat -d -s BenchProbe:I | sed -n 's/.*BenchProbe: //p' | grep '"first_frame"' | head -1)
		mem=$(meminfo "$1" idle)
		echo "{\"run\":$i,\"label\":\"$4\",\"app\":\"$1\",\"total_time_ms\":$total,\"fully_drawn\":\"$drawn\",\"probe\":$probe,\"meminfo\":$mem}" >> "$f"
		echo "  $1 $4 run $i: TotalTime $total ms, fully drawn $drawn"
	done
}

# The scenario: the same steps as the iOS driver (ios-driver/Scenario.swift),
# with input from adb shell input.
scenario() { # PKG ACT RUN
	local pkg=$1 f="$OUT/scenario-$1-$3.jsonl"
	adb logcat -c
	start "$2" "-probe -todos 500" >/dev/null
	sleep 4
	read -r dx dy < <(find_el "×")
	for _ in $(seq 10); do tap "$(px 45)" "$dy"; sleep 0.7; done
	for _ in $(seq 10); do tap "$dx" "$dy"; sleep 0.7; done
	read -r tx ty < <(find_el "1000 Zeilen")
	tap "$tx" "$ty"
	sleep 3
	meminfo "$pkg" "rows open" > "$f.mem"
	for i in $(seq 2 11); do
		read -r _ ry < <(find_el "Zeile $i")
		tap "$(px 30)" "$ry"
		sleep 0.7
	done
	# Flicks: 150 dp each way from 60 % of the height in 50 ms (3000 dp/s).
	local x=$((W / 2)) mid=$((H * 6 / 10)) d
	d=$(px 150)
	adb shell dumpsys gfxinfo "$pkg" reset >/dev/null
	local c0
	c0=$(cpu_ticks "$pkg")
	for _ in 1 2 3 4 5; do adb shell input swipe $x $((mid + d)) $x $((mid - d)) 50; sleep 2.5; done
	for _ in 1 2 3 4 5; do adb shell input swipe $x $((mid - d)) $x $((mid + d)) 50; sleep 2.5; done
	local c1
	c1=$(cpu_ticks "$pkg")
	adb shell dumpsys gfxinfo "$pkg" > "$f.gfxinfo"
	echo "{\"event\":\"scroll_cpu\",\"app\":\"$pkg\",\"cpu_ms\":$((c1 - c0)),\"wall_ms\":25000}" >> "$f.mem"
	read -r fx fy < <(find_el EditText)
	tap "$fx" "$fy"
	sleep 1.5
	local t0 t1
	t0=$(cpu_ticks "$pkg")
	adb shell 'for c in H a l l o %s W e l t , %s 1 0 0 0 %s Z e i l e n; do input text "$c"; sleep 0.3; done'
	t1=$(cpu_ticks "$pkg")
	echo "{\"event\":\"type_cpu\",\"app\":\"$pkg\",\"cpu_ms\":$((t1 - t0))}" >> "$f.mem"
	sleep 2
	meminfo "$pkg" "after bench" >> "$f.mem"
	adb logcat -d -s BenchProbe:I | sed -n 's/.*BenchProbe: //p' > "$f"
	cat "$f.mem" >> "$f"
	rm "$f.mem"
	adb shell am force-stop "$pkg"
}

adb shell settings put system screen_off_timeout 1800000 || true
for app in "$TERN_PKG $TERN_ACT" "$RN_PKG $RN_ACT"; do
	set -- $app
	echo "cold starts: $1"
	cold "$1" "$2" "" default
	cold "$1" "$2" "-todos 500 -tab rows" rows
done
for run in $(seq 1 "$SCENARIO_RUNS"); do
	for app in "$TERN_PKG $TERN_ACT" "$RN_PKG $RN_ACT"; do
		set -- $app
		echo "scenario $run: $1"
		scenario "$1" "$2" "$run"
	done
done
python3 "$(dirname "$0")/summarize.py" android

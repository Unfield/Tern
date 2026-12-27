#!/usr/bin/env bash
# Runs the host tests of Tern Native's examples (tern native test) on the
# booted iOS Simulator, the one Android emulator adb lists, or this Mac
# (Mac Catalyst, experimental): native-todo
# and native-modules on their own, shelf and ui against their servers,
# which this script builds and starts on ports 5181 and 5182. CI runs it (.github/workflows/
# native-hosts.yml); it runs the same on a Mac.
#
#   scripts/native-host-tests.sh ios [-sim NAME|UDID]
#   scripts/native-host-tests.sh android [-serial SERIAL]
#   scripts/native-host-tests.sh mac
#
# Each example's logs and screenshots go to examples/<name>/.tern/native/test.
# Off CI (CI unset), on ios and mac, native-todo's crash scripts are
# skipped: a crash of the app in the Simulator or on the Mac opens macOS's
# "quit unexpectedly" dialog in front of whoever uses the Mac. CI and
# Android run them all.
set -euo pipefail

platform="${1:?usage: native-host-tests.sh ios|android|mac [flags for tern native test]}"
shift
repo="$(cd "$(dirname "$0")/.." && pwd)"
flags=()
case "$platform" in
android) flags=(-android) ;;
mac) flags=(-mac) ;;
esac
flags+=("$@")
work="$(mktemp -d "${TMPDIR:-/tmp}/tern-hosts.XXXXXX")"
pids=()
cleanup() {
	status=$?
	for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
	if [ "$status" -ne 0 ]; then
		for f in "$work"/*.log; do
			[ -f "$f" ] || continue
			echo "==> $(basename "$f")"
			tail -n 30 "$f"
		done
	fi
	rm -rf "$work"
}
trap cleanup EXIT

serve() { # serve example port [env]
	local ex="$1" port="$2"
	shift 2
	echo "==> $ex: tern build, serve on :$port"
	if curl -s -o /dev/null "http://127.0.0.1:$port/"; then
		echo "port $port is taken: stop what serves it"
		return 1
	fi
	(cd "$repo/examples/$ex" && go tool tern build -o "$work/$ex")
	# exec: the server is the process killed at the end.
	(cd "$repo/examples/$ex" && exec env "$@" PORT="$port" "$work/$ex" >"$work/$ex.log" 2>&1) &
	pids+=($!)
	for _ in $(seq 1 60); do
		curl -sf -o /dev/null "http://127.0.0.1:$port/" && return 0
		sleep 1
	done
	echo "$ex didn't start on :$port"
	return 1
}

serve shelf 5181 DATABASE="$work/shelf.db"
serve ui 5182

# An emulator can start without its network, and then every script that needs
# a server fails: check first, and turn its Wi-Fi off and on if need be.
online() { # 10.0.2.2 is this machine, from the emulator
	"$adb" ${serial[@]+"${serial[@]}"} shell 'echo | nc -w 3 10.0.2.2 5181 >/dev/null 2>&1 && echo online' 2>/dev/null | grep -q online
}
if [ "$platform" = android ]; then
	adb="$(command -v adb || echo "${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/adb")"
	serial=()
	for ((i = 0; i + 1 < ${#flags[@]}; i++)); do
		if [ "${flags[$i]}" = -serial ]; then serial=(-s "${flags[$((i + 1))]}"); fi
	done
	for try in $(seq 1 12); do
		if online; then break; fi
		if [ "$try" = 12 ]; then
			echo "the emulator has no network: it can't reach this machine's port 5181"
			exit 1
		fi
		echo "the emulator can't reach this machine yet (try $try)"
		if [ $((try % 3)) = 0 ]; then
			"$adb" ${serial[@]+"${serial[@]}"} shell 'svc wifi disable; sleep 2; svc wifi enable' || true
		fi
		sleep 5
	done
fi

failed=0
run() { # run example [server [script...]]
	local ex="$1" server="${2:-}"
	shift 2 2>/dev/null || shift $#
	echo "==> $ex: tern native test ${flags[*]-}"
	local args=(${flags[@]+"${flags[@]}"})
	if [ -n "$server" ]; then args+=(-server "$server"); fi
	(cd "$repo/examples/$ex" && go tool tern native test ${args[@]+"${args[@]}"} "$@") || failed=1
}
if [ -z "${CI:-}" ] && [ "$platform" != android ]; then
	# The crash scripts, and the ones that read the reports they leave.
	todo=()
	for f in "$repo"/examples/native-todo/tests/native/*.txt; do
		case "$(basename "$f")" in *crash* | *reports*) ;; *) todo+=("tests/native/$(basename "$f")") ;; esac
	done
	echo "==> native-todo: skipping the crash scripts off CI: a crash in the Simulator or on the Mac opens macOS's crash dialog"
	run native-todo "" "${todo[@]}"
else
	run native-todo
fi
# native-modules' prebuilt fixture framework has no Mac Catalyst slice.
if [ "$platform" != mac ]; then run native-modules; fi
run shelf http://127.0.0.1:5181
run ui http://127.0.0.1:5182
exit "$failed"

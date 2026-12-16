#!/bin/sh
# Runs the yardstick: builds the tools and the Hermes host, records the
# trace, replays it in each engine and prints the table. Everything it
# writes goes to OUT, on the external drive.
#
#   ./run.sh                 all engines
#   PASSES=5 ./run.sh        more measured passes over the trace
#   PROFILE=1 ./run.sh       also profile Delete500 in the compiled bundle
set -eu
cd "$(dirname "$0")"
OUT="${OUT:-/Volumes/980 1TB/.cache/hermes-yardstick}"
PASSES="${PASSES:-3}"
N="${N:-300}"
export GOTMPDIR="$OUT/tmp"
mkdir -p "$OUT" "$GOTMPDIR"

go build -o "$OUT/record" ./cmd/record
go build -o "$OUT/replay" ./cmd/replay
go build -o "$OUT/table" ./cmd/table
make -C hermes OUT="$OUT" >/dev/null
make -C hermes OUT="$OUT" FLAVOR=debug >/dev/null

echo "recording the trace ($N samples per scenario) ..."
"$OUT/record" -n "$N" -o "$OUT/trace.txt"

SRC=../../examples/native-todo/core/bundle/app.js
echo "Tern, compiled Go ..."
"$OUT/replay" -engine go -trace "$OUT/trace.txt" -passes "$PASSES" -o "$OUT/go.json"
echo "Hermes, bytecode ..."
"$OUT/hermes-host-release" -bundle "$OUT/app.hbc" -trace "$OUT/trace.txt" -engine hermes-hbc -passes "$PASSES" -o "$OUT/hermes-hbc.json"
echo "Hermes, source ..."
"$OUT/hermes-host-release" -bundle "$SRC" -trace "$OUT/trace.txt" -engine hermes-source -passes "$PASSES" -o "$OUT/hermes-source.json"
echo "Hermes (debug flavor), bytecode ..."
"$OUT/hermes-host-debug" -bundle "$OUT/app.hbc" -trace "$OUT/trace.txt" -engine hermes-debug-hbc -passes "$PASSES" -o "$OUT/hermes-debug-hbc.json"
echo "QuickJS (one pass: it is slow) ..."
"$OUT/replay" -engine quickjs -source "$SRC" -trace "$OUT/trace.txt" -passes 1 -o "$OUT/quickjs.json"

"$OUT/table" "$OUT/go.json" "$OUT/hermes-hbc.json" "$OUT/hermes-source.json" "$OUT/quickjs.json" "$OUT/hermes-debug-hbc.json" | tee "$OUT/table.md"

if [ "${PROFILE:-}" = 1 ]; then
	echo "profiling Delete500 ..."
	"$OUT/record" -only delete500 -n 3000 -o "$OUT/trace-delete.txt"
	"$OUT/replay" -engine go -trace "$OUT/trace-delete.txt" -passes 3 -cpuprofile "$OUT/delete500.pprof" -o "$OUT/go-delete.json"
	go tool pprof -tagfocus step=delete500 -top -nodecount 40 "$OUT/replay" "$OUT/delete500.pprof" > "$OUT/delete500.top" 2>/dev/null
	go tool pprof -tagfocus step=delete500 -traces -lines "$OUT/replay" "$OUT/delete500.pprof" 2>/dev/null |
		go run ./cmd/jsprof | tee "$OUT/delete500.jsprof"
fi

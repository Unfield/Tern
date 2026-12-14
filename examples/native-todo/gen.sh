#!/bin/sh
# Builds the native bundle (build.mjs) and compiles it to Go with Tern's
# JS→Go compiler (internal/native) into core/bundle: Svelte's client
# runtime, the renderer and App.svelte as Go, with no JavaScript engine.
set -e
cd "$(dirname "$0")"
here=$PWD
node build.mjs
(cd ../.. && TERN_NATIVE_IR="$here/dist/native/ir.json" TERN_NATIVE_OUT="$here/core/bundle" go test -count=1 -run TestCompileIR -v ./internal/native/ | grep -E "problems|not supported|FAIL" || true)
sed -i '' "s/^package native$/package bundle/" core/bundle/native.go
wc -c core/bundle/native.go

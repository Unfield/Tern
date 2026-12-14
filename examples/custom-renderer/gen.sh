#!/bin/sh
# Builds the bundles, runs them in Node (writing dist/want.txt), and
# compiles both to Go with Tern's native compiler.
set -e
cd "$(dirname "$0")"
here=$PWD
node build.mjs
node --conditions=svelte-custom-renderer run.mjs > /dev/null
for b in app ssr; do
	(cd ../.. && TERN_NATIVE_IR="$here/dist/$b/ir.json" TERN_NATIVE_OUT="$here/native/$b" go test -count=1 -run TestCompileIR -v ./internal/native/ | grep problems)
	sed -i '' "s/^package native$/package $b/" "native/$b/native.go"
done

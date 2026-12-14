#!/bin/bash
# build.sh builds the native todo app for the iOS Simulator: the Svelte
# bundle compiled to Go (../gen.sh), the Go side as a framework with
# gomobile (a tool in ../go.mod), the Xcode project with XcodeGen, then
# the app. Needs Xcode and XcodeGen. Pass -release for a Release build.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
config=Debug
[ "${1:-}" = "-release" ] && config=Release

echo "==> gen.sh (Svelte bundle -> Go)"
"$here/../gen.sh" >/dev/null

# gomobile hands cgo the C compiler's path unquoted, which breaks when
# Xcode's path has a space in it: give xcrun a path without one.
dev="$(/usr/bin/xcode-select -p)"
case "$dev" in
*" "*)
	tmp="$(mktemp -d /tmp/ternnative.XXXXXX)"
	ln -s "${dev%/Contents/Developer}" "$tmp/Xcode.app"
	mkdir "$tmp/bin"
	printf '#!/bin/sh\n/usr/bin/xcrun "$@" | sed "s#%s#%s#g"\n' "${dev%/Contents/Developer}" "$tmp/Xcode.app" >"$tmp/bin/xcrun"
	chmod +x "$tmp/bin/xcrun"
	export PATH="$tmp/bin:$PATH"
	;;
esac

echo "==> gomobile bind"
mkdir -p "$here/build"
start=$(date +%s)
(cd "$here/.." && go tool gomobile bind -target iossimulator -o "$here/build/Ternnative.xcframework" ./mobile)
echo "    $(($(date +%s) - start)) s"

echo "==> xcodegen"
(cd "$here" && xcodegen generate --quiet)

echo "==> xcodebuild ($config)"
xcodebuild -project "$here/NativeTodo.xcodeproj" -scheme NativeTodo -sdk iphonesimulator -configuration "$config" \
	-destination 'generic/platform=iOS Simulator' -derivedDataPath "$here/build/derived" SYMROOT="$here/build/products" build | grep -E "error|BUILD"
echo "$here/build/products/$config-iphonesimulator/NativeTodo.app"

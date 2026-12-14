#!/bin/bash
# build.sh builds the native todo app for the iOS Simulator: the Svelte
# bundle compiled to Go (../gen.sh), the Go side (../ternnative and
# package mobile) as a framework with gomobile (a tool in ../go.mod), the
# Xcode project with XcodeGen (with Tern Native's Swift host from
# mobile/ios/TernNative), then the app. Needs Xcode and XcodeGen. Pass -release for a Release build,
# and -device TEAMID to build a signed app for a connected iPhone.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
config=Debug
team=""
while [ $# -gt 0 ]; do
	case "$1" in
	-release) config=Release ;;
	-device) team="$2"; shift ;;
	esac
	shift
done
target=iossimulator sdk=iphonesimulator dest='generic/platform=iOS Simulator' sign=(CODE_SIGNING_ALLOWED=NO)
if [ -n "$team" ]; then
	target=ios sdk=iphoneos dest='generic/platform=iOS'
	sign=(-allowProvisioningUpdates CODE_SIGNING_ALLOWED=YES CODE_SIGN_STYLE=Automatic DEVELOPMENT_TEAM="$team")
fi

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
(cd "$here/.." && go tool gomobile bind -target "$target" -o "$here/build/Ternnative.xcframework" ./ternnative)
echo "    $(($(date +%s) - start)) s"

echo "==> xcodegen"
(cd "$here" && xcodegen generate --quiet)

echo "==> xcodebuild ($config)"
xcodebuild -project "$here/NativeTodo.xcodeproj" -scheme NativeTodo -sdk "$sdk" -configuration "$config" \
	-destination "$dest" -derivedDataPath "$here/build/derived" SYMROOT="$here/build/products" "${sign[@]}" build | grep -E "error|BUILD"
echo "$here/build/products/$config-$sdk/NativeTodo.app"

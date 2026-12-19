#!/usr/bin/env bash
# Rebuilds the fixture module's prebuilt libraries in binaries/ from the
# sources here, on a Mac with Xcode, an Android SDK (ANDROID_HOME, or
# ~/Library/Android/sdk) with an NDK and a platform, and a JDK:
#
#   TernFixtureFFI.xcframework  a static library with a module map, for the
#                               iPhone and the Simulator (arm64); its
#                               Swift bindings beside it, ternfixture.swift,
#                               are written by hand
#   TernFixtureKit.xcframework  a dynamic framework (embedded and signed)
#   ternfixture.aar             classes, a JNI library for arm64-v8a and
#                               x86_64, a string resource, an asset and
#                               a manifest entry
#   ternfixture-util.jar        a plain jar
#
# The outputs are committed, as a library's would be downloaded: the
# example's build doesn't need this script.
set -euo pipefail

src="$(cd "$(dirname "$0")" && pwd)"
out="$(dirname "$src")"
work="$(mktemp -d "${TMPDIR:-/tmp}/ternfixture.XXXXXX")"
trap 'rm -rf "$work"' EXIT
min=17.0

# iOS: the static library and the framework for each platform.
for sdk in iphoneos iphonesimulator; do
	target="arm64-apple-ios$min"
	[ "$sdk" = iphonesimulator ] && target="$target-simulator"
	sysroot="$(xcrun --sdk "$sdk" --show-sdk-path)"
	d="$work/$sdk"
	mkdir -p "$d"
	xcrun clang -c -O2 -target "$target" -isysroot "$sysroot" "$src/c/ternfixture.c" -o "$d/ternfixture.o"
	xcrun libtool -static -o "$d/libternfixture.a" "$d/ternfixture.o"
	fw="$d/TernFixtureKit.framework"
	mkdir -p "$fw/Headers" "$fw/Modules"
	xcrun clang -dynamiclib -O2 -target "$target" -isysroot "$sysroot" "$src/c/kit.c" \
		-install_name @rpath/TernFixtureKit.framework/TernFixtureKit -o "$fw/TernFixtureKit"
	cp "$src/c/TernFixtureKit.h" "$fw/Headers/"
	printf 'framework module TernFixtureKit {\n    umbrella header "TernFixtureKit.h"\n    export *\n}\n' >"$fw/Modules/module.modulemap"
	platform=iPhoneOS
	[ "$sdk" = iphonesimulator ] && platform=iPhoneSimulator
	cat >"$fw/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>TernFixtureKit</string>
	<key>CFBundleIdentifier</key><string>land.tern.fixture.kit</string>
	<key>CFBundleName</key><string>TernFixtureKit</string>
	<key>CFBundlePackageType</key><string>FMWK</string>
	<key>CFBundleShortVersionString</key><string>1.0</string>
	<key>CFBundleVersion</key><string>1</string>
	<key>CFBundleSupportedPlatforms</key><array><string>$platform</string></array>
	<key>MinimumOSVersion</key><string>$min</string>
</dict>
</plist>
EOF
done
mkdir -p "$work/headers"
cp "$src/c/ternfixture.h" "$src/c/module.modulemap" "$work/headers/"
rm -rf "$out/TernFixtureFFI.xcframework" "$out/TernFixtureKit.xcframework"
xcodebuild -create-xcframework \
	-library "$work/iphoneos/libternfixture.a" -headers "$work/headers" \
	-library "$work/iphonesimulator/libternfixture.a" -headers "$work/headers" \
	-output "$out/TernFixtureFFI.xcframework" >/dev/null
xcodebuild -create-xcframework \
	-framework "$work/iphoneos/TernFixtureKit.framework" \
	-framework "$work/iphonesimulator/TernFixtureKit.framework" \
	-output "$out/TernFixtureKit.xcframework" >/dev/null

# Android: the JNI library per ABI, the classes, the .aar and the jar.
sdk="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
ndk="$(ls -d "$sdk"/ndk/* | sort -V | tail -n 1)"
platform="$(ls -d "$sdk"/platforms/android-* | sort -V | tail -n 1)"
bin="$ndk/toolchains/llvm/prebuilt/darwin-x86_64/bin"
aar="$work/aar"
mkdir -p "$aar/jni/arm64-v8a" "$aar/jni/x86_64" "$work/classes" "$work/util"
for abi in arm64-v8a x86_64; do
	triple=aarch64-linux-android24
	[ "$abi" = x86_64 ] && triple=x86_64-linux-android24
	# 16 KB pages, as Android 15 devices may use.
	"$bin/clang" --target="$triple" -shared -fPIC -O2 -Wl,-z,max-page-size=16384 -Wl,-soname,libternfixture.so \
		-I"$src/c" "$src/c/jni.c" "$src/c/ternfixture.c" -o "$aar/jni/$abi/libternfixture.so"
	"$bin/llvm-strip" "$aar/jni/$abi/libternfixture.so"
done
javac --release 8 -nowarn -cp "$platform/android.jar" -d "$work/classes" \
	"$src/java/land/tern/fixture/FixtureNative.java" "$src/java/land/tern/fixture/R.java"
rm -f "$work/classes/land/tern/fixture/R.class" "$work/classes/land/tern/fixture/R\$"*.class
(cd "$work/classes" && TZ=UTC zip -qrX "$aar/classes.jar" .)
cp "$src/aar/AndroidManifest.xml" "$aar/"
cp -R "$src/aar/res" "$src/aar/assets" "$aar/"
rm -f "$out/ternfixture.aar"
(cd "$aar" && TZ=UTC zip -qrX "$out/ternfixture.aar" AndroidManifest.xml classes.jar res assets jni)
javac --release 8 -nowarn -d "$work/util" "$src/java/land/tern/fixture/util/Extras.java"
rm -f "$out/ternfixture-util.jar"
(cd "$work/util" && TZ=UTC zip -qrX "$out/ternfixture-util.jar" .)
echo "built $out"

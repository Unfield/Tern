#!/usr/bin/env bash
# setup-toolchain.sh installs what the React Native app's builds need and
# this Mac doesn't have, all of it under $BENCH_CACHE on the external drive:
#
#   - Ruby 3.4.6 (Homebrew's portable Ruby, a self-contained tarball from
#     GitHub, checked against its SHA-256) for CocoaPods. No Homebrew.
#   - CocoaPods and the gems of the app's Gemfile, into $GEM_HOME.
#   - A link from ~/Library/Caches/ReactNative (React Native's prebuilt
#     binaries) to $BENCH_CACHE/ReactNative-prebuilt.
#   - The NDK the React Native template names (android/build.gradle), into
#     $BENCH_CACHE/android-ndk, linked into the SDK's ndk/ directory.
#
# Run it once. It is safe to run again.
set -euo pipefail
source "$(dirname "$0")/env.sh"

RUBY_VERSION=3.4.6
RUBY_SHA=62fe925f284cc38aac68b9a42b02cd90de753f8832e8866be3fd60558dd70f67
NDK_VERSION="$(sed -n 's/.*ndkVersion = "\(.*\)".*/\1/p' "$RN_APP/android/build.gradle")"

if [ ! -x "$BENCH_RUBY/bin/ruby" ]; then
	dl="$BENCH_CACHE/downloads/ruby"
	mkdir -p "$dl"
	tgz="$dl/portable-ruby-$RUBY_VERSION.arm64_big_sur.bottle.tar.gz"
	curl -fsSL -o "$tgz" "https://github.com/Homebrew/homebrew-portable-ruby/releases/download/$RUBY_VERSION/portable-ruby-$RUBY_VERSION.arm64_big_sur.bottle.tar.gz"
	echo "$RUBY_SHA  $tgz" | shasum -a 256 -c -
	tar -xzf "$tgz" -C "$dl"
	rm -rf "$BENCH_RUBY"
	mv "$dl/portable-ruby/$RUBY_VERSION" "$BENCH_RUBY"
fi
ruby -v

if ! command -v pod >/dev/null || [ "$(command -v pod)" != "$GEM_HOME/bin/pod" ]; then
	gem install --no-document bundler
fi
# The template's .bundle/config installs into the app's vendor/bundle (ignored by git).
(cd "$RN_APP" && bundle install)
# React Native's pods keep their prebuilt binaries (React core, Hermes) in
# ~/Library/Caches/ReactNative, a path they hard-code: link it to the
# external drive.
rncache="$HOME/Library/Caches/ReactNative"
if [ ! -L "$rncache" ]; then
	mkdir -p "$BENCH_CACHE/ReactNative-prebuilt"
	if [ -d "$rncache" ]; then cp -R "$rncache/." "$BENCH_CACHE/ReactNative-prebuilt/" && rm -rf "$rncache"; fi
	ln -s "$BENCH_CACHE/ReactNative-prebuilt" "$rncache"
fi
mkdir -p "$CP_HOME_DIR"
# CocoaPods' download cache goes on the external drive too.
printf 'cache_root: %s\n' "$BENCH_CACHE/cocoapods-cache" > "$CP_HOME_DIR/config.yaml"

if [ -n "$NDK_VERSION" ] && [ ! -e "$ANDROID_HOME/ndk/$NDK_VERSION" ]; then
	root="$BENCH_CACHE/android-sdk-extra"
	mkdir -p "$root"
	if [ ! -d "$root/ndk/$NDK_VERSION" ]; then
		(yes || true) | "$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager" --sdk_root="$root" "ndk;$NDK_VERSION" >/dev/null
	fi
	ln -s "$root/ndk/$NDK_VERSION" "$ANDROID_HOME/ndk/$NDK_VERSION"
fi
echo "toolchain ready"

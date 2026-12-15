#!/usr/bin/env bash
# build.sh ios|android builds both apps in Release and records the build
# times and the sizes in results/<platform>-build.json.
#
# Builds:
#   clean        the project's own build output deleted first (.tern and
#                dist for Tern; DerivedData, or the Gradle build directories
#                and the daemon, for React Native). Tool caches stay warm:
#                Go's build cache, Gradle's and CocoaPods' caches, React
#                Native's prebuilt iOS binaries.
#   clean-cold   Tern only: clean, and an empty Go build cache (every Go
#                package of Tern, gomobile and the app compiled from
#                source). React Native's equivalent would mean an empty
#                Gradle cache and new downloads, which isn't measured.
#   incremental  one string in the app's source changed, then built again.
#
# The React Native Android build is for arm64-v8a only, as Tern's is; the
# size of the default four-ABI APK is recorded too.
set -euo pipefail
source "$(dirname "$0")/env.sh"
platform="${1:?ios or android}"
out="$RESULTS/$platform-build.json"
export LANG=en_US.UTF-8

now() { python3 -c 'import time; print(time.time())'; }
since() { python3 -c "import time; print(round(time.time() - $1, 1))"; }

# touch_source FILE: change one string (the empty list's text) and back.
edit_source() { sed -i '' 's/Nichts zu tun\./Nichts zu tun!/' "$1"; }
undo_source() { sed -i '' 's/Nichts zu tun!/Nichts zu tun./' "$1"; }
trap 'undo_source "$TERN_APP/src/App.svelte"; undo_source "$RN_APP/App.tsx"' EXIT

tern_build() { (cd "$TERN_APP" && go tool tern native build "$@" >"$TMPDIR/tern-build.log" 2>&1) || { tail -20 "$TMPDIR/tern-build.log"; exit 1; }; }

rn_ios_build() {
	(cd "$RN_APP/ios" && xcodebuild -workspace RNTodo.xcworkspace -scheme RNTodo -configuration Release \
		-sdk iphonesimulator -destination "id=$SIM_UDID" -derivedDataPath "$DERIVED/rn" \
		SYMROOT="$DERIVED/rn/products" OBJROOT="$DERIVED/rn/obj" build >"$TMPDIR/rn-build.log" 2>&1) ||
		{ tail -30 "$TMPDIR/rn-build.log"; exit 1; }
}

rn_android_build() {
	(cd "$RN_APP/android" && ./gradlew assembleRelease "$@" >"$TMPDIR/rn-build.log" 2>&1) ||
		{ tail -30 "$TMPDIR/rn-build.log"; exit 1; }
}

ensure_rn() {
	[ -d "$RN_APP/node_modules" ] || (cd "$RN_APP" && npm ci --no-audit --no-fund)
	if [ "$platform" = ios ] && [ ! -d "$RN_APP/ios/Pods" ]; then
		(cd "$RN_APP/ios" && bundle exec pod install)
	fi
	if [ "$platform" = android ] && [ ! -f "$RN_APP/android/app/debug.keystore" ]; then
		# The template's debug keystore isn't committed; make one like it.
		"$JAVA_HOME/bin/keytool" -genkeypair -keystore "$RN_APP/android/app/debug.keystore" -storepass android \
			-alias androiddebugkey -keypass android -keyalg RSA -keysize 2048 -validity 10000 \
			-dname "CN=Android Debug,O=Android,C=US" >/dev/null 2>&1
	fi
}

ensure_rn
TIMES=""
rec() { TIMES="$TIMES\"$1\": $2, "; }

if [ "$platform" = ios ]; then
	# Tern.
	rm -rf "$TERN_APP/.tern" "$TERN_APP/dist"
	gocache="$BENCH_CACHE/gocache-empty"
	rm -rf "$gocache"
	t=$(now); GOCACHE="$gocache" tern_build; rec tern_clean_cold "$(since "$t")"
	rm -rf "$gocache"
	rm -rf "$TERN_APP/.tern" "$TERN_APP/dist"
	t=$(now); tern_build; rec tern_clean "$(since "$t")"
	edit_source "$TERN_APP/src/App.svelte"
	t=$(now); tern_build; rec tern_incremental "$(since "$t")"
	undo_source "$TERN_APP/src/App.svelte"
	tern_build
	# React Native.
	rm -rf "$DERIVED/rn"
	t=$(now); rn_ios_build; rec rn_clean "$(since "$t")"
	edit_source "$RN_APP/App.tsx"
	t=$(now); rn_ios_build; rec rn_incremental "$(since "$t")"
	undo_source "$RN_APP/App.tsx"
	rn_ios_build
	tern_app="$TERN_APP/dist/ios/iphonesimulator/Todos.app"
	rn_app="$DERIVED/rn/products/Release-iphonesimulator/RNTodo.app"
	size() { # APP: the bundle on disk and zipped (what an .ipa compresses to)
		local zip="$TMPDIR/size.zip"
		rm -f "$zip"
		ditto -c -k --keepParent "$1" "$zip"
		echo "{\"app_kb\": $(du -sk "$1" | cut -f1), \"zip_kb\": $(( $(stat -f %z "$zip") / 1024 ))}"
	}
	sizes="{\"tern\": $(size "$tern_app"), \"rn\": $(size "$rn_app")}"
else
	# Tern.
	rm -rf "$TERN_APP/.tern/native/android" "$TERN_APP/dist/android"
	gocache="$BENCH_CACHE/gocache-empty"
	rm -rf "$gocache"
	t=$(now); GOCACHE="$gocache" tern_build -android; rec tern_clean_cold "$(since "$t")"
	rm -rf "$gocache"
	rm -rf "$TERN_APP/.tern/native/android" "$TERN_APP/dist/android"
	t=$(now); tern_build -android; rec tern_clean "$(since "$t")"
	edit_source "$TERN_APP/src/App.svelte"
	t=$(now); tern_build -android; rec tern_incremental "$(since "$t")"
	undo_source "$TERN_APP/src/App.svelte"
	tern_build -android
	# React Native: the default APK (four ABIs) for its size, then arm64.
	(cd "$RN_APP/android" && ./gradlew --stop >/dev/null 2>&1 || true)
	rm -rf "$RN_APP/android/app/build" "$RN_APP/android/app/.cxx" "$RN_APP/android/build" "$RN_APP/android/.gradle"
	rn_android_build
	universal=$(stat -f %z "$RN_APP/android/app/build/outputs/apk/release/app-release.apk")
	(cd "$RN_APP/android" && ./gradlew --stop >/dev/null 2>&1 || true)
	rm -rf "$RN_APP/android/app/build" "$RN_APP/android/app/.cxx" "$RN_APP/android/build" "$RN_APP/android/.gradle"
	t=$(now); rn_android_build -PreactNativeArchitectures=arm64-v8a; rec rn_clean "$(since "$t")"
	edit_source "$RN_APP/App.tsx"
	t=$(now); rn_android_build -PreactNativeArchitectures=arm64-v8a; rec rn_incremental "$(since "$t")"
	undo_source "$RN_APP/App.tsx"
	rn_android_build -PreactNativeArchitectures=arm64-v8a
	(cd "$RN_APP/android" && ./gradlew --stop >/dev/null 2>&1 || true)
	tern_apk="$TERN_APP/dist/android/Todos.apk"
	rn_apk="$RN_APP/android/app/build/outputs/apk/release/app-release.apk"
	sizes="{\"tern\": {\"apk_kb\": $(( $(stat -f %z "$tern_apk") / 1024 ))}, \"rn\": {\"apk_kb\": $(( $(stat -f %z "$rn_apk") / 1024 )), \"apk_all_abis_kb\": $((universal / 1024))}}"
fi

times="{${TIMES%, }}"
echo "{\"platform\": \"$platform\", \"build_s\": $times, \"size\": $sizes, \"date\": \"$(date -u +%FT%TZ)\"}" | python3 -m json.tool > "$out"
cat "$out"

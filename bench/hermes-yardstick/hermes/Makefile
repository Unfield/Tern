# Builds hermes-host against Hermes as React Native 0.89 ships it: the
# release flavor of the prebuilt Hermes that bench/native-vs-rn's
# CocoaPods install fetched (its JSI headers, hermesc and the macOS
# hermesvm.framework). The pod cache's unpacked copy is the debug flavor
# (a Debug pod install), which is slower; this unpacks the release
# tarball that sits next to it instead. Nothing is downloaded. Output
# goes to OUT, on the external drive.
RN_PREBUILT ?= /Volumes/980 1TB/.cache/rn-bench/ReactNative-prebuilt
FLAVOR ?= release
OUT ?= /Volumes/980 1TB/.cache/hermes-yardstick
HERMES = $(OUT)/hermes-$(FLAVOR)/destroot
BUNDLE = ../../../examples/native-todo/core/bundle/app.js

# make can't take a path with a space as a target: everything is built
# in one recipe.
.PHONY: all
all:
	mkdir -p "$(OUT)/hermes-$(FLAVOR)"
	[ -d "$(HERMES)/include" ] || tar xzf "$(RN_PREBUILT)/hermes-ios-260318099.0.9-$(FLAVOR).tar.gz" \
		-C "$(OUT)/hermes-$(FLAVOR)" ./destroot/Library/Frameworks/macosx ./destroot/bin ./destroot/include
	clang++ -std=c++20 -O2 -DNDEBUG -Wall \
		-I"$(HERMES)/include" \
		-F"$(HERMES)/Library/Frameworks/macosx" -framework hermesvm \
		-Wl,-rpath,"$(HERMES)/Library/Frameworks/macosx" \
		-o "$(OUT)/hermes-host-$(FLAVOR)" host.cpp
	"$(HERMES)/bin/hermesc" -O -emit-binary -out "$(OUT)/app.hbc" $(BUNDLE) 2>/dev/null

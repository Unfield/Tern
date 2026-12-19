// Package fixture is native-modules' module with prebuilt libraries
// (docs/native/modules.md, Prebuilt libraries): its glue calls C code it
// doesn't compile.
//
// On iOS, binaries/TernFixtureFFI.xcframework is a static library with a
// module map and Swift bindings beside it (ternfixture.swift), the way
// binding generators ship Rust or C libraries, and
// binaries/TernFixtureKit.xcframework a dynamic framework, which the app
// embeds. On Android, binaries/ternfixture.aar has a JNI library, a Java
// class, a string resource, an asset and a manifest entry, and
// binaries/ternfixture-util.jar plain Java. binaries/src/build.sh builds
// them all.
package fixture

import "github.com/Unfield/Tern/mobile/module"

// Probe is what the glue found in the libraries.
type Probe struct {
	// Sum is a + b, from the C library.
	Sum int `json:"sum"`
	// Version is the C library's name and version.
	Version string `json:"version"`
	// Extras says what else of the libraries the app has: on Android,
	// the .aar's resource, asset and manifest entry and the jar's class;
	// on iOS, the embedded framework.
	Extras string `json:"extras"`
}

// Module is the fixture module; tern.json lists its package in
// mobile.modules.
var Module = &module.Module{
	Name: "fixture",
	IOS: module.IOS{
		Class: "FixtureModule",
		Frameworks: []module.Binary{
			{Path: "binaries/TernFixtureFFI.xcframework", Swift: []string{"ternfixture.swift"}},
			{Path: "binaries/TernFixtureKit.xcframework"},
		},
	},
	Android: module.Android{
		Class: "land.tern.example.fixture.FixtureModule",
		Libraries: []module.Binary{
			{Path: "binaries/ternfixture.aar"},
			{Path: "binaries/ternfixture-util.jar"},
		},
	},
	Setup: func(s *module.Setup) {
		// probe(a, b) asks the glue, which calls the libraries.
		s.Func("probe", func(c *module.Ctx, a, b int) (Probe, error) {
			var p Probe
			err := c.NativeInto(&p, "probe", a, b)
			return p, err
		})
	},
}

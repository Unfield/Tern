// Bindings for the fixture's C library, as a binding generator ships
// them next to its .xcframework: Swift that imports the framework's
// module (TernFixtureFFI) and wraps its functions.
import TernFixtureFFI

public func fixtureSum(_ a: Int32, _ b: Int32) -> Int32 {
    ternfixture_sum(a, b)
}

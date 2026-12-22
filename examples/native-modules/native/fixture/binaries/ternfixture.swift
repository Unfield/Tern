// Bindings for the fixture's C library, as a binding generator ships
// them next to its .xcframework: Swift that imports the framework's
// module (TernFixtureFFI) and wraps its functions.
import TernFixtureFFI

public func fixtureSum(_ a: Int32, _ b: Int32) -> Int32 {
    ternfixture_sum(a, b)
}

// Names Apple's frameworks use too, as generated bindings declare them
// (UniFFI's declare a protocol Logger, for one). The bindings are built
// into the app's module with Tern's Swift, which names Apple's types by
// their module (os.Logger, Foundation.Data) so that these don't shadow
// them: the app builds with them.
public protocol Logger {}
public struct Data {}
public enum Result {}
public struct URL {}
public protocol Error {}
public struct Notification {}
public final class Timer {}
public struct Date {}
public struct Bundle {}
public struct UUID {}
public struct Locale {}
public struct JSONDecoder {}
public final class UIImage {}

import UIKit

// The host on a Mac, with Mac Catalyst (tern native build -mac,
// experimental): the same UIKit host, in a window the user resizes. This
// file holds what only a Mac needs: the window's smallest size and the
// menu bar. Everything else runs as on iOS; docs/native/macos.md
// lists what works and what doesn't.

public enum TernMac {
    /// isMac reports whether the app runs on a Mac (Mac Catalyst).
    public static var isMac: Bool { ProcessInfo.processInfo.isMacCatalystApp }

    /// version is the system's version, such as 27.2.
    static var version: String {
        let v = ProcessInfo.processInfo.operatingSystemVersion
        return "\(v.majorVersion).\(v.minorVersion)" + (v.patchVersion > 0 ? ".\(v.patchVersion)" : "")
    }

    /// model is the Mac's model identifier, such as Mac14,3.
    static var model: String? {
        var size = 0
        guard sysctlbyname("hw.model", nil, &size, nil, 0) == 0, size > 0 else { return nil }
        var b = [CChar](repeating: 0, count: size)
        guard sysctlbyname("hw.model", &b, &size, nil, 0) == 0 else { return nil }
        return String(cString: b)
    }

    /// The window's smallest size: a narrow phone's width. The layout
    /// follows the window as it is resized above it. The first window
    /// opens at UIKit's default size (1024×768) and macOS remembers the
    /// size the user gives it: holding the scene at another size while it
    /// opens, or requestGeometryUpdate, didn't take in testing.
    static let minimumSize = CGSize(width: 320, height: 480)

    /// setUp gives a new window's scene its smallest size.
    public static func setUp(_ scene: UIWindowScene) {
        #if targetEnvironment(macCatalyst)
        scene.sizeRestrictions?.minimumSize = minimumSize
        #endif
    }

    /// buildMenu trims the menu bar UIKit gives a Mac app to what the host
    /// does: the Format menu (fonts, text styles) acts on rich text, which
    /// the app's fields don't have, and the window has no toolbar or
    /// sidebar for View's items to show.
    public static func buildMenu(_ builder: UIMenuBuilder) {
        guard builder.system == .main else { return }
        builder.remove(menu: .format)
        builder.remove(menu: .toolbar)
        builder.remove(menu: .sidebar)
    }
}

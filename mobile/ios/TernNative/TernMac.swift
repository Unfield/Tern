import Foundation
import UIKit

// The host on a Mac, with Mac Catalyst (tern native build -mac,
// experimental): the same UIKit host, in a window the user resizes. This
// file holds what only a Mac needs: the window's first and smallest
// size, the menu bar with the app's commands (data-native-menu,
// mobile/menus.go), the keyboard (keydown and keyup for the app, Tab
// between fields) and the cursor. Everything else runs as on iOS;
// docs/native/macos.md lists what works and what doesn't.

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

    /// directory is the app's own directory of a kind (Application
    /// Support, Caches). An app on iOS, and a sandboxed Mac app, has its
    /// own container; a Mac app without the sandbox shares the user's
    /// Library, so its directories are in a folder named by its bundle
    /// identifier, as Mac apps do.
    static func directory(_ kind: FileManager.SearchPathDirectory) -> Foundation.URL? {
        guard let d = FileManager.default.urls(for: kind, in: .userDomainMask).first else { return nil }
        if isMac && ProcessInfo.processInfo.environment["APP_SANDBOX_CONTAINER_ID"] == nil, let id = Foundation.Bundle.main.bundleIdentifier {
            return d.appendingPathComponent(id)
        }
        return d
    }

    // MARK: The window

    /// The window's smallest size: TernMacMinWindowSize in Info.plist
    /// (tern.json: mobile.mac.minWindowSize), else a narrow phone's.
    static var minimumSize: CGSize { size("TernMacMinWindowSize") ?? CGSize(width: 320, height: 480) }

    /// The first window's size: TernMacWindowSize in Info.plist
    /// (mobile.mac.windowSize); nil leaves UIKit's (1024×768).
    static var firstSize: CGSize? { size("TernMacWindowSize") }

    private static func size(_ key: String) -> CGSize? {
        guard let s = Foundation.Bundle.main.object(forInfoDictionaryKey: key) as? String else { return nil }
        let p = s.lowercased().split(separator: "x").compactMap { Double($0.trimmingCharacters(in: .whitespaces)) }
        return p.count == 2 && p[0] > 0 && p[1] > 0 ? CGSize(width: p[0], height: p[1]) : nil
    }

    /// setUp gives a new window's scene its smallest size and, the first
    /// time the app opens a window, its first size: the scene is held at
    /// that size while macOS places the window, then let go. macOS
    /// remembers the size the user gives the window after that.
    public static func setUp(_ scene: UIWindowScene) {
        #if targetEnvironment(macCatalyst)
        guard let r = scene.sizeRestrictions else { return }
        let min = minimumSize
        r.minimumSize = min
        let key = "TernMacWindowSized"
        // A test run (tern native test -mac) always starts at the first
        // size, so that its screenshots are alike.
        let testing = UserDefaults.standard.string(forKey: "TernScript") != nil
        if let first = firstSize, testing || !UserDefaults.standard.bool(forKey: key) {
            let w = Swift.max(first.width, min.width), h = Swift.max(first.height, min.height)
            r.minimumSize = CGSize(width: w, height: h)
            r.maximumSize = CGSize(width: w, height: h)
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.6) {
                r.maximumSize = CGSize(width: CGFloat.greatestFiniteMagnitude, height: CGFloat.greatestFiniteMagnitude)
                r.minimumSize = min
                if !testing { UserDefaults.standard.set(true, forKey: key) }
            }
        }
        #endif
    }

    /// activate brings the app to the front: started from a terminal
    /// (tern native dev -mac, tern native test -mac), its window would
    /// open behind it. AppKit's NSApplication, through the runtime, as
    /// UIKit has no call for it on a Mac.
    static func activate() {
        guard isMac, let cls = NSClassFromString("NSApplication") as? NSObject.Type,
            let app = cls.value(forKey: "sharedApplication") as? NSObject
        else { return }
        let sel = NSSelectorFromString("activate")
        if app.responds(to: sel) { app.perform(sel) }
    }

    // MARK: The cursor

    /// setCursor shows a CSS cursor (View.cu) over the app: pointer is
    /// the pointing hand; "" the arrow. AppKit's NSCursor, through the
    /// runtime: UIKit's pointer styles have no pointing hand on a Mac.
    static func setCursor(_ css: String) {
        guard isMac, let cls = NSClassFromString("NSCursor") as? NSObject.Type else { return }
        let name: String
        switch css {
        case "pointer": name = "pointingHandCursor"
        case "text": name = "IBeamCursor"
        case "not-allowed": name = "operationNotAllowedCursor"
        case "grab": name = "openHandCursor"
        case "grabbing": name = "closedHandCursor"
        case "crosshair": name = "crosshairCursor"
        case "col-resize", "ew-resize": name = "resizeLeftRightCursor"
        case "row-resize", "ns-resize": name = "resizeUpDownCursor"
        default: name = "arrowCursor"
        }
        let sel = NSSelectorFromString(name)
        guard cls.responds(to: sel), let c = cls.perform(sel)?.takeUnretainedValue() as? NSObject else { return }
        c.perform(NSSelectorFromString("set"))
    }

    // MARK: The menu bar

    /// A menu of the app's commands (mobile.Menu).
    struct Menu: Decodable, Equatable {
        let t: String
        let items: [Item]
        struct Item: Decodable, Equatable {
            let n: Int
            let s: String
            let k: String?
            let i: String?
            let off: Bool?
        }
    }

    /// The top screen's menus, as Go last sent them (a menu patch).
    static var menus: [Menu] = []

    /// setMenus takes a menu patch's menus and rebuilds the menu bar.
    static func setMenus(_ json: String) {
        let m = (try? Foundation.JSONDecoder().decode([Menu].self, from: Foundation.Data(json.utf8))) ?? []
        guard m != menus else { return }
        menus = m
        if isMac { UIMenuSystem.main.setNeedsRebuild() }
    }

    /// buildMenu trims the menu bar UIKit gives a Mac app to what the host
    /// does, and adds the app's menus: the Format menu (fonts, text
    /// styles) acts on rich text, which the app's fields don't have, and
    /// the window has no toolbar or sidebar for View's items to show.
    public static func buildMenu(_ builder: UIMenuBuilder) {
        guard builder.system == .main else { return }
        builder.remove(menu: .format)
        builder.remove(menu: .toolbar)
        builder.remove(menu: .sidebar)
        let standard: [String: UIMenu.Identifier] = ["file": .file, "edit": .edit, "view": .view, "window": .window, "help": .help]
        // A key equivalent the menu bar has already (⌘Q, ⌘C, ...) or an
        // earlier item took stays with that one: UIKit refuses a menu bar
        // with two commands on the same keys.
        var taken = Set<String>()
        func collect(_ e: UIMenuElement) {
            if let k = e as? UIKeyCommand, let input = k.input { taken.insert(keyName(input, k.modifierFlags)) }
            if let m = e as? UIMenu { m.children.forEach(collect) }
        }
        for id in [UIMenu.Identifier.application, .file, .edit, .view, .window, .help] {
            if let m = builder.menu(for: id) { collect(m) }
        }
        var after: UIMenu.Identifier = .view
        for (i, m) in menus.enumerated() {
            let items = m.items.map { command($0, &taken) }
            if let id = standard[m.t.lowercased()] {
                builder.insertChild(UIMenu(options: .displayInline, children: items), atStartOfMenu: id)
            } else {
                let id = UIMenu.Identifier("land.tern.menu.\(i)")
                builder.insertSibling(UIMenu(title: m.t, identifier: id, children: items), afterMenu: after)
                after = id
            }
        }
    }

    /// command makes a menu item, with its shortcut as a key command. Its
    /// action goes up the responder chain to the app delegate
    /// (TernApp.swift), which calls perform.
    private static func command(_ it: Menu.Item, _ taken: inout Set<String>) -> UIMenuElement {
        let image = it.i.flatMap { $0.isEmpty ? nil : UIKit.UIImage(systemName: $0) }
        let attrs: UIMenuElement.Attributes = it.off == true ? [.disabled] : []
        if let k = it.k, let (input, mods) = shortcut(k), taken.insert(keyName(input, mods)).inserted {
            let c = UIKeyCommand(title: it.s, image: image, action: #selector(TernMenuTarget.ternMenuCommand(_:)), input: input, modifierFlags: mods, propertyList: it.n)
            c.attributes = attrs
            if #available(iOS 15.0, *) { c.wantsPriorityOverSystemBehavior = true }
            return c
        }
        let c = UICommand(title: it.s, image: image, action: #selector(TernMenuTarget.ternMenuCommand(_:)), propertyList: it.n)
        c.attributes = attrs
        return c
    }

    /// keyName names a key equivalent, the same for the same keys.
    private static func keyName(_ input: String, _ mods: UIKeyModifierFlags) -> String {
        let m = mods.intersection([.command, .control, .alternate, .shift])
        return "\(m.rawValue)-\(input.lowercased())"
    }

    /// perform clicks the element of a menu item.
    public static func perform(_ command: UICommand) {
        guard let n = command.propertyList as? Int else { return }
        TernHostController.current?.send(n, "click")
    }

    /// shortcut parses a combo as hotkey() writes one, such as mod+shift+n,
    /// into a key command's input and modifiers: mod is ⌘.
    static func shortcut(_ combo: String) -> (String, UIKeyModifierFlags)? {
        let raw = combo.trimmingCharacters(in: .whitespaces)
        var parts = raw.split(separator: "+", omittingEmptySubsequences: false).map { $0.trimmingCharacters(in: .whitespaces).lowercased() }
        var key = parts.popLast() ?? ""
        if key.isEmpty && raw.hasSuffix("+") {
            key = "+"
            parts = parts.filter { !$0.isEmpty }
        }
        var mods: UIKeyModifierFlags = []
        for p in parts {
            switch p {
            case "mod", "meta", "cmd", "command": mods.insert(.command)
            case "ctrl", "control": mods.insert(.control)
            case "alt", "option", "opt": mods.insert(.alternate)
            case "shift": mods.insert(.shift)
            default: return nil
            }
        }
        let named: [String: String] = [
            "enter": "\r", "return": "\r", "escape": UIKeyCommand.inputEscape, "esc": UIKeyCommand.inputEscape,
            "tab": "\t", "space": " ", "backspace": "\u{8}", "delete": UIKeyCommand.inputDelete, "del": UIKeyCommand.inputDelete,
            "arrowup": UIKeyCommand.inputUpArrow, "up": UIKeyCommand.inputUpArrow,
            "arrowdown": UIKeyCommand.inputDownArrow, "down": UIKeyCommand.inputDownArrow,
            "arrowleft": UIKeyCommand.inputLeftArrow, "left": UIKeyCommand.inputLeftArrow,
            "arrowright": UIKeyCommand.inputRightArrow, "right": UIKeyCommand.inputRightArrow,
            "home": UIKeyCommand.inputHome, "end": UIKeyCommand.inputEnd,
            "pageup": UIKeyCommand.inputPageUp, "pagedown": UIKeyCommand.inputPageDown,
        ]
        if let n = named[key] { return (n, mods) }
        if key.hasPrefix("f"), let i = Int(key.dropFirst()), (1...12).contains(i) {
            return ([UIKeyCommand.f1, UIKeyCommand.f2, UIKeyCommand.f3, UIKeyCommand.f4, UIKeyCommand.f5, UIKeyCommand.f6,
                     UIKeyCommand.f7, UIKeyCommand.f8, UIKeyCommand.f9, UIKeyCommand.f10, UIKeyCommand.f11, UIKeyCommand.f12][i - 1], mods)
        }
        return key.count == 1 ? (key, mods) : nil
    }

    // MARK: The keyboard

    /// keyEvent is a key press as the web names it: key, code and the
    /// modifiers, for keydown and keyup.
    static func keyEvent(_ k: UIKey) -> [String: Any] {
        let mods = k.modifierFlags
        let named: [UIKeyboardHIDUsage: String] = [
            .keyboardReturnOrEnter: "Enter", .keypadEnter: "Enter", .keyboardEscape: "Escape", .keyboardTab: "Tab",
            .keyboardDeleteOrBackspace: "Backspace", .keyboardDeleteForward: "Delete", .keyboardSpacebar: " ",
            .keyboardUpArrow: "ArrowUp", .keyboardDownArrow: "ArrowDown", .keyboardLeftArrow: "ArrowLeft", .keyboardRightArrow: "ArrowRight",
            .keyboardHome: "Home", .keyboardEnd: "End", .keyboardPageUp: "PageUp", .keyboardPageDown: "PageDown",
            .keyboardLeftShift: "Shift", .keyboardRightShift: "Shift", .keyboardLeftControl: "Control", .keyboardRightControl: "Control",
            .keyboardLeftAlt: "Alt", .keyboardRightAlt: "Alt", .keyboardLeftGUI: "Meta", .keyboardRightGUI: "Meta",
        ]
        let hid = k.keyCode
        var key: String
        var code: String
        if let n = named[hid] {
            key = n
            code = n == " " ? "Space" : n
        } else if hid.rawValue >= UIKeyboardHIDUsage.keyboardF1.rawValue && hid.rawValue <= UIKeyboardHIDUsage.keyboardF12.rawValue {
            key = "F\(hid.rawValue - UIKeyboardHIDUsage.keyboardF1.rawValue + 1)"
            code = key
        } else {
            // A character: as typed, unless ⌘, ⌃ or ⌥ make it something
            // else; then the key's own, uppercase with Shift.
            if mods.isDisjoint(with: [.command, .control, .alternate]), !k.characters.isEmpty {
                key = k.characters
            } else {
                key = k.charactersIgnoringModifiers
                if mods.contains(.shift) { key = key.uppercased() }
            }
            let r = hid.rawValue
            if r >= UIKeyboardHIDUsage.keyboardA.rawValue && r <= UIKeyboardHIDUsage.keyboardZ.rawValue {
                code = "Key" + String(UnicodeScalar(UInt8(65 + r - UIKeyboardHIDUsage.keyboardA.rawValue)))
            } else if r >= UIKeyboardHIDUsage.keyboard1.rawValue && r <= UIKeyboardHIDUsage.keyboard0.rawValue {
                code = "Digit\((r - UIKeyboardHIDUsage.keyboard1.rawValue + 1) % 10)"
            } else {
                code = ""
            }
        }
        return ["key": key, "code": code, "metaKey": mods.contains(.command), "ctrlKey": mods.contains(.control),
                "altKey": mods.contains(.alternate), "shiftKey": mods.contains(.shift)]
    }
}

/// TernMenuTarget declares the menu items' action, which the app delegate
/// implements (TernApp.swift).
@objc public protocol TernMenuTarget {
    @objc func ternMenuCommand(_ sender: UICommand)
}

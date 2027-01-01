import Foundation
import CoreText
import Ternnative  // the app's Go side, built by gomobile bind from its package ternnative
import UIKit

// Tern Native's iOS host (experimental): it shows a Tern Native app as
// UIKit views. The Go side (package mobile) lays the app out and sends
// patches; this applies them to trees of views that mirror the elements,
// and sends taps, text input and scrolling back. Go runs on the main
// thread, inside each call.
//
// An app is a stack of screens in a UINavigationController: a Tern app's
// pages, which its router pushes and pops, or one screen for an app with
// one component; with tabs (tern.json's mobile.tabs), a UITabBarController
// with a navigation stack for each tab. Each screen has its own views,
// page, title and bar items. Timers and HTTP responses finish in Go on
// other threads; Go then wakes the host, which calls Tick on the main
// thread. The host follows the phone's dark mode: it tells Go, which lays
// an app with dark styles out again and says which scheme it used.
//
// An app's Xcode project compiles these files with the app's own gomobile
// framework, which must be named Ternnative: tern native build and tern
// native dev generate it (see docs/native/how-it-works.md). In the dev host, the
// bundle runs in QuickJS and comes from tern native dev, which tells the
// app when it changed; the host then reloads it.

/// One view as Go describes it (mobile.View).
public struct ViewSpec: Decodable, Equatable {
    public let t: String
    public let n: Int?
    public let x, y, w, h: Double
    public let c: [Double]
    public let r: Double?
    public let rc: Int?
    public let bw: Double?
    public let bc: [Double]
    public let be: String?
    public let fd: Double?
    public let hd: Bool?
    public let cl: Bool?
    public let nh: Bool?
    /// letter-spacing, which Go measured the text with.
    public let ls: Double?
    public let sx, sy: Bool?
    /// overscroll-behavior on the block axis: nil, contain or none.
    public let os: String?
    public let cw, ch: Double?
    public let s: String?
    public let b: Double?
    public let f: String?
    public let z: Double?
    public let fg: [Double]
    public let p: [Double]
    public let ph: String?
    public let lh: Double?
    /// A text field's text-align: nil for the start edge, or left, right or center.
    public let ta: String?
    public let it: String?
    public let on: Bool?
    public let tap: Bool?
    public let u: String?
    public let fit: String?
    // Web views (an <iframe>, mobile/frames.go): srcdoc, flags, Referer.
    public let doc: String?
    public let wf: Int?
    public let rp: String?
    public let o: String?
    public let rg: String?
    public let off: Bool?
    // Text fields (mobile/keyboard.go): keyboard, return key, autofill,
    // read only; autocapitalize, autocorrect and spellcheck.
    public let kb, ek, ac: String?
    public let cp, cr, sc: String?
    public let ro: Bool?
    // Gestures (TernGestures.swift): swipe actions, context menu, long
    // press, pull to refresh, drag.
    public let sw: String?
    public let cm: String?
    public let lp: Bool?
    public let rf: Int?
    public let pan: Bool?
    /// Reorder mode (TernReorder.swift): a row of a list in reorder mode,
    /// and its VoiceOver moves, "move label" lines.
    public let rr: Bool?
    public let mv: String?
    /// Seconds a turn takes: the view spins (a CSS spinner).
    public let sp: Double?
    /// A CSS animation (@keyframes) the view plays (TernMotion.swift css).
    public let ca: String?
    /// box-shadow: "x y blur spread r g b a", several separated by ";".
    public let sh: String?
    /// The look beyond fill and border (TernLook.swift): transform
    /// "sx sy rotate skew ox oy", gradient, outline "width offset r g b a".
    public let tf, gr, ol: String?
    /// position: sticky: "top max" (TernLook.swift).
    public let sk: String?
    /// appearance: none: a select without its own chevron.
    public let pl: Bool?
    // Accessibility (TernAccessibility.swift): role, name, flags, a
    // heading's level, value, hint, a range's "min max now", an item's
    // "pos size".
    public let role: String?
    public let a11y: String?
    public let ax: Int?
    public let lv: Int?
    public let av: String?
    public let ad: String?
    public let ar: String?
    public let `as`: String?
    // The pointer (TernPointer.swift): cursor, tooltip (title), and
    // pointermove while hovering.
    public let cu: String?
    public let tt: String?
    public let hm: Bool?
}

/// A tab of the tab bar (mobile.Tab).
public struct TabSpec: Decodable, Equatable {
    public let path: String
    public let title: String
    public let icon: String?
}

/// An item of a navigation bar (mobile.BarItem): a button that taps node
/// n, or with items a menu.
public struct BarSpec: Decodable, Equatable {
    public let n: Int?
    public let s: String?
    public let i: String?
    public let lead: Bool?
    public let off: Bool?
    public let bad: Bool?
    public let items: [BarSpec]?
    /// A round picture (data-native-avatar): its initials, and its image's URL.
    public let av: String?
    public let img: String?
    /// The initials' circle and text colors, as the page draws them.
    public let avbg: [Double]?
    public let avfg: [Double]?
    /// In a menu: a group shown in place, a checkable item's state
    /// ("on", "off") and whether it is a radio.
    public let grp: Bool?
    public let chk: String?
    public let radio: Bool?
}

/// One change to the views or the screens (mobile.Patch).
public struct Patch: Decodable {
    public let op: String
    public let s: Int?
    public let url: String?
    public let title: String?
    public let k: String?
    public let p: String?
    public let after: String?
    public let v: ViewSpec?
    public let from: String?
    public let to: String?
    public let dx: Double?
    public let dy: Double?
    public let w: Double?
    public let h: Double?
    public let bg: [Double]?
    public let tab: Int?
    public let tabs: [TabSpec]?
    public let bar: [BarSpec]?
    public let n: Int?
    /// A device request's arguments (JSON; TernDevice.swift).
    public let arg: String?
    /// A layer's type (TernLayers.swift).
    public let type: String?
    /// An animation (TernMotion.swift).
    public let an: String?
}

/// TernHostController shows a Tern Native app. Start it with props, the
/// JSON its root component gets.
open class TernHostController: UIViewController, UINavigationControllerDelegate, UITabBarControllerDelegate, UIAdaptivePresentationControllerDelegate, UIGestureRecognizerDelegate {
    /// The navigation stack: the first tab's, with tabs.
    public let nav = UINavigationController()
    /// The tab bar, when the app has tabs, and a navigation stack for each.
    public private(set) var tabBar: UITabBarController?
    public private(set) var navs: [UINavigationController] = []
    private var tabSpecs: [TabSpec] = []
    private var placeholders: [TernScreen] = []
    /// The screens, by id, and their order in the stack.
    public private(set) var screens: [Int: TernScreen] = [:]
    public private(set) var order: [Int] = []
    public var props = ""
    /// Called after the first screen is on screen.
    public var onStart: (() -> Void)?
    /// Logs a line: errors, and timings when verbose.
    public var log: (String) -> Void = { TernLog.shared.host($0) }
    public var verbose = false
    /// The host of the app's window, for the menu bar's commands
    /// (TernMac.swift).
    public internal(set) static weak var current: TernHostController?
    /// The dev server's URL in the dev host, nil in an app.
    public private(set) var devServer: String?
    /// The app's server: -TernServer from the launch arguments, or the
    /// one the build has (tern.json: mobile.server).
    public var server: String? = UserDefaults.standard.string(forKey: "TernServer")

    /// Every screen's views, by key (keys are unique across screens).
    public var views: [String: UIView] {
        var all: [String: UIView] = [:]
        for s in screens.values { all.merge(s.views) { a, _ in a } }
        return all
    }

    /// The node of the swipe action labeled label of the topmost row on
    /// screen that has one, or nil: what a full swipe on that row would
    /// click (benchmarks and tests).
    public func swipeAction(_ label: String) -> Int? {
        var best: (y: CGFloat, node: Int)?
        for case let b as TernBox in views.values where b.window != nil {
            guard let sw = b.swipe, let a = (sw.trailing + sw.leading).first(where: { $0.label == label }) else { continue }
            let y = b.convert(CGPoint.zero, to: nil).y
            if best == nil || y < best!.y { best = (y, a.node) }
        }
        return best?.node
    }

    private var fonts: [String: String] = [:]  // font key -> PostScript name
    private var fontCache: [FontKey: UIFont] = [:]
    private var started = false
    private var shown = false
    private let decoder = Foundation.JSONDecoder()
    /// Haptic feedback and vibration (TernGestures.swift).
    let feedback = TernFeedback()
    /// The web's device APIs: location, clipboard, sharing, files
    /// (TernDevice.swift).
    public private(set) lazy var device = TernDevice(host: self)
    /// Native modules' glue (TernModules.swift).
    public private(set) lazy var modules = TernModules(host: self)
    /// How long the last apply took to decode its patches, for -verbose.
    private var decodeMs = 0.0
    /// Go has something for Tick; tickObserver delivers it.
    private var tickWanted = false
    private var tickObserver: CFRunLoopObserver?
    private let placeholder = TernScreen(id: 0)
    private(set) var viewport = CGSize.zero
    /// Screens that hide the tab bar (data-native-tabs="hidden"), the
    /// height the bar takes from the viewport, and whether it is hidden.
    private var noTabs = Set<Int>()
    private var tabRoom: CGFloat = 0
    private var tabsHidden = false
    /// The host hid the tab bar (a stack's first screen, or a screen that
    /// said so after its push), rather than UIKit's push.
    private var tabsHiddenByHost = false
    /// The stacks presented over the tab shown (a link's
    /// data-native-presentation), bottom first: the stack's index (its
    /// screens' tabIndex), its navigation controller and its style.
    private var modals: [(index: Int, nav: UINavigationController, style: String)] = []
    // The dev host loads the bundle off the main thread (see load).
    private var loading = false
    private var loadAgain = false
    private var tickPending = false
    private var running = false

    open override func viewDidLoad() {
        super.viewDidLoad()
        if UserDefaults.standard.bool(forKey: "TernVerbose") { verbose = true }
        // The app's console and errors go to os_log (TernLog.swift).
        TernnativeSetLogger(TernLog.shared)
        // A Mac: a pointer that hovers, and a keyboard (TernMac.swift).
        TernnativeSetDesktop(TernMac.isMac)
        TernHostController.current = self
        // Start needs the viewport, which UIKit knows once it has laid
        // the window out: meanwhile, the app's modules run and the system
        // font is measured, on other threads.
        TernnativePrepare()
        SystemFonts.shared.prepare()
        // The app's scheme decides the bars' and the controls' (Go says
        // which, in a scheme patch); until then, the phone's.
        view.backgroundColor = .systemBackground
        nav.delegate = self
        watchBackSwipe(nav)
        nav.navigationBar.prefersLargeTitles = true
        placeholder.host = self
        placeholder.navigationItem.largeTitleDisplayMode = .always
        nav.setViewControllers([placeholder], animated: false)
        navs = [nav]
        placeholders = [placeholder]
        addChild(nav)
        nav.view.frame = view.bounds
        nav.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.addSubview(nav.view)
        nav.didMove(toParent: self)
    }

    open override func viewDidLayoutSubviews() {
        super.viewDidLayoutSubviews()
        guard !started else { return }
        // The area under a large title: the placeholder screen's, once
        // its stack has laid it out under the bar. Until then its safe
        // area is empty, and the viewport would be the whole display.
        nav.view.layoutIfNeeded()
        placeholder.view.layoutIfNeeded()
        let area = placeholder.contentArea
        guard area.width > 0, area.height > 0 else { return }
        guard placeholder.view.safeAreaInsets.top > view.safeAreaInsets.top else {
            DispatchQueue.main.async { [weak self] in self?.view.setNeedsLayout() }
            return
        }
        started = true
        largeBarTop = placeholder.view.safeAreaInsets.top
        watchScheme()
        // Until a transparent bar's screen says, the status bar and a
        // bar's usual height.
        safeTopSent = view.safeAreaInsets.top + 44
        _ = TernnativeSetSafeArea(Double(safeTopSent), 0, 0, 0)
        statusSent = view.safeAreaInsets.top
        _ = TernnativeSetStatusBar(Double(statusSent))
        start(CGSize(width: area.width, height: view.bounds.height - view.safeAreaInsets.bottom - largeBarTop))
    }

    open override func viewSafeAreaInsetsDidChange() {
        super.viewSafeAreaInsetsDidChange()
        statusBarChanged()
    }

    // MARK: Dark mode

    /// The phone's dark mode, as Go was last told.
    private var phoneDark = false
    private var darkPending = false
    private var preferencesPending = false

    /// watchScheme tells Go the phone's scheme, and again whenever it
    /// changes. The window's traits are the phone's: the host's own
    /// follow the app's scheme (overrideUserInterfaceStyle), which an app
    /// without dark styles keeps light.
    private func watchScheme() {
        guard let window = view.window else { return }
        phoneDark = window.traitCollection.userInterfaceStyle == .dark
        _ = TernnativeSetDark(phoneDark)
        window.registerForTraitChanges([UITraitUserInterfaceStyle.self]) { [weak self] (w: UIWindow, _: UITraitCollection) in
            self?.schemeChanged(w.traitCollection.userInterfaceStyle == .dark)
        }
    }

    private func schemeChanged(_ dark: Bool) {
        guard dark != phoneDark else { return }
        phoneDark = dark
        if loading {
            darkPending = true
            return
        }
        let t0 = CACurrentMediaTime()
        let n = apply(TernnativeSetDark(dark))
        if verbose { log(String(format: "scheme %@: %.2f ms, %d patches; go %@", dark ? "dark" : "light", (CACurrentMediaTime() - t0) * 1000, n, TernnativeStats())) }
    }

    /// preferencesChanged tells Go that the text size, reduced motion or
    /// more contrast changed: it lays the app out again.
    func preferencesChanged() {
        guard started else { return }
        if loading {
            preferencesPending = true
            return
        }
        let t0 = CACurrentMediaTime()
        let n = apply(preferences())
        if verbose { log(String(format: "preferences (text %.2f): %.2f ms, %d patches", Self.textScale, (CACurrentMediaTime() - t0) * 1000, n)) }
    }

    /// rtl: the app is right to left (a dir patch).
    private var rtl = false

    /// useDir lays the navigation and tab bars out in the app's
    /// direction, which also turns pushes and the back swipe (from the
    /// right edge in a right-to-left app). Go lays the screens' content
    /// out itself.
    private func useDir(_ dir: String) {
        let r = dir == "rtl"
        guard r != rtl else { return }
        rtl = r
        mirror()
    }

    /// mirror applies the direction to the bars, including tabs' new ones.
    private func mirror() {
        let a: UISemanticContentAttribute = rtl ? .forceRightToLeft : .forceLeftToRight
        if #available(iOS 17.0, *) {
            traitOverrides.layoutDirection = rtl ? .rightToLeft : .leftToRight
        }
        view.semanticContentAttribute = a
        for nc in [nav] + navs {
            nc.view.semanticContentAttribute = a
            nc.navigationBar.semanticContentAttribute = a
        }
        if let tb = tabBar {
            tb.view.semanticContentAttribute = a
            tb.tabBar.semanticContentAttribute = a
        }
    }

    /// The app's tint (mobile.tint), nil for the system's.
    private(set) var tint: UIColor?

    /// useLook applies the app's appearance and tint (a look patch). An
    /// app that keeps one appearance (mobile.appearance dark or light)
    /// sets it on the window, so that what UIKit shows outside the host's
    /// views (the keyboard, alerts, action sheets, menus, presented
    /// sheets) has it too; a built app also has it in its Info.plist
    /// (UIUserInterfaceStyle), from the launch screen on. The tint is
    /// the window's: bar buttons, the back arrow, the selected tab, and
    /// the controls that use the tint (sliders, date pickers, carets,
    /// checkboxes, alert buttons).
    private func useLook(_ appearance: String, _ hex: String) {
        guard let window = view.window else { return }
        let style: UIUserInterfaceStyle = appearance == "dark" ? .dark : appearance == "light" ? .light : .unspecified
        if window.overrideUserInterfaceStyle != style { window.overrideUserInterfaceStyle = style }
        let t = hex.isEmpty ? nil : Self.hexColor(hex)
        if t != tint {
            tint = t
            window.tintColor = t
            for nc in [nav] + navs + modals.map({ $0.nav }) { nc.navigationBar.tintColor = t }
            for sc in screens.values { sc.retint() }
        }
    }

    /// hexColor reads #rrggbbaa.
    static func hexColor(_ hex: String) -> UIColor? {
        let h = hex.hasPrefix("#") ? String(hex.dropFirst()) : hex
        guard h.count == 8, let v = UInt64(h, radix: 16) else { return nil }
        return UIColor(red: CGFloat((v >> 24) & 0xff) / 255, green: CGFloat((v >> 16) & 0xff) / 255,
                       blue: CGFloat((v >> 8) & 0xff) / 255, alpha: CGFloat(v & 0xff) / 255)
    }

    /// useScheme shows the bars, the status bar and the controls in the
    /// scheme the app is laid out in.
    private func useScheme(_ scheme: String) {
        let style: UIUserInterfaceStyle = scheme == "dark" ? .dark : .light
        guard overrideUserInterfaceStyle != style else { return }
        overrideUserInterfaceStyle = style
        setNeedsStatusBarAppearanceUpdate()
    }

    /// The size layout gives a screen: the width of the window's safe
    /// area, and the height under a large title.
    func screenResized(_ s: TernScreen) {
        guard started, s === topScreen else { return }
        // A small bar's height, from the screen on top once UIKit has laid
        // it out under one (not in the middle of a push or a pop).
        // Not from a screen with a search field: it makes its bar taller,
        // and the screens pushed after it would start that much too low.
        if !s.fullBleed, s.navigationItem.largeTitleDisplayMode != .always, s.view.window != nil,
           s.navigationItem.searchController == nil,
           let nc = s.navigationController, !nc.isNavigationBarHidden, nc.transitionCoordinator == nil,
           !modals.contains(where: { $0.nav === nc })
        {
            let top = s.view.safeAreaInsets.top
            if top > view.safeAreaInsets.top, abs(top - smallBarTop) > 0.5 {
                smallBarTop = top
                if verbose { log(String(format: "small bar top %.0f (large %.0f)", top, largeBarTop)) }
            }
        }
        let area = s.contentArea
        if abs(area.width - viewport.width) > 0.5 {
            viewport = CGSize(width: area.width, height: viewport.height)
            apply(TernnativeResize(Double(area.width), Double(viewport.height)))
        }
        // A rotation changes the height too.
        fitViewport()
    }

    /// The tab shown (0 without tabs).
    private var activeTab: Int { tabBar?.selectedIndex ?? 0 }

    /// The navigation stack shown.
    public var currentNav: UINavigationController { modals.last?.nav ?? (navs.indices.contains(activeTab) ? navs[activeTab] : nav) }

    /// The stack shown: the top presented one, else the tab's.
    private var shownStack: Int { modals.last?.index ?? activeTab }

    private var topScreen: TernScreen? {
        order.reversed().lazy.compactMap { self.screens[$0] }.first { $0.tabIndex == self.shownStack }
            ?? order.last.flatMap { screens[$0] }
    }

    /// The system runs low on memory: the Go heap gives back what it
    /// doesn't use.
    open override func didReceiveMemoryWarning() {
        super.didReceiveMemoryWarning()
        TernnativeTrimMemory()
    }

    private func start(_ size: CGSize) {
        var err: NSError?
        let t00 = CACurrentMediaTime()
        TernnativeSetFonts(SystemFonts.shared, &err)
        let tFonts = CACurrentMediaTime()
        if let err { log("system font: \(err.localizedDescription)") }
        if let dir = TernMac.directory(.applicationSupportDirectory)?.appendingPathComponent("tern") {
            TernnativeSetDataDir(dir.path)
            TernCrashes.start()
        }
        if let dir = TernMac.directory(.cachesDirectory)?.appendingPathComponent("tern-pages") {
            TernnativeSetCacheDir(dir.path)
        }
        TernnativeSetTimeZone(TimeZone.current.identifier, TimeZone.current.secondsFromGMT())
        if let server { TernnativeSetServer(server) }
        // An app the background started (TernBackground) starts again here,
        // with its screens.
        TernBackground.shared.hostStarted()
        TernnativeSetWaker(Waker { [weak self] in self?.wake() })
        device.start()
        preferences()
        watchPreferences()
        startDev()
        viewport = size
        if devServer != nil {
            waitForDev(nil)
            load()
            return
        }
        let t = CACurrentMediaTime()
        let json = TernnativeStart(Double(size.width), Double(size.height), props, &err)
        if let err {
            fail(devServer == nil ? "The app couldn't start" : "The app couldn't start in the dev host", err.localizedDescription)
            return
        }
        let tGo = CACurrentMediaTime()
        registerFonts()
        let tReg = CACurrentMediaTime()
        apply(json)
        running = true
        let tApply = CACurrentMediaTime()
        TernnativeShown((CACurrentMediaTime() - t) * 1000)
        if verbose {
            log(String(format: "start: fonts %.2f ms, pre %.2f ms, go %.2f ms, register %.2f ms, apply %.2f ms", (tFonts - t00) * 1000, (t - tFonts) * 1000, (tGo - t) * 1000, (tReg - tGo) * 1000, (tApply - tReg) * 1000))
        }
    }

    // MARK: Waking

    /// wake runs on any thread: Go has timers or responses for Tick.
    /// Tick runs once the main run loop is about to sleep, after Core
    /// Animation committed what the last event or tick changed: work an
    /// app queues for later (a long list's next rows, setTimeout(fn, 0))
    /// never holds back a frame, and a burst of wakes is one Tick.
    private func wake() {
        DispatchQueue.main.async { [weak self] in
            guard let self else { return }
            self.tickWanted = true
            if self.tickObserver == nil {
                // After Core Animation's commit (2_000_000) and other
                // observers that look at what it committed.
                let o = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.beforeWaiting.rawValue, true, 3_000_000) { [weak self] _, _ in
                    guard let self, self.tickWanted else { return }
                    self.tickWanted = false
                    self.tick()
                    // The run loop was about to sleep: one more pass commits
                    // what the tick changed.
                    CFRunLoopWakeUp(CFRunLoopGetMain())
                }
                CFRunLoopAddObserver(CFRunLoopGetMain(), o, .commonModes)
                self.tickObserver = o
            }
        }
    }

    /// tick delivers timers and responses to the app and applies the patches.
    public func tick() {
        if loading {
            tickPending = true
            return
        }
        var err: NSError?
        let t0 = CACurrentMediaTime()
        let out = TernnativeTick(&err)
        if let err {
            report("timer or response", err)
            return
        }
        let n = apply(out)
        if verbose, n > 0 { log(String(format: "tick: %.2f ms, %d patches; go %@", (CACurrentMediaTime() - t0) * 1000, n, TernnativeStats())) }
    }

    private func report(_ what: String, _ err: NSError) {
        // Go has logged it, with the stack (TernLog).
        if devServer != nil {
            fail("Error in \(what)", err.localizedDescription)
        }
    }

    // MARK: The keyboard (a Mac, an iPad with a keyboard)

    /// The host takes the keyboard when no field has it, so that key
    /// presses reach the app (keydown, keyup) on a Mac.
    open override var canBecomeFirstResponder: Bool { TernMac.isMac }

    open override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        if TernMac.isMac { _ = becomeFirstResponder() } else { tapAway.watch(view.window, self) }
    }

    /// Closes the keyboard on a tap beside the field.
    let tapAway = TernTapAway()

    /// owner is the node of the element v draws, 0 for the page itself,
    /// nil for a view that isn't the app's (a bar, an alert).
    func owner(_ view: UIView?) -> Int? {
        var v = view, r: UIResponder? = view, node = 0
        while let c = v {
            if node == 0, let t = c as? TernView { node = t.node }
            v = c.superview
        }
        if node != 0 { return node }
        while let c = r {
            if c is TernScreen || c is TernSheetController { return 0 }
            r = c.next
        }
        return nil
    }

    /// typing reports whether a text field or area of the top screen has
    /// the keyboard.
    var typing: Bool {
        guard let s = topScreen else { return false }
        return s.views.values.contains { ($0 is UITextField || $0 is UITextView) && $0.isFirstResponder }
    }

    open override func pressesBegan(_ presses: Set<UIPress>, with event: UIPressesEvent?) {
        keys(presses, "keydown")
        super.pressesBegan(presses, with: event)
    }

    open override func pressesEnded(_ presses: Set<UIPress>, with event: UIPressesEvent?) {
        keys(presses, "keyup")
        super.pressesEnded(presses, with: event)
    }

    /// keys sends a hardware keyboard's presses to the app, to the
    /// focused element (Go picks it) or the screen: as a browser does,
    /// so that hotkey() and keydown listeners work. While a field has
    /// the keyboard only presses with ⌘ or ⌃, and Escape, are sent: the
    /// field handles typing (and Return, as on iOS).
    private func keys(_ presses: Set<UIPress>, _ type: String) {
        guard TernMac.isMac, started, !loading else { return }
        let typing = self.typing
        for p in presses {
            guard let k = p.key else { continue }
            if typing && k.keyCode != .keyboardEscape && k.modifierFlags.isDisjoint(with: [.command, .control]) { continue }
            send(0, type, TernMac.keyEvent(k))
        }
    }

    /// Tab and Shift-Tab move the keyboard between the top screen's
    /// fields, as on a Mac (and in a browser).
    private var fieldCommands: [UIKeyCommand] {
        guard TernMac.isMac else { return [] }
        let next = UIKeyCommand(input: "\t", modifierFlags: [], action: #selector(nextField))
        let previous = UIKeyCommand(input: "\t", modifierFlags: .shift, action: #selector(previousField))
        for c in [next, previous] { c.wantsPriorityOverSystemBehavior = true }
        var all = [next, previous]
        // Pull to refresh is ⌘R on a Mac (TernScreen.refresh).
        if let s = topScreen, s.canRefresh { all.append(UIKeyCommand(input: "r", modifierFlags: .command, action: #selector(refreshKey))) }
        return all
    }

    @objc private func refreshKey() { _ = topScreen?.pullToRefresh() }

    @objc private func nextField() { moveFocus(1) }
    @objc private func previousField() { moveFocus(-1) }

    /// moveFocus gives the keyboard to the next (by) field of the top
    /// screen, in reading order, round to the first.
    func moveFocus(_ by: Int) {
        guard let s = topScreen else { return }
        let fields = s.ordered(UIView.self).filter { v in
            guard v.window != nil, !v.isHidden, v.alpha > 0.01 else { return false }
            if let f = v as? TernField { return f.isEnabled && !f.readOnly }
            if let a = v as? TernTextArea { return a.isEditable }
            return false
        }
        guard !fields.isEmpty else { return }
        let i = fields.firstIndex { $0.isFirstResponder }
        let j = i.map { ($0 + by + fields.count) % fields.count } ?? (by > 0 ? 0 : fields.count - 1)
        _ = fields[j].becomeFirstResponder()
    }

    /// fieldEnded: when no field has the keyboard after one let it go,
    /// the host takes it again.
    func fieldEnded() {
        guard TernMac.isMac else { return }
        DispatchQueue.main.async { [weak self] in
            guard let self, !self.typing else { return }
            _ = self.becomeFirstResponder()
        }
    }

    // MARK: Dev host

    /// startDev connects the dev host to tern native dev: the URL comes
    /// from the launch argument -TernDevURL, which tern native dev passes;
    /// launched from the home screen, from the last launch by tern native
    /// dev, or from TernDevURL in Info.plist (the Mac's Bonjour name).
    private func startDev() {
        guard TernnativeIsDevHost() else { return }
        let defaults = UserDefaults.standard
        let arg = defaults.volatileDomain(forName: UserDefaults.argumentDomain)["TernDevURL"] as? String
        if let arg { defaults.set(arg, forKey: "TernLastDevURL") }
        let url = arg ?? defaults.string(forKey: "TernLastDevURL")
            ?? Foundation.Bundle.main.object(forInfoDictionaryKey: "TernDevURL") as? String ?? ""
        devServer = url
        TernnativeConfigure(url)
        TernnativeWatch(DevListener { [weak self] in self?.reload() })
    }

    /// reload loads the bundle from tern native dev again, after a change
    /// or when tern native dev comes back.
    public func reload() {
        guard started, devServer != nil else { return }
        load()
    }

    /// load fetches the bundle from tern native dev and runs it, off the
    /// main thread: tern native dev may be slow, stopped or out of reach,
    /// and iOS ends an app whose main thread waits more than a few seconds
    /// at launch. Ticks and events wait until it is done.
    private func load() {
        if loading {
            loadAgain = true
            return
        }
        loading = true
        let first = !running
        let size = viewport, props = self.props
        let t = CACurrentMediaTime()
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            var err: NSError?
            let json = first
                ? TernnativeStart(Double(size.width), Double(size.height), props, &err)
                : TernnativeReload(&err)
            DispatchQueue.main.async {
                guard let self else { return }
                self.loading = false
                self.loaded(json, err, t)
                // A keyboard that opened or closed while it loaded.
                self.topScreen?.remeasureKeyboard()
                if self.darkPending {
                    self.darkPending = false
                    self.apply(TernnativeSetDark(self.phoneDark))
                }
                if self.preferencesPending {
                    self.preferencesPending = false
                    self.apply(self.preferences())
                }
                if self.loadAgain {
                    self.loadAgain = false
                    self.load()
                } else if self.tickPending {
                    self.tickPending = false
                    self.tick()
                }
            }
        }
    }

    private func loaded(_ json: String, _ err: NSError?, _ t: CFTimeInterval) {
        if let err {
            let msg = err.localizedDescription
            if msg.hasPrefix("can't reach tern native dev") {
                // Watch starts the app when tern native dev is back.
                if running { log(msg) } else { waitForDev(msg) }
            } else {
                fail(running ? "Build or start failed" : "The app couldn't start in the dev host", msg)
            }
            return
        }
        hideError()
        registerFonts()
        let n = apply(json)
        running = true
        TernnativeShown((CACurrentMediaTime() - t) * 1000)
        if verbose { log("loaded: \(n) patches") }
    }

    /// waitForDev says that the dev host waits for tern native dev, and
    /// how to start it; detail is why the last try failed.
    private func waitForDev(_ detail: String?) {
        errorView?.removeFromSuperview()
        let box = UIView(frame: view.bounds)
        box.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        box.backgroundColor = .systemBackground
        let spinner = UIActivityIndicatorView(style: .medium)
        spinner.startAnimating()
        let text = UILabel()
        text.numberOfLines = 0
        text.textAlignment = .center
        let body = NSMutableAttributedString(
            string: "Waiting for tern native dev\n\n",
            attributes: [.font: UIFont.preferredFont(forTextStyle: .headline), .foregroundColor: UIColor.label])
        let secondary: [NSAttributedString.Key: Any] = [.font: UIFont.preferredFont(forTextStyle: .subheadline), .foregroundColor: UIColor.secondaryLabel]
        let code: [NSAttributedString.Key: Any] = [.font: UIFont.monospacedSystemFont(ofSize: 13, weight: .regular), .foregroundColor: UIColor.label]
        if TernMac.isMac {
            body.append(NSAttributedString(string: "In your app's folder:\n", attributes: secondary))
            body.append(NSAttributedString(string: "go tool tern native dev -mac\n\n", attributes: code))
            body.append(NSAttributedString(string: "The app starts as soon as tern native dev answers at\n", attributes: secondary))
        } else {
            body.append(NSAttributedString(string: "On your Mac, in your app's folder:\n", attributes: secondary))
            body.append(NSAttributedString(string: "go tool tern native dev -device\n\n", attributes: code))
            body.append(NSAttributedString(
                string: "The iPhone and the Mac need the same Wi-Fi, and TernDev needs Local Network access (Settings › Privacy & Security › Local Network). The app starts as soon as tern native dev answers at\n",
                attributes: secondary))
        }
        body.append(NSAttributedString(string: devServer ?? "", attributes: code))
        if let detail {
            body.append(NSAttributedString(
                string: "\n\n" + detail,
                attributes: [.font: UIFont.preferredFont(forTextStyle: .caption2), .foregroundColor: UIColor.tertiaryLabel]))
        }
        text.attributedText = body
        let stack = UIStackView(arrangedSubviews: [spinner, text])
        stack.axis = .vertical
        stack.spacing = 16
        stack.translatesAutoresizingMaskIntoConstraints = false
        box.addSubview(stack)
        NSLayoutConstraint.activate([
            stack.leadingAnchor.constraint(equalTo: box.layoutMarginsGuide.leadingAnchor, constant: 8),
            stack.trailingAnchor.constraint(equalTo: box.layoutMarginsGuide.trailingAnchor, constant: -8),
            stack.centerYAnchor.constraint(equalTo: box.centerYAnchor),
        ])
        view.addSubview(box)
        errorView = box
    }

    private var errorView: UIView?

    /// fail shows an error over the app: red, with the message, as React
    /// Native's red box. In the dev host it goes away with the next reload
    /// that works, or with a tap.
    public func fail(_ title: String, _ message: String) {
        log("\(title): \(message)")
        errorView?.removeFromSuperview()
        let box = UIView(frame: view.bounds)
        box.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        box.backgroundColor = UIColor(red: 0.75, green: 0.1, blue: 0.1, alpha: 1)
        let text = UITextView()
        text.translatesAutoresizingMaskIntoConstraints = false
        text.backgroundColor = .clear
        text.isEditable = false
        text.textColor = .white
        text.textContainerInset = UIEdgeInsets(top: 12, left: 16, bottom: 24, right: 16)
        let body = NSMutableAttributedString(
            string: title + "\n\n",
            attributes: [.font: UIFont.boldSystemFont(ofSize: 20), .foregroundColor: UIColor.white])
        body.append(NSAttributedString(
            string: message,
            attributes: [.font: UIFont.monospacedSystemFont(ofSize: 13, weight: .regular), .foregroundColor: UIColor.white]))
        if devServer != nil {
            body.append(NSAttributedString(
                string: "\n\nFix the code and save: the app reloads. Tap to dismiss.",
                attributes: [.font: UIFont.systemFont(ofSize: 14), .foregroundColor: UIColor(white: 1, alpha: 0.75)]))
        }
        text.attributedText = body
        box.addSubview(text)
        NSLayoutConstraint.activate([
            text.leadingAnchor.constraint(equalTo: box.leadingAnchor),
            text.trailingAnchor.constraint(equalTo: box.trailingAnchor),
            text.topAnchor.constraint(equalTo: box.safeAreaLayoutGuide.topAnchor),
            text.bottomAnchor.constraint(equalTo: box.bottomAnchor),
        ])
        box.addGestureRecognizer(UITapGestureRecognizer(target: self, action: #selector(hideError)))
        // The text covers the box: a tap on it dismisses too (a long press
        // still selects, to copy the error).
        text.addGestureRecognizer(UITapGestureRecognizer(target: self, action: #selector(hideError)))
        view.addSubview(box)
        errorView = box
    }

    @objc public func hideError() {
        errorView?.removeFromSuperview()
        errorView = nil
    }

    /// registerFonts makes the Go fonts available to UIKit, so that text in
    /// them is as wide here as in the layout.
    private func registerFonts() {
        for i in 0..<TernnativeFontCount() {
            let key = TernnativeFontKey(i)
            guard fonts[key] == nil, let data = TernnativeFontData(i), let provider = CGDataProvider(data: data as CFData),
                let font = CGFont(provider)
            else { continue }
            var err: Unmanaged<CFError>?
            CTFontManagerRegisterGraphicsFont(font, &err)
            if let name = font.postScriptName as String? {
                fonts[key] = name
            }
        }
    }

    // MARK: Events

    /// send dispatches an event to a node in Go and applies the patches.
    @discardableResult
    public func send(_ node: Int, _ type: String, _ detail: [String: Any]? = nil) -> (go: Double, apply: Double, patches: Int) {
        if applyDepth > 0 {
            // An event that applying patches caused (a focused field that
            // goes away ends editing: change, blur, focusout): Go hears it
            // once the patches are in, or the rest of them, made before
            // it, would overwrite what it changes.
            afterApply.append { [weak self] in _ = self?.send(node, type, detail) }
            return (0, 0, 0)
        }
        if type == "click" || type == "pointerup" || type == "touchend" { lastTarget = node }
        var json = ""
        if let detail, let d = try? JSONSerialization.data(withJSONObject: detail) {
            json = String(decoding: d, as: UTF8.self)
        }
        if loading { return (0, 0, 0) }
        let t0 = CACurrentMediaTime()
        var err: NSError?
        let out = TernnativeEvent(node, type, json, &err)
        let t1 = CACurrentMediaTime()
        if let err {
            report("\(type) handler", err)
            return (0, 0, 0)
        }
        let n = apply(out)
        let t2 = CACurrentMediaTime()
        if verbose {
            log(String(format: "event %@ #%d: go %.2f ms, apply %.2f ms (decode %.2f), %d patches; go %@", type, node, (t1 - t0) * 1000, (t2 - t1) * 1000, decodeMs, n, TernnativeStats()))
        }
        return (t1 - t0, t2 - t1, n)
    }

    /// The node of the last tap, for what a tap opens next to its element
    /// (the paste button, TernDevice).
    private var lastTarget = 0

    /// lastTapped is the view of the element the user tapped last, if it
    /// is still there.
    func lastTapped() -> UIView? {
        shownView(lastTarget)
    }

    /// shownView is the view of node, if it has one on screen.
    func shownView(_ node: Int) -> UIView? {
        guard node != 0 else { return nil }
        for s in screens.values {
            if let v = s.views["e\(node)"], v.window != nil { return v }
        }
        return nil
    }

    /// reportScroll tells Go that a scroll view (node 0: the page of the
    /// top screen) is at offset.
    public func reportScroll(_ node: Int, _ offset: CGPoint) {
        guard let s = node == 0 ? topScreen : screens.values.first(where: { $0.views["e\(node)"] != nil }) else { return }
        s.reportScroll(node, offset)
    }

    func scrolled(_ screen: Int, _ node: Int, _ o: CGPoint) {
        apply(TernnativeScrollScreen(screen, node, Double(o.x), Double(o.y)))
    }

    /// The screen each navigation controller showed last (didShow).
    private var shownScreen: [ObjectIdentifier: Int] = [:]

    /// The keyboard's height over the top screen's page, as Go was told.
    private var keyboardShown: CGFloat = 0

    /// How deep apply(_ json:) is, and what waits until it is done: events
    /// the patches caused (send).
    private var applyDepth = 0
    private var afterApply: [() -> Void] = []

    /// afterApplying runs what waited for the patches, then measures the
    /// keyboard against the screen on top: it may have closed (its field
    /// went away), or the screen's bar, and so its page, changed.
    private func afterApplying() {
        while !afterApply.isEmpty {
            let fs = afterApply
            afterApply = []
            for f in fs { f() }
        }
        topScreen?.remeasureKeyboard()
    }

    /// Where the keyboard last said it would end, in screen coordinates
    /// (keyboardWillChangeFrame): the screen on top after a push or pop
    /// measures it again (TernScreen.remeasureKeyboard).
    var keyboardEnd: CGRect = .null

    /// keyboardChanged tells Go how much of the top screen's page the
    /// keyboard covers: Go lays the page out above it and scrolls the
    /// focused field into view. While patches are applied (a focused field
    /// that goes away closes the keyboard right then) or the bundle loads,
    /// it waits: the screen on top measures the keyboard again after
    /// (afterApplying, load). Telling Go in the middle of a list of
    /// patches had the rest of the list, laid out for the old keyboard,
    /// overwrite the new layout, which Go then took as shown: the page
    /// kept the keyboard's height after it closed.
    func keyboardChanged(_ s: TernScreen, _ overlap: CGFloat) {
        guard started, s === topScreen, abs(overlap - keyboardShown) > 0.5 else { return }
        if loading || applyDepth > 0 { return }
        keyboardShown = overlap
        let t0 = CACurrentMediaTime()
        let n = apply(TernnativeKeyboard(Double(overlap)))
        if verbose { log(String(format: "keyboard %.0f: %.2f ms, %d patches", overlap, (CACurrentMediaTime() - t0) * 1000, n)) }
    }

    // MARK: Navigation

    public func navigationController(_ nc: UINavigationController, didShow vc: UIViewController, animated: Bool) {
        // The user went back (the back button or swipe): tell the app,
        // which closes the screens above. Only a pop from a screen above
        // is the user's: UIKit reports a screen shown late too, such as a
        // tab's first one after Go has already pushed the next (a quick
        // tap), and its stack is shorter than Go's until the push runs.
        let key = ObjectIdentifier(nc)
        let before = shownScreen[key]
        let shown = (vc as? TernScreen)?.id ?? 0
        shownScreen[key] = shown
        let tab = modals.first(where: { $0.nav === nc })?.index ?? navs.firstIndex(of: nc) ?? 0
        let stack = order.filter { screens[$0]?.tabIndex == tab }
        let ids = nc.viewControllers.compactMap { ($0 as? TernScreen)?.id }.filter { $0 != 0 }
        guard !ids.isEmpty, ids.count < stack.count, Array(stack.prefix(ids.count)) == ids else { return }
        guard let before, let from = stack.firstIndex(of: before), let to = stack.firstIndex(of: shown), from > to else { return }
        var err: NSError?
        let out = TernnativeBack(ids.last!, &err)
        if let err {
            report("back", err)
            return
        }
        apply(out)
    }

    /// ⌘[ goes back a screen, as Back does in a Mac app (and on an iPad
    /// with a keyboard): what the back button does.
    open override var keyCommands: [UIKeyCommand]? {
        let all = (super.keyCommands ?? []) + fieldCommands
        guard currentNav.viewControllers.count > 1 else { return all }
        let back = UIKeyCommand(title: "Back", action: #selector(goBack), input: "[", modifierFlags: .command)
        return all + [back]
    }

    @objc private func goBack() {
        guard currentNav.viewControllers.count > 1 else { return }
        currentNav.popViewController(animated: true)
    }

    /// barHidden reports whether a stack of depth screens with top on top
    /// shows no navigation bar: top says so (data-native-navbar="hidden"),
    /// or it is a stack's only screen and has nothing to show in one.
    private func barHidden(_ top: TernScreen, in depth: Int) -> Bool {
        top.navbar == "hidden" || (depth == 1 && top.navbar == "" && (top.navigationItem.title ?? "").isEmpty)
    }

    public func navigationController(_ nc: UINavigationController, willShow vc: UIViewController, animated: Bool) {
        // A pop by the back button or the swipe: the bar of the screen
        // that comes back comes (or goes) with it, following the finger.
        // The back swipe's recognizers exist once the stack's view does.
        watchBackSwipe(nc)
        guard let s = vc as? TernScreen, s.id != 0 else { return }
        let hide = modals.contains(where: { $0.nav === nc }) ? s.navbar == "hidden" : barHidden(s, in: nc.viewControllers.count)
        if nc.isNavigationBarHidden != hide { nc.setNavigationBarHidden(hide, animated: animated) }
    }

    /// The back swipe works on a screen without a bar too, which UIKit
    /// turns off when the bar is hidden unless the gesture asks here.
    public func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        guard let nc = ([nav] + navs + modals.map { $0.nav }).first(where: { Self.backSwipes($0).contains { $0 === g } }) else { return true }
        return nc.viewControllers.count > 1 && nc.transitionCoordinator == nil
    }

    /// watchBackSwipe makes the host the back swipe's delegate.
    private static func backSwipes(_ nc: UINavigationController) -> [UIGestureRecognizer] {
        var out = [nc.interactivePopGestureRecognizer].compactMap { $0 }
        if #available(iOS 26.0, *), let g = nc.interactiveContentPopGestureRecognizer { out.append(g) }
        return out
    }

    private func watchBackSwipe(_ nc: UINavigationController) {
        for g in Self.backSwipes(nc) where g.delegate !== self { g.delegate = self }
        nc.navigationBar.tintColor = tint
    }

    /// The height a screen without a bar, or with a transparent one,
    /// gains for its page (the large title's bar, and the status bar),
    /// the room applied to the viewport, and env(safe-area-inset-top) as
    /// Go was told.
    private var largeBarTop: CGFloat = 0
    private var safeTopSent: CGFloat = -1

    /// navRoom gives the page of the screen on top the room its bar
    /// leaves: the status bar's and the bar's under a transparent bar
    /// and without one (data-native-navbar="hidden"), where the page runs
    /// from the top of the display. vh is then the page's own visible
    /// height, from the display's top to the tab bar or the home
    /// indicator.
    private func navRoom(_ navbar: String) {
        topNavbar = navbar
        fitViewport()
    }

    /// The screen on top's navigation bar, as navRoom was last told.
    private var topNavbar = ""

    /// The height of the status bar and a navigation bar with a small
    /// title (a pushed screen's, or data-native-navbar="inline"), as a
    /// screen with one was last laid out; until then, UIKit's usual 44
    /// points under the status bar.
    private var smallBarTop: CGFloat = 0

    /// barTop is how far down the page of a screen with a bar starts: under
    /// the large title on a stack's first screen (and in a presented stack,
    /// whose sheet starts lower), under the small bar elsewhere. Subtracting
    /// the large title's height everywhere made pushed screens' viewport a
    /// large title's height (52 points) too short: a strip under elements
    /// fixed at the bottom, and as much between a composer and the keyboard.
    private func barTop(_ s: TernScreen?) -> CGFloat {
        // A stack's only screen with nothing to show in a bar has none
        // (barHidden): its page starts under the status bar.
        if let s, let nc = s.navigationController, nc.isNavigationBarHidden, nc.topViewController === s {
            return view.safeAreaInsets.top
        }
        guard let s, !modals.contains(where: { $0.index == s.tabIndex }),
              s.navigationItem.largeTitleDisplayMode != .always
        else { return largeBarTop }
        let small = smallBarTop > 0 ? smallBarTop : view.safeAreaInsets.top + 44
        // A search field under the bar: what UIKit laid this screen out
        // with, which is the search field's height lower.
        if s.navigationItem.searchController != nil, s.view.window != nil, s.view.safeAreaInsets.top > small {
            return s.view.safeAreaInsets.top
        }
        return small
    }

    /// fitViewport sets the viewport's height to the page's visible height
    /// on the screen on top: from below the large title's bar (or from the
    /// display's top under a transparent bar or none) to the tab bar, or
    /// the home indicator without one. It is worked out from the window's
    /// insets rather than added up, so the viewport is right however the
    /// bars came and went.
    func fitViewport() {
        guard started, largeBarTop > 0 else { return }
        let ins = view.safeAreaInsets
        var h = view.bounds.height - ins.bottom
        if topNavbar != "hidden" && topNavbar != "transparent" { h -= barTop(topScreen) }
        if tabBar != nil && !tabsHidden { h -= tabRoom }
        guard h > 0, abs(h - viewport.height) > 0.5 else { return }
        viewport.height = h
        apply(TernnativeResize(Double(viewport.width), Double(viewport.height)))
    }

    private var statusSent: CGFloat = -1

    /// statusBarChanged tells Go the status bar's height (with the Dynamic
    /// Island's area): env(safe-area-inset-top) on a screen without a bar.
    func statusBarChanged() {
        let top = view.safeAreaInsets.top
        guard started, abs(top - statusSent) > 0.5 else { return }
        statusSent = top
        apply(TernnativeSetStatusBar(Double(top)))
    }

    /// safeAreaChanged tells Go how much of a page under a transparent bar
    /// the status bar and the bar cover: env(safe-area-inset-top).
    func safeAreaChanged(_ top: CGFloat) {
        guard started, abs(top - safeTopSent) > 0.5 else { return }
        safeTopSent = top
        let n = apply(TernnativeSetSafeArea(Double(top), 0, 0, 0))
        if verbose { log(String(format: "safe area top %.0f: %d patches", top, n)) }
    }

    /// expandBar shows the large title of a stack's first screen whose
    /// bar came later: one that replaced the first screen (a goto with
    /// replaceState, as from a sign-in page without a bar), whose bar was
    /// hidden, or that got a search field. UIKit keeps the bar as it was,
    /// a small title or none, until the page scrolls, and a page too
    /// short to scroll never does. The search field then sits under the
    /// large title, as in Messages.
    func expandBar(_ nc: UINavigationController) {
        let fix = { [weak self, weak nc] in
            guard let self, let nc, let top = nc.topViewController as? TernScreen,
                  nc.viewControllers.count == 1, top.navigationItem.largeTitleDisplayMode == .always,
                  !nc.isNavigationBarHidden
            else { return }
            nc.navigationBar.prefersLargeTitles = false
            nc.navigationBar.prefersLargeTitles = true
            nc.navigationBar.sizeToFit()
            nc.view.setNeedsLayout()
            nc.view.layoutIfNeeded()
            if top.isViewLoaded {
                // The bar grows to its large title when the page is
                // pulled past its top, as UIKit sees it; a page that
                // doesn't bounce can't be: the page goes there, the bar
                // grows, and the page settles at its new top.
                let sv = top.scroll
                sv.setContentOffset(CGPoint(x: 0, y: -sv.adjustedContentInset.top - 80), animated: false)
                nc.view.setNeedsLayout()
                nc.view.layoutIfNeeded()
                sv.setContentOffset(CGPoint(x: 0, y: -sv.adjustedContentInset.top), animated: false)
            }
            if self.verbose { self.log(String(format: "bar expanded to %.0f", nc.navigationBar.frame.height)) }
            self.screenResized(top)
        }
        if let tc = nc.transitionCoordinator {
            tc.animate(alongsideTransition: nil) { _ in fix() }
        } else {
            fix()
            DispatchQueue.main.async(execute: fix)
        }
    }

    /// collapseBar gives nc's bar its small height when the screen on top
    /// has a small title (inline, or below the first) but the bar kept a
    /// large title's height: a screen that switched from a large title
    /// to a small one, or replaced one with a large title, as after a
    /// goto from a sign-in page. UIKit only shrinks the bar when the page
    /// scrolls, so the page sat about 90 points too low. Once now, and
    /// once a push or pop in progress has finished.
    private func collapseBar(_ nc: UINavigationController) {
        let fix = { [weak self, weak nc] in
            guard let self, let nc, let top = nc.topViewController as? TernScreen,
                  top.navigationItem.largeTitleDisplayMode == .never, !nc.isNavigationBarHidden,
                  // A search field under the bar makes it taller too.
                  top.navigationItem.searchController == nil,
                  nc.navigationBar.frame.height > 60
            else { return }
            nc.navigationBar.prefersLargeTitles = false
            nc.navigationBar.prefersLargeTitles = true
            nc.navigationBar.sizeToFit()
            nc.view.setNeedsLayout()
            nc.view.layoutIfNeeded()
            if top.isViewLoaded {
                top.scroll.setContentOffset(CGPoint(x: 0, y: -top.scroll.adjustedContentInset.top), animated: false)
            }
            if self.verbose { self.log(String(format: "bar collapsed to %.0f", nc.navigationBar.frame.height)) }
            self.screenResized(top)
        }
        if let tc = nc.transitionCoordinator {
            tc.animate(alongsideTransition: nil) { _ in fix() }
        } else {
            fix()
            DispatchQueue.main.async(execute: fix)
        }
    }

    /// syncStack shows each tab's screens in order, pushing or popping.
    private func syncStack(animated: Bool) {
        for (tab, nc) in navs.enumerated() {
            let vcs: [UIViewController] = order.compactMap { screens[$0] }.filter { $0.tabIndex == tab }
            guard !vcs.isEmpty else { continue }
            for (i, vc) in vcs.enumerated() {
                vc.navigationItem.largeTitleDisplayMode = i == 0 && (vc as? TernScreen)?.navbar == "" ? .always : .never
            }
            let move = animated && tab == activeTab && modals.isEmpty
            let newRoot = nc.viewControllers.first !== vcs.first && !nc.viewControllers.isEmpty
            if differs(nc, vcs) { nc.setViewControllers(vcs, animated: move) }
            let top = vcs.last as! TernScreen
            let hide = barHidden(top, in: vcs.count)
            // Together with the push or pop, as UIKit animates a bar
            // that comes or goes between two screens.
            let shows = nc.isNavigationBarHidden && !hide
            if nc.isNavigationBarHidden != hide { nc.setNavigationBarHidden(hide, animated: move) }
            collapseBar(nc)
            if newRoot || shows { expandBar(nc) }
            // The bar's height can only be read once a push or pop has
            // finished: then the screen on top fits its viewport to it.
            nc.transitionCoordinator?.animate(alongsideTransition: nil) { [weak self] _ in
                guard let self, let t = self.topScreen else { return }
                self.screenResized(t)
                // The keyboard of a field on the screen before (the search
                // field's) closed during the push, while this screen
                // wasn't on top to say so: it must not keep its height.
                t.remeasureKeyboard()
            }
        }
        // Presented stacks: each is presented from the one under it once
        // it has a screen. A full-screen one's first screen has a close
        // button; a sheet closes with a swipe down.
        var from: UIViewController = self
        for (i, m) in modals.enumerated() {
            let vcs: [TernScreen] = order.compactMap { screens[$0] }.filter { $0.tabIndex == m.index }
            guard !vcs.isEmpty else { continue }
            for (k, vc) in vcs.enumerated() {
                vc.navigationItem.largeTitleDisplayMode = .never
                vc.closes = k == 0 && m.style == "fullscreen"
            }
            let shown = m.nav.presentingViewController != nil
            if differs(m.nav, vcs) { m.nav.setViewControllers(vcs, animated: animated && shown && i == modals.count - 1) }
            let hide = vcs.last?.navbar == "hidden"
            if m.nav.isNavigationBarHidden != hide { m.nav.setNavigationBarHidden(hide, animated: animated && shown) }
            if !shown && m.nav.presentingViewController == nil {
                if from.presentedViewController == nil {
                    from.present(m.nav, animated: animated)
                } else if let p = from.presentedViewController, p.isBeingDismissed, let tc = p.transitionCoordinator {
                    // An alert closing (its button opened the page):
                    // UIKit presents nothing until it has gone.
                    tc.animate(alongsideTransition: nil) { [weak self] _ in self?.syncStack(animated: animated) }
                }
            }
            from = m.nav
        }
    }

    /// present makes the navigation controller of a presented stack.
    private func present(_ index: Int, _ style: String) {
        let nc = UINavigationController()
        nc.delegate = self
        watchBackSwipe(nc)
        nc.modalPresentationStyle = style == "fullscreen" ? .fullScreen : .pageSheet
        nc.presentationController?.delegate = self
        if rtl {
            nc.view.semanticContentAttribute = .forceRightToLeft
            nc.navigationBar.semanticContentAttribute = .forceRightToLeft
        }
        modals.append((index, nc, style))
    }

    /// dismiss closes a presented stack, unless the user already did.
    private func dismiss(_ index: Int, animated: Bool) {
        guard let i = modals.firstIndex(where: { $0.index == index }) else { return }
        let nc = modals[i].nav
        modals.remove(at: i)
        shownScreen[ObjectIdentifier(nc)] = nil
        if nc.presentingViewController != nil, !nc.isBeingDismissed { nc.dismiss(animated: animated) }
    }

    /// A presented stack's first screen asks to close (its close button).
    func closeShown() {
        guard let m = modals.last, let s = topScreen, s.tabIndex == m.index else { return }
        backFrom(m.index)
    }

    /// The user closed presented stack index (a sheet swiped down, the
    /// close button): back to the top screen of the stack under it.
    private func backFrom(_ index: Int) {
        guard let i = modals.firstIndex(where: { $0.index == index }) else { return }
        let below = i > 0 ? modals[i - 1].index : activeTab
        guard let to = order.reversed().first(where: { screens[$0]?.tabIndex == below }) else { return }
        var err: NSError?
        let out = TernnativeBack(to, &err)
        if let err {
            report("back", err)
            return
        }
        apply(out)
    }

    public func presentationControllerDidDismiss(_ pc: UIPresentationController) {
        guard let m = modals.first(where: { $0.nav === pc.presentedViewController }) else { return }
        backFrom(m.index)
    }

    private func differs(_ nc: UINavigationController, _ vcs: [UIViewController]) -> Bool {
        nc.viewControllers.count != vcs.count || zip(nc.viewControllers, vcs).contains { $0 !== $1 }
    }

    // MARK: Tabs

    /// showTabs puts the navigation stacks in a tab bar, one for each tab.
    private func showTabs(_ tabs: [TabSpec]) {
        if tabs == tabSpecs { return }
        tabSpecs = tabs
        guard !tabs.isEmpty else { return }
        let tb = tabBar ?? UITabBarController()
        while navs.count < tabs.count {
            let nc = UINavigationController()
            nc.delegate = self
            watchBackSwipe(nc)
            nc.navigationBar.prefersLargeTitles = true
            let ph = TernScreen(id: 0)
            ph.host = self
            ph.navigationItem.largeTitleDisplayMode = .always
            nc.setViewControllers([ph], animated: false)
            navs.append(nc)
            placeholders.append(ph)
        }
        for (i, t) in tabs.enumerated() {
            navs[i].tabBarItem = UITabBarItem(title: t.title, image: t.icon.flatMap { UIKit.UIImage(systemName: $0) }, tag: i)
            placeholders[i].navigationItem.title = i == 0 ? placeholders[i].navigationItem.title : t.title
        }
        if tabBar == nil {
            nav.willMove(toParent: nil)
            nav.view.removeFromSuperview()
            nav.removeFromParent()
            tb.delegate = self
            tabBar = tb
            addChild(tb)
            tb.view.frame = view.bounds
            tb.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
            view.insertSubview(tb.view, at: 0)
            tb.didMove(toParent: self)
        }
        tb.setViewControllers(Array(navs.prefix(tabs.count)), animated: false)
        if rtl { mirror() }
        // The tab bar takes room: lay the app out for what is left (the
        // bar is taller than the home indicator's inset by its own height).
        tb.view.layoutIfNeeded()
        tabRoom = max(0, tb.tabBar.frame.height - view.safeAreaInsets.bottom)
        fitViewport()
    }

    /// hideTabs hides the tab bar while the screen on top says so
    /// (data-native-tabs="hidden"), sliding it out with the push, and
    /// gives its room to the page. It comes back once a pop has finished:
    /// UIKit doesn't show it in the middle of one.
    private func hideTabs(_ hide: Bool, animated: Bool) {
        guard let tb = tabBar, hide != tabsHidden else { return }
        tabsHidden = hide
        defer { fitViewport() }
        // A pushed screen with hidesBottomBarWhenPushed: UIKit moves the
        // bar with the push, the pop and the back swipe. The host moves it
        // only for a stack's first screen, and when the screen was pushed
        // before it said so.
        let nc = currentNav
        let byUIKit = nc.viewControllers.count > 1 && nc.viewControllers.dropFirst().contains { $0.hidesBottomBarWhenPushed }
        if hide && byUIKit && !tabsHiddenByHost && (nc.transitionCoordinator != nil || tb.tabBar.isHidden || tb.tabBar.frame.minY >= tb.view.bounds.maxY - 0.5) {
            return
        }
        if !hide && !tabsHiddenByHost {
            // UIKit brings it back with the pop.
            return
        }
        tabsHiddenByHost = hide
        let set = { [weak self] in
            guard let self, self.tabsHidden == hide else { return }
            if #available(iOS 18.0, *) {
                tb.setTabBarHidden(hide, animated: animated)
            } else {
                let bar = tb.tabBar
                if !hide { bar.isHidden = false }
                UIView.animate(withDuration: animated ? 0.3 : 0, animations: {
                    bar.transform = hide ? CGAffineTransform(translationX: 0, y: bar.frame.height + 34) : .identity
                }, completion: { _ in if self.tabsHidden == hide { bar.isHidden = hide } })
            }
        }
        if !hide, let tc = currentNav.transitionCoordinator {
            tc.animate(alongsideTransition: nil) { _ in set() }
        } else {
            set()
        }
    }

    public func tabBarController(_ tb: UITabBarController, didSelect vc: UIViewController) {
        guard let i = navs.firstIndex(where: { $0 === vc }) else { return }
        if loading { return }
        var err: NSError?
        let out = TernnativeSelectTab(i, &err)
        if let err {
            report("tab", err)
            return
        }
        apply(out)
    }

    // MARK: Patches

    /// apply applies a JSON list of patches and returns how many there were.
    @discardableResult
    public func apply(_ json: String) -> Int {
        guard json != "[]", !json.isEmpty else { return 0 }
        let td = CACurrentMediaTime()
        guard let patches = try? decoder.decode([Patch].self, from: Foundation.Data(json.utf8)) else {
            log("bad patches: \(json.prefix(200))")
            return 0
        }
        decodeMs = (CACurrentMediaTime() - td) * 1000
        applyDepth += 1
        defer {
            applyDepth -= 1
            if applyDepth == 0 { afterApplying() }
        }
        var stack = false
        var reset = false
        // An error the app reported and went on after: Go has logged it;
        // the dev host shows it once the patches are in.
        var failure: (String, String)?
        for p in patches {
            switch p.op {
            case "error":
                if failure == nil { failure = (p.title ?? "Error", p.p ?? "") }
            case "reset":
                // A reload: the new app opens its screens again, and
                // the old one's device requests are over.
                device.reset()
                modules.reset()
                TernMac.setMenus("[]")
                screens.removeAll()
                order.removeAll()
                noTabs.removeAll()
                for m in modals.reversed() { dismiss(m.index, animated: false) }
                reset = true
            case "screen":
                guard let id = p.s, screens[id] == nil else { continue }
                let s = TernScreen(id: id)
                s.host = self
                s.url = p.url ?? ""
                s.tabIndex = p.tab ?? 0
                s.loadViewIfNeeded()
                s.view.frame = currentNav.view.bounds
                screens[id] = s
                order.append(id)
                stack = true
            case "close":
                guard let id = p.s else { continue }
                noTabs.remove(id)
                screens.removeValue(forKey: id)?.closeLayers()
                order.removeAll { $0 == id }
                stack = true
            case "title":
                guard let id = p.s, let s = screens[id] else { continue }
                s.navigationItem.title = p.title
                stack = true
            case "url":
                if let id = p.s { screens[id]?.url = p.url ?? "" }
            case "look":
                useLook(p.type ?? "system", p.title ?? "")
            case "scheme":
                useScheme(p.title ?? "light")
            case "dir":
                useDir(p.title ?? "ltr")
            case "tabs":
                showTabs(p.tabs ?? [])
            case "tab":
                // The first tab's patch has no "tab" (omitempty): 0.
                if let tb = tabBar, case let i = p.tab ?? 0, i < (tb.viewControllers?.count ?? 0), tb.selectedIndex != i {
                    tb.selectedIndex = i
                    // The app switched tabs: VoiceOver reads the new screen.
                    DispatchQueue.main.async { UIAccessibility.post(notification: .screenChanged, argument: nil) }
                }
            case "bar":
                if let id = p.s, let s = screens[id] { s.showBar(p.bar ?? []) }
            case "search":
                // The screen's search field (data-native-search): the
                // input's node, its placeholder, name and value.
                if let id = p.s, let s = screens[id] { s.showSearch(p.n ?? 0, placeholder: p.title ?? "", label: p.type ?? "", value: p.arg ?? "", keepBar: p.k == "bar") }
            case "present":
                present(p.tab ?? 0, p.type ?? "sheet")
                stack = true
            case "dismiss":
                dismiss(p.tab ?? 0, animated: shown)
            case "navbar":
                guard let id = p.s, let sc = screens[id] else { continue }
                sc.navbar = p.type ?? ""
                stack = true
            case "tabbar":
                guard let id = p.s else { continue }
                if p.type == "hidden" { noTabs.insert(id) } else { noTabs.remove(id) }
                // A pushed screen without the tab bar: UIKit slides the
                // bar away with the push and back with the pop, following
                // the back swipe. The patch comes with the screen's, so
                // this is set before syncStack pushes it.
                screens[id]?.hidesBottomBarWhenPushed = p.type == "hidden"
            case "focus":
                // A text field gets the keyboard (and VoiceOver's focus);
                // anything else, and type a11y, VoiceOver's focus only.
                guard let id = p.s, let s = screens[id], let k = p.k, let v = s.views[k] else { continue }
                if p.type != "a11y", v is UITextField || v is UITextView {
                    tapAway.focused = CACurrentMediaTime()
                    _ = v.becomeFirstResponder()
                } else {
                    s.accessibilityFocus(v)
                }
            case "blur":
                // element.blur(): the field gives up the keyboard.
                guard let id = p.s, let s = screens[id], let k = p.k, let v = s.views[k] else { continue }
                if v.isFirstResponder { _ = v.resignFirstResponder() }
            case "select":
                // setSelectionRange or select() on a text field.
                guard let id = p.s, let s = screens[id], let k = p.k, let v = s.views[k], let arg = p.arg else { continue }
                if let f = v as? UITextField {
                    TernKeys.select(f, arg, length: (f.text ?? "").utf16.count)
                } else if let t = v as? UITextView {
                    TernKeys.select(t, arg, length: t.text.utf16.count)
                }
            case "announce":
                announce(p.title ?? "", assertive: p.type == "assertive")
            case "open":
                if let u = p.url.flatMap(Foundation.URL.init(string:)) { UIApplication.shared.open(u) }
            case "haptic":
                feedback.play(p.title ?? "")
                if verbose { log("haptic \(p.title ?? "")") }
            case "vibrate":
                feedback.vibrate(p.title ?? "")
                if verbose { log("vibrate \(p.title ?? "")") }
            case "device":
                if let t = p.title, t.hasPrefix("module") {
                    modules.handle(p.n ?? 0, t, p.arg ?? "")
                } else {
                    device.handle(p.n ?? 0, p.title ?? "", p.arg ?? "")
                }
            case "post":
                // iframe.contentWindow.postMessage (mobile/frames.go).
                guard let id = p.s, let s = screens[id], let k = p.k, let w = s.views[k] as? TernWebView else { continue }
                w.post(p.arg ?? "null", target: p.title ?? "*")
            case "menu":
                // The menu bar's commands (mobile/menus.go), on a Mac.
                TernMac.setMenus(p.arg ?? "[]")
            case "refreshed":
                let all = p.s.flatMap { screens[$0] }.map { [$0] } ?? Array(screens.values)
                for s in all { s.endRefresh(p.n ?? 0) }
            default:
                guard let s = p.s.flatMap({ screens[$0] }) ?? topScreen else { continue }
                s.apply(p)
            }
        }
        if stack || reset {
            syncStack(animated: shown && !reset)
        }
        // As UIKit does with hidesBottomBarWhenPushed, a screen pushed
        // over one without the tab bar doesn't show it either.
        let tabStack = order.filter { screens[$0]?.tabIndex == activeTab }
        hideTabs(tabStack.last.map { noTabs.contains($0) } == true || tabStack.dropFirst().contains { noTabs.contains($0) }, animated: shown && !reset)
        navRoom(topScreen?.navbar ?? "")
        for s in screens.values { s.trapModal() }
        if !shown, !order.isEmpty {
            shown = true
            if verbose || UserDefaults.standard.bool(forKey: "TernVerbose") {
                // The first frame with the first screen's views: the next
                // display refresh.
                DispatchQueue.main.async { [weak self] in
                    self?.log(String(format: "first screen on screen %.0f ms after process start", TernHostController.sinceProcessStart() * 1000))
                }
            }
            onStart?()
            if let script = UserDefaults.standard.string(forKey: "TernScript") {
                run(script.split(separator: ";").map(String.init))
            }
        }
        if let failure, devServer != nil {
            fail(failure.0, failure.1)
        }
        return patches.count
    }

    /// sinceProcessStart is the time since the kernel started the process,
    /// in seconds.
    public static func sinceProcessStart() -> Double {
        var info = kinfo_proc()
        var size = MemoryLayout<kinfo_proc>.stride
        var mib: [Int32] = [CTL_KERN, KERN_PROC, KERN_PROC_PID, getpid()]
        sysctl(&mib, 4, &info, &size, nil, 0)
        let t = info.kp_proc.p_un.__p_starttime
        var now = timeval()
        gettimeofday(&now, nil)
        return Double(now.tv_sec - t.tv_sec) + Double(now.tv_usec - t.tv_usec) / 1e6
    }

    // MARK: Scripts

    /// The steps of a script that failed so far (scripts run one at a time).
    private var scriptFailures = 0

    /// run runs steps, one a second, as a user would: for screenshots,
    /// smoke tests and tern native test (launch argument -TernScript
    /// "step;step"). Steps:
    /// fill:N=text puts text into the Nth text field of the top screen,
    /// type:Text types it into the focused one, a letter at a time, as the
    /// keyboard does, and fails if the field loses the keyboard,
    /// touch:Text taps the text Text wherever it is, keyboard:open and
    /// keyboard:closed check whether a field has the keyboard,
    /// tap:Text taps the button or link that shows Text (tap:Text@1 the
    /// second one), back goes back, tab:N shows tab N, bar:Text taps a
    /// bar item or menu item, swipe:Text and lead:Text open the trailing
    /// or leading swipe actions of the row that shows Text, drag:Text=N
    /// drags the row in reorder mode that shows Text by N rows (lift:Text=N
    /// holds it there, drop drops it), action:Label=Name does the VoiceOver
    /// action Name of the element read as Label, refresh pulls
    /// to refresh, scroll:Y scrolls the page to Y (scroll:end to its end),
    /// wait:S waits S seconds more, log:what logs what, ax logs what
    /// VoiceOver reads on screen, activate:Label, increment:Label and
    /// decrement:Label do what VoiceOver's actions do to the element read
    /// as Label, expect:Text waits until something on screen reads Text,
    /// absent:Text until nothing does, and crash:go and crash:host crash
    /// the app (in Go, in Swift), for crash reports.
    ///
    /// A step that finds nothing to act on tries again for up to 10
    /// seconds, then fails: it logs "script: FAIL …" and the script goes
    /// on. The last line is "script: done, N failed". Store builds
    /// (tern native build -release) run no scripts.
    /// The items of the context menu the last press step found, for the
    /// item step.
    private var lastMenu: [String] = []

    public func run(_ steps: [String]) {
        guard TernnativeScripts() else {
            log("script: ignored in a store build")
            return
        }
        scriptFailures = 0
        scriptAtEnd = false
        step(steps, since: Foundation.Date())
    }

    /// Whether the script's last step was scroll:end.
    private var scriptAtEnd = false

    /// scriptScrollEnd scrolls the top screen's page to its end.
    private func scriptScrollEnd() {
        guard let sv = topScreen?.scroll, abs(sv.contentOffset.y - sv.endOffset) > 0.5 else { return }
        sv.setContentOffset(CGPoint(x: sv.contentOffset.x, y: sv.endOffset), animated: false)
    }

    private func step(_ steps: [String], since: Foundation.Date) {
        guard let step = steps.first else {
            // tern native test on a Mac: the window as the script left it.
            if let path = UserDefaults.standard.string(forKey: "TernScreenshot"), !path.isEmpty {
                if let err = screenshot(path) { log("script: screenshot: \(err)") }
            }
            log("script: done, \(scriptFailures) failed")
            return
        }
        var delay = 1.0
        let (verb, arg) = step.firstIndex(of: ":").map { (String(step[..<$0]), String(step[step.index(after: $0)...])) } ?? (step, "")
        // missing is what the step didn't find; it tries again.
        var missing: String?
        switch verb {
        case "fill":
            let parts = arg.split(separator: "=", maxSplits: 1).map(String.init)
            let fields = topScreen?.textFields() ?? []
            if parts.count == 2, let i = Int(parts[0]), i < fields.count {
                if let f = fields[i] as? TernField { f.text = parts[1] }
                if let a = fields[i] as? TernTextArea { a.text = parts[1]; a.updateHint() }
                send((fields[i] as? TernView)?.node ?? 0, "input", ["value": parts[1]])
            } else {
                missing = "no field for \(step)"
            }
        case "type":
            // type:Text types into the focused field as the keyboard does.
            if let f = topScreen?.textFields().first(where: { $0.isFirstResponder }) {
                type(Array(arg), into: f) { [weak self] lost in
                    if let lost {
                        self?.scriptFailures += 1
                        self?.log("script: FAIL \(step): \(lost)")
                    }
                    DispatchQueue.main.asyncAfter(deadline: .now() + delay) {
                        self?.step(Array(steps.dropFirst()), since: Foundation.Date())
                    }
                }
                return
            }
            missing = "no field has the keyboard"
        case "focus":
            // focus:N: the Nth field (or text area) takes focus and the keyboard.
            let fields = topScreen?.textFields() ?? []
            if let i = Int(arg), i < fields.count {
                fields[i].becomeFirstResponder()
            } else {
                missing = "no field for \(step)"
            }
        case "touch":
            // touch:Text: a finger taps the text Text, on a control or not.
            if let l = topScreen?.ordered(TernLabel.self).first(where: { $0.text?.trimmingCharacters(in: .whitespaces) == arg }),
               let hit = l.window?.hitTest(l.convert(CGPoint(x: l.bounds.midX, y: l.bounds.midY), to: nil), with: nil) {
                (hit as? TernButton)?.sendActions(for: .touchUpInside)
                if typing, let node = owner(hit) { tapAway.tapped(node, at: CACurrentMediaTime()) }
            } else {
                missing = "nothing on screen shows \(arg)"
            }
        case "keyboard":
            // keyboard:open and keyboard:closed: whether a field has it.
            if typing != (arg == "open") { missing = typing ? "a field has the keyboard" : "no field has the keyboard" }
        case "tap":
            // tap:Text@N: the Nth (from 0) of several.
            var text = arg, nth = 0
            if let at = arg.lastIndex(of: "@"), let n = Int(arg[arg.index(after: at)...]) {
                text = String(arg[..<at])
                nth = n
            }
            if let v = topScreen?.tappable(showing: text, nth) {
                // Where a finger lands: the text's middle, hit-tested as
                // UIKit does, so that a view that would take the touch
                // from the button (a box inside a flex button) fails.
                if let miss = topScreen?.reaches(text, nth, v) {
                    missing = miss
                } else if let b = v as? TernButton {
                    b.sendActions(for: .touchUpInside)
                } else if let t = v as? TernView {
                    send(t.node, "click")
                }
            } else {
                missing = "nothing shows \(arg)"
            }
        case "alert":
            // alert:Text taps the button Text of the alert shown, which
            // closes it, as a finger does.
            if let s = topScreen {
                if let miss = s.tapAlert(arg) { missing = miss }
            } else {
                missing = "no screen"
            }
        case "back":
            currentNav.popViewController(animated: true)
        case "tab":
            // tab:N shows tab N, as a tap on the tab bar does.
            if let tb = tabBar, let i = Int(arg), i < (tb.viewControllers?.count ?? 0) {
                tb.selectedIndex = i
                tabBarController(tb, didSelect: tb.viewControllers![i])
            } else {
                missing = "no tab \(arg)"
            }
        case "bar":
            // bar:Text taps the bar item, or menu item, that shows Text.
            if let node = topScreen?.barNodes[arg] {
                send(node, "click")
            } else {
                missing = "no bar item \(arg)"
            }
        case "search":
            // search:Text types Text into the screen's search field, as
            // the keyboard would; search:Text\n (a backslash and n at the end) also
            // presses Search.
            if let s = topScreen, s.searchNode != 0 {
                s.typeSearch(arg)
            } else {
                missing = "no search field"
            }
        case "swipe", "lead":
            // swipe:Text opens the trailing swipe actions of the row that
            // shows Text, lead:Text the leading ones, as a drag would.
            if let sw = topScreen?.swipeRow(showing: arg) {
                sw.open(verb == "swipe" ? -1 : 1)
            } else {
                missing = "no swipe actions for \(arg)"
            }
        case "drag", "lift":
            // drag:Text=N drags the row in reorder mode that shows Text by
            // N rows (down; -N up) from its grip, as a finger would, and
            // drops it; lift:Text=N holds it there until drop.
            let parts = arg.split(separator: "=", maxSplits: 1).map(String.init)
            if parts.count == 2, let n = Int(parts[1]), let s = topScreen {
                if let miss = s.scriptDrag(parts[0], by: n, hold: verb == "lift") { missing = miss }
            } else {
                missing = "no row for \(step)"
            }
        case "drop":
            // drop drops the row lift holds.
            if topScreen?.scriptDrop() != true { missing = "no row lifted" }
        case "action":
            // action:Label=Name does the VoiceOver action Name (a custom
            // action, such as a row's Move up) of the element read as Label.
            let parts = arg.split(separator: "=", maxSplits: 1).map(String.init)
            if parts.count == 2, let w = axRoot, let e = TernHostController.axElement(w, parts[0]) {
                if let a = e.accessibilityCustomActions?.first(where: { $0.name == parts[1] }) {
                    if let h = a.actionHandler { _ = h(a) } else if let t = a.target as? NSObject { t.perform(a.selector, with: a) }
                } else {
                    missing = "\(parts[0]) has no action \(parts[1]): \((e.accessibilityCustomActions ?? []).map(\.name).joined(separator: ", "))"
                }
            } else {
                missing = "nothing reads \(parts.first ?? arg)"
            }
        case "press":
            // press:Text long-presses the text Text, as a finger would: the
            // context menu of the box around it (its items are logged), or
            // contextmenu on the text's element.
            if let items = topScreen?.pressRow(showing: arg) {
                lastMenu = items
                if !items.isEmpty { log("script: menu: \(items.joined(separator: ", "))") }
            } else {
                missing = "nothing to long-press shows \(arg)"
            }
        case "item":
            // item:Label: the context menu the last press opens has an item
            // Label (a script can't open a UIMenu; item:- is for Android,
            // where it closes the menu).
            if arg != "-", !lastMenu.contains(arg) {
                missing = "the menu has no \(arg): \(lastMenu.joined(separator: ", "))"
            }
        case "refresh":
            // refresh pulls the first scroll view (or page) that refreshes.
            if topScreen?.pullToRefresh() != true { missing = "nothing to refresh" }
        case "ax":
            // ax logs what VoiceOver reads on screen, in order (TernAccessibility.swift).
            if let w = axRoot { log("ax:\n" + TernHostController.axDump(w)) }
        case "activate", "increment", "decrement":
            // activate:Label (increment, decrement) does what VoiceOver's
            // double tap (swipe up, down) does to the element read as Label.
            if let w = axRoot, let e = TernHostController.axElement(w, arg) {
                switch verb {
                case "activate":
                    // false: VoiceOver taps the element's center itself.
                    if !e.accessibilityActivate() {
                        if let c = e as? UIControl { c.sendActions(for: .touchUpInside) } else if let t = e as? TernView { _ = send(t.node, "click") }
                    }
                case "increment": e.accessibilityIncrement()
                default: e.accessibilityDecrement()
                }
            } else {
                missing = "nothing reads \(arg)"
            }
        case "bottom":
            // bottom:Label: the element read as Label ends at most 32
            // points above the bottom of the page's visible area (the
            // home indicator's area, the tab bar or the keyboard), and at
            // most 8 below it, as a composer at the end of a full-height
            // column does. The fill, if there is one, starts there.
            if let w = axRoot, let e = TernHostController.axElement(w, arg) {
                let keyboard = topScreen?.keyboardOverlap ?? 0
                let end = view.bounds.height - view.safeAreaInsets.bottom - (tabBar != nil && !tabsHidden ? tabRoom : 0) - keyboard
                let gap = end - e.convert(e.bounds, to: view).maxY
                if gap < -8 || gap > 32 {
                    missing = String(format: "%@ ends %.0f points above the viewport's bottom", arg, gap)
                } else if let f = topScreen?.fill, !f.isHidden {
                    let off = end - f.convert(f.bounds, to: view).minY
                    if abs(off) > 1 { missing = String(format: "the page's fill starts %.0f points above the viewport's bottom", off) }
                }
            } else {
                missing = "nothing reads \(arg)"
            }
        case "edge":
            // edge:Label: the scroll container around the element read as
            // Label runs on to the screen's bottom edge (under the home
            // indicator, or the tab bar), and its end keeps clear of them.
            if let w = axRoot, let e = TernHostController.axElement(w, arg) {
                var v: UIView? = e
                while let c = v, !(c is TernScroll) { v = c.superview }
                if let sc = v as? TernScroll, sc !== topScreen?.scroll {
                    let end = sc.convert(sc.bounds, to: view).maxY
                    let want = view.bounds.height
                    if abs(end - want) > 1 || sc.contentInset.bottom < view.safeAreaInsets.bottom - 0.5 {
                        missing = String(format: "%@'s scroll view ends %.0f points above the screen's bottom (inset %.0f): %@", arg, want - end, sc.contentInset.bottom, topScreen?.edgeReason(sc) ?? "")
                    } else if let t = topScreen, !t.fill.isHidden, t.fill.superview === t.view {
                        // The fill below the viewport would cover its rows there.
                        missing = "\(arg)'s scroll view runs under the home indicator, and the page's fill covers it there"
                    }
                } else {
                    missing = "\(arg) is in no scroll container"
                }
            } else {
                missing = "nothing reads \(arg)"
            }
        case "expect", "absent":
            // expect:Text waits until an element VoiceOver reads (its
            // label or value) contains Text; absent:Text until none does.
            let found = axRoot.map { TernHostController.axReads($0, arg) } ?? false
            if found != (verb == "expect") {
                missing = verb == "expect" ? "nothing reads \(arg)" : "still reads \(arg)"
            }
        case "crash":
            // crash:go panics in Go, crash:host stops on a Swift runtime
            // error: what the crash reports are for.
            log("script: crashing (\(arg))")
            if arg == "go" {
                TernnativeCrash("crash:go from a script")
            } else {
                fatalError("crash:host from a script")
            }
        case "hover":
            // hover:Text points at the middle of the text, as a mouse
            // would (TernPointer.swift); hover alone moves the pointer
            // out of the window.
            if arg.isEmpty {
                topScreen?.hover?.leave()
            } else if let s = topScreen, let l = s.ordered(TernLabel.self).first(where: { $0.text?.trimmingCharacters(in: .whitespaces) == arg }) {
                s.hover?.point(at: l.convert(CGPoint(x: l.bounds.midX, y: l.bounds.midY), to: s.view))
            } else {
                missing = "nothing shows \(arg)"
            }
        case "key":
            // key:Combo presses keys as a Mac's keyboard does, such as
            // key:mod+k or key:tab: a menu item's shortcut runs the item,
            // Tab moves between fields, other keys go to the app.
            if !pressKey(arg) { missing = "no key \(arg)" }
        case "menu":
            // menu:Text runs the app's menu item that reads Text.
            if let it = TernMac.menus.flatMap(\.items).first(where: { $0.s == arg }) {
                send(it.n, "click")
            } else {
                missing = "no menu item \(arg)"
            }
        case "shot":
            // shot:path saves the window as a PNG at path.
            if let err = screenshot(arg) { missing = err }
        case "wait":
            delay += Double(arg) ?? 1
        case "scroll":
            // scroll:Y scrolls the top screen's page to Y points from its
            // top, scroll:end to its end.
            if arg == "end" {
                scriptScrollEnd()
            } else if let sv = topScreen?.scroll {
                let y = min(sv.endOffset, -sv.adjustedContentInset.top + (Double(arg) ?? 0))
                sv.setContentOffset(CGPoint(x: sv.contentOffset.x, y: y), animated: false)
            }
        default:
            log("script: \(arg)")
        }
        if let missing {
            if Foundation.Date().timeIntervalSince(since) < 10 {
                // A page still laid out when scroll:end ran has grown
                // since: what the step waits for is at its end now.
                if scriptAtEnd { scriptScrollEnd() }
                DispatchQueue.main.asyncAfter(deadline: .now() + 0.25) { [weak self] in
                    self?.step(steps, since: since)
                }
                return
            }
            scriptFailures += 1
            log("script: FAIL \(step): \(missing)")
            if let w = axRoot { log("ax:\n" + TernHostController.axDump(w)) }
        }
        scriptAtEnd = step == "scroll:end"
        DispatchQueue.main.asyncAfter(deadline: .now() + delay) { [weak self] in
            self?.step(Array(steps.dropFirst()), since: Foundation.Date())
        }
    }

    /// type types letters into a focused field one by one, through the
    /// text input system. done gets what went wrong, if the field lost the
    /// keyboard on the way.
    private func type(_ letters: [Character], into field: UIView, done: @escaping (String?) -> Void) {
        guard let c = letters.first else { return done(nil) }
        (field as? UIKeyInput)?.insertText(String(c))
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.15) { [weak self] in
            guard field.isFirstResponder else { return done("the field lost the keyboard after \(c)") }
            self?.type(Array(letters.dropFirst()), into: field, done: done)
        }
    }

    /// pressKey presses a combo for a script (step key): a menu item with
    /// that shortcut, Tab between fields, else keydown and keyup.
    private func pressKey(_ combo: String) -> Bool {
        guard let (input, mods) = TernMac.shortcut(combo) else { return false }
        for m in TernMac.menus {
            for it in m.items where it.k.flatMap(TernMac.shortcut).map({ $0.0 == input && $0.1 == mods }) == true {
                send(it.n, "click")
                return true
            }
        }
        // The host's own commands (Tab, ⌘R, ⌘[), as the menu bar runs them.
        if let c = fieldCommands.first(where: { $0.input == input && $0.modifierFlags == mods }), let action = c.action {
            perform(action)
            return true
        }
        if typing && input != UIKeyCommand.inputEscape && mods.isDisjoint(with: [.command, .control]) { return true }
        // The web's name of a command's input (UIKeyCommand's constants
        // may be equal to one another, so no dictionary).
        func name(_ i: String) -> String? {
            switch i {
            case "\r": return "Enter"
            case " ": return " "
            case "\u{8}": return "Backspace"
            case UIKeyCommand.inputEscape: return "Escape"
            case UIKeyCommand.inputDelete: return "Delete"
            case UIKeyCommand.inputUpArrow: return "ArrowUp"
            case UIKeyCommand.inputDownArrow: return "ArrowDown"
            case UIKeyCommand.inputLeftArrow: return "ArrowLeft"
            case UIKeyCommand.inputRightArrow: return "ArrowRight"
            default: return nil
            }
        }
        var key = name(input) ?? input
        if name(input) == nil && mods.contains(.shift) { key = key.uppercased() }
        var code = name(input).map { $0 == " " ? "Space" : $0 } ?? ""
        if input.count == 1, let c = input.unicodeScalars.first {
            if CharacterSet.lowercaseLetters.contains(c) { code = "Key" + input.uppercased() }
            if CharacterSet.decimalDigits.contains(c) { code = "Digit" + input }
        }
        let d: [String: Any] = ["key": key, "code": code, "metaKey": mods.contains(.command), "ctrlKey": mods.contains(.control),
                                "altKey": mods.contains(.alternate), "shiftKey": mods.contains(.shift)]
        send(0, "keydown", d)
        send(0, "keyup", d)
        return true
    }

    /// screenshot saves the window as a PNG: nil, or what went wrong.
    func screenshot(_ path: String) -> String? {
        guard let w = view.window else { return "no window" }
        let r = UIGraphicsImageRenderer(bounds: w.bounds)
        let img = r.image { _ in w.drawHierarchy(in: w.bounds, afterScreenUpdates: true) }
        guard let png = img.pngData() else { return "no image" }
        do {
            try png.write(to: Foundation.URL(fileURLWithPath: path))
        } catch {
            return error.localizedDescription
        }
        log("script: screenshot \(path)")
        return nil
    }

    // MARK: Fonts

    private struct FontKey: Hashable {
        let key: String
        let size: Double
    }

    public func font(_ key: String?, _ size: Double) -> UIFont {
        let k = FontKey(key: key ?? "", size: size)
        if let f = fontCache[k] { return f }
        var f: UIFont
        if let key, let name = fonts[key], let gf = UIFont(name: name, size: size) {
            f = gf
        } else if let key {
            f = SystemFonts.font(key, size)
        } else {
            f = .systemFont(ofSize: size)
        }
        fontCache[k] = f
        return f
    }
}

/// One screen: a page of the app, with its own views.
open class TernScreen: UIViewController, UITextFieldDelegate, UITextViewDelegate, UIScrollViewDelegate, UIColorPickerViewControllerDelegate, UIGestureRecognizerDelegate, UISearchResultsUpdating, UISearchBarDelegate {
    public let id: Int
    public var url = ""
    /// The tab whose stack the screen is in.
    public var tabIndex = 0
    /// The nodes of the bar's items and menu items, by their text.
    public private(set) var barNodes: [String: Int] = [:]
    private var barSpec: [BarSpec] = []
    /// The plain buttons showBar made, by their index in barSpec.
    private var barButtons: [Int: UIBarButtonItem] = [:]
    /// The first screen of a full-screen presented stack: its bar has a
    /// close button.
    var closes = false {
        didSet { if closes != oldValue { showBar(barSpec, force: true) } }
    }
    /// The screen's navigation bar (data-native-navbar, mobile.navbar):
    /// "" a bar with its title, "hidden" none, "transparent" a bar
    /// without background or title over the page.
    var navbar = "" {
        didSet { if navbar != oldValue { applyNavbar() } }
    }
    /// How much of the page the keyboard covers.
    fileprivate(set) var keyboardOverlap: CGFloat = 0
    public let scroll: UIScrollView = TernPageScroll()
    public let page = UIView()
    public internal(set) var views: [String: UIView] = [:]
    weak var host: TernHostController?

    private var pool: [String: [UIView]] = [:]
    /// The sticky views (TernLook.swift).
    var stickies = Set<UIView>()
    private var reported: [Int: CGPoint] = [:]
    private var applying = false
    // Gestures (TernGestures.swift): the row whose swipe actions are
    // open, the refreshes running by the node they fired on, and the node
    // a pull to refresh of the page fires on.
    weak var openSwipe: TernSwipe?
    /// The row being dragged by its grip (TernReorder.swift).
    var reorderDrag: TernReorderDrag?
    var refreshing: [Int: UIRefreshControl] = [:]
    var pageRefresh = 0
    /// How the page scrolls (the page patch's type): "", contain, none or
    /// hidden.
    var pageScrolls = ""
    // The top layer (TernLayers.swift): popovers over the page, sheets
    // and alerts by their layer's key.
    var screenOverlay: TernOverlay?
    /// What the pointer hovers (TernPointer.swift).
    var hover: TernHover?
    var sheets: [String: TernSheetController] = [:]
    var alerts: [String: UIAlertController] = [:]
    /// What each alert's buttons do, by the alert's key and the button's
    /// title: a script's alert step taps them as a finger does.
    var alertTaps: [String: [String: () -> Void]] = [:]

    init(id: Int) {
        self.id = id
        super.init(nibName: nil, bundle: nil)
    }
    required public init?(coder: NSCoder) { fatalError() }

    open override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .systemBackground
        scroll.frame = view.bounds
        scroll.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        scroll.alwaysBounceVertical = false
        scroll.keyboardDismissMode = .interactive
        scroll.contentInsetAdjustmentBehavior = .always
        scroll.delegate = self
        insets()
        scroll.addSubview(topFill)
        scroll.addSubview(page)
        view.addSubview(scroll)
        fill.isHidden = true
        fill.isUserInteractionEnabled = false
        view.addSubview(fill)
        setContentScrollView(scroll, for: .top)
        if #available(iOS 26.0, *) {
            // The soft edge: content fades under the bar into what the
            // page shows there, as in the system's lists, not the hard
            // edge's opaque band in the bar's color.
            scroll.topEdgeEffect.style = .soft
        }
        hover = TernHover(screen: self)
        NotificationCenter.default.addObserver(
            self, selector: #selector(keyboardChanged(_:)),
            name: UIResponder.keyboardWillChangeFrameNotification, object: nil)
    }

    /// applyNavbar shows the bar as the screen says. A transparent bar has
    /// no background, shadow or title, and the page starts at the top of
    /// the screen, under the bar and the status bar.
    func applyNavbar() {
        if navbar == "transparent" {
            let a = UINavigationBarAppearance()
            a.configureWithTransparentBackground()
            a.titleTextAttributes = [.foregroundColor: UIColor.clear]
            a.largeTitleTextAttributes = [.foregroundColor: UIColor.clear]
            navigationItem.standardAppearance = a
            navigationItem.scrollEdgeAppearance = a
            navigationItem.compactAppearance = a
            navigationItem.compactScrollEdgeAppearance = a
            navigationItem.largeTitleDisplayMode = .never
        } else {
            navigationItem.standardAppearance = nil
            navigationItem.scrollEdgeAppearance = nil
            navigationItem.compactAppearance = nil
            navigationItem.compactScrollEdgeAppearance = nil
        }
        if isViewLoaded {
            insets()
            updateTopBackdrop()
            if navbar == "transparent", view.window != nil { host?.safeAreaChanged(view.safeAreaInsets.top) }
        }
    }

    /// fullBleed reports whether the page starts at the top of the
    /// display, under the status bar: under a transparent bar, and
    /// without one, as in the platform's own bar-less apps.
    var fullBleed: Bool { navbar == "transparent" || navbar == "hidden" }

    /// Where the page's top left corner is in the view: the safe area's
    /// corner, or the display's top under a transparent bar or none.
    var pageInset: UIEdgeInsets {
        var i = view.safeAreaInsets
        if fullBleed { i.top = 0 }
        return i
    }

    /// insets keeps the page clear of the bars and the keyboard: UIKit's
    /// safe area, except under a transparent bar or none, where the page
    /// starts at the top and only the bottom is kept clear.
    func insets() {
        if fullBleed {
            if scroll.contentInsetAdjustmentBehavior != .never {
                // The offset was below the bar's inset: the page's top
                // goes to the screen's.
                let atTop = scroll.contentOffset.y <= -scroll.adjustedContentInset.top + 0.5
                scroll.contentInsetAdjustmentBehavior = .never
                if atTop { scroll.contentOffset.y = 0 }
            }
            let bottom = view.safeAreaInsets.bottom + keyboardOverlap
            scroll.contentInset = UIEdgeInsets(top: 0, left: 0, bottom: bottom, right: 0)
            scroll.verticalScrollIndicatorInsets = UIEdgeInsets(top: view.safeAreaInsets.top, left: 0, bottom: bottom, right: 0)
        } else {
            if scroll.contentInsetAdjustmentBehavior != .always {
                let atTop = scroll.contentOffset.y <= 0.5
                scroll.contentInsetAdjustmentBehavior = .always
                if atTop { scroll.contentOffset.y = -scroll.adjustedContentInset.top }
            }
            scroll.contentInset = UIEdgeInsets(top: 0, left: 0, bottom: keyboardOverlap, right: 0)
            scroll.verticalScrollIndicatorInsets = UIEdgeInsets(top: 0, left: 0, bottom: keyboardOverlap, right: 0)
        }
    }

    /// topBackdrop is the bar's background under a transparent bar, or
    /// the status bar's without one, before iOS 26: it fades in once the
    /// page scrolls under it, as a scroll edge appearance does.
    lazy var topBackdrop: UIVisualEffectView = {
        let v = UIVisualEffectView(effect: UIBlurEffect(style: .systemChromeMaterial))
        v.isUserInteractionEnabled = false
        v.alpha = 0
        return v
    }()

    /// updateTopBackdrop shows the top edge's background as UIKit does for
    /// a bar with a transparent scroll edge appearance: none while the page
    /// is at its top (its own header shows under the bar and the status
    /// bar), the system's once content scrolls under them, so the time and
    /// the back button never sit on bare text.
    func updateTopBackdrop() {
        guard isViewLoaded else { return }
        let scrolled = scroll.contentOffset.y > 0.5
        if #available(iOS 26.0, *) {
            scroll.topEdgeEffect.isHidden = fullBleed && !scrolled
            return
        }
        guard fullBleed else {
            topBackdrop.removeFromSuperview()
            return
        }
        if topBackdrop.superview == nil {
            view.insertSubview(topBackdrop, aboveSubview: scroll)
        }
        topBackdrop.frame = CGRect(x: 0, y: 0, width: view.bounds.width, height: view.safeAreaInsets.top)
        let alpha: CGFloat = scrolled ? 1 : 0
        if topBackdrop.alpha != alpha {
            UIView.animate(withDuration: 0.15) { self.topBackdrop.alpha = alpha }
        }
    }

    /// The area layout fills: the safe area's width, and its height.
    var contentArea: CGSize {
        view.bounds.inset(by: view.safeAreaInsets).size
    }

    open override func viewSafeAreaInsetsDidChange() {
        super.viewSafeAreaInsetsDidChange()
        if navbar == "transparent" {
            insets()
            host?.safeAreaChanged(view.safeAreaInsets.top)
        } else if navbar == "hidden" {
            insets()
        }
        host?.screenResized(self)
    }

    /// fill paints the screen below the viewport (the home indicator's
    /// area, and what is behind the keyboard) in the color of what is
    /// fixed at the viewport's bottom, such as a composer: the "fill"
    /// patch.
    let fill = UIView()
    /// Whether the fill patch has a color, and whether a scroll view runs
    /// on under the home indicator itself (fitEdges): then the fill goes
    /// behind the page, which would otherwise hide its rows there.
    private var fillWanted = false
    private var edgeScrolls = false

    private func showFill() {
        fill.isHidden = !fillWanted
        // In the page's scroll view, under the page, the scroll view's
        // rows that run on under the home indicator draw over it.
        if edgeScrolls, fill.superview !== scroll {
            scroll.insertSubview(fill, belowSubview: page)
            layoutFill()
        } else if !edgeScrolls, fill.superview !== view {
            view.addSubview(fill)
            layoutFill()
        }
    }

    /// topFill paints the scroll view above the page (under the bar) in
    /// the color along the page's top edge: the "fill" patch of type top.
    /// It is in the scroll view, so it moves with the page.
    let topFill: UIView = {
        let v = UIView(frame: CGRect(x: 0, y: -4000, width: 4000, height: 4000))
        v.isHidden = true
        v.isUserInteractionEnabled = false
        v.autoresizingMask = [.flexibleWidth]
        return v
    }()

    /// The fill starts where Go's viewport ends: above the keyboard when it
    /// is open, so that the bar on it shows behind the keyboard's rounded
    /// top corners.
    private func layoutFill() {
        let b = view.safeAreaInsets.bottom + keyboardOverlap
        fill.frame = CGRect(x: 0, y: view.bounds.height - b, width: view.bounds.width, height: b)
        if fill.superview === scroll {
            fill.frame = view.convert(fill.frame, to: scroll)
        }
    }

    private var fitPending = false

    /// fitEdgesSoon fits the scroll views to the screen's edges once
    /// this update's views are in place.
    func fitEdgesSoon() {
        guard !fitPending else { return }
        fitPending = true
        DispatchQueue.main.async { [weak self] in
            self?.fitPending = false
            self?.fitEdges()
        }
    }

    /// fitEdges lets a scroll view that ends at the page's bottom (a
    /// pushed page whose root is an overflow container, such as a settings
    /// list, or the scrolling part of a `height: 100dvh` page under a
    /// header, a grid's row) reach the screen's bottom edge, as a
    /// UITableView does: its frame
    /// runs down past the home indicator (and under a tab bar), with that
    /// area as its content inset, so its content scrolls under them and
    /// its end clears them. Its top stays at the bar's bottom edge: the
    /// area behind the bar shows the page's top color (the top fill), as
    /// the page doesn't scroll. Its offset, as Go counts it, is from its
    /// inset.
    func fitEdges() {
        guard isViewLoaded else { return }
        let area = contentArea
        let outer = scroll.adjustedContentInset
        // The page itself mustn't scroll: then it is the page that runs
        // under the bars.
        let pageFits = page.frame.height <= area.height + 0.5
        var follow: UIScrollView = scroll
        for sc in ordered(TernScroll.self) {
            var want = UIEdgeInsets.zero
            if pageFits, !sc.styled.isNull, let sup = sc.superview, !inScroll(sup) {
                // Wherever its top is, and however wide: what reaches the
                // viewport's bottom runs on under the home indicator, as
                // long as nothing around it clips it there.
                let f = sup.convert(sc.styled, to: page)
                if f.minY < area.height - 0.5, abs(f.maxY - area.height) < 0.5, f.minX > -0.5, f.maxX < area.width + 0.5, !clipped(sup) {
                    want = UIEdgeInsets(top: 0, left: 0, bottom: outer.bottom, right: 0)
                    follow = sc
                }
            }
            if !sc.styled.isNull {
                let f = sc.styled.inset(by: UIEdgeInsets(top: -want.top, left: 0, bottom: -want.bottom, right: 0))
                if sc.frame != f { sc.frame = f }
            }
            if want == sc.edges { continue }
            let y = sc.contentOffset.y + sc.edges.top
            sc.edges = want
            sc.contentInset = want
            sc.verticalScrollIndicatorInsets = want
            sc.contentOffset.y = y - want.top
        }
        if edgeScrolls != (follow !== scroll) {
            edgeScrolls = follow !== scroll
            showFill()
        }
        if contentScrollView(for: .bottom) !== follow {
            setContentScrollView(follow, for: .bottom)
            edgeElements()
        }
    }

    /// The tab bar's scroll edge interaction for a scroll view that
    /// fills the page, and the bar it is on.
    private var edgeInteractions: [(UIView, UIInteraction)] = []

    /// edgeElements ties the tab bar to the scroll view that fills the
    /// page, while this screen shows: its scroll edge effect (iOS 26)
    /// follows it, as it does a page's. UIKit ties it to the page's own
    /// scroll view, whose safe area holds the bars; a scroll view in the
    /// page has none.
    func edgeElements() {
        for (v, i) in edgeInteractions { v.removeInteraction(i) }
        edgeInteractions = []
        guard #available(iOS 26.0, *), view.window != nil, let sc = contentScrollView(for: .bottom) as? TernScroll,
              let bar = tabBarController?.tabBar, !bar.isHidden else { return }
        let i = UIScrollEdgeElementContainerInteraction()
        i.scrollView = sc
        i.edge = .bottom
        sc.bottomEdgeEffect.style = .soft
        bar.addInteraction(i)
        edgeInteractions.append((bar, i))
    }

    open override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        edgeElements()
    }

    open override func viewWillDisappear(_ animated: Bool) {
        super.viewWillDisappear(animated)
        for (v, i) in edgeInteractions { v.removeInteraction(i) }
        edgeInteractions = []
    }

    /// inScroll reports whether v is in a scroll view other than the page.
    /// edgeReason says why sc doesn't run on to the screen's bottom edge,
    /// for a failing edge step.
    func edgeReason(_ sc: TernScroll) -> String {
        let area = contentArea
        guard let sup = sc.superview else { return "not in the page" }
        let f = sc.styled.isNull ? .null : sup.convert(sc.styled, to: page)
        return String(format: "page %.0f tall in %.0f; its frame %.0f,%.0f %.0fx%.0f; in a scroll view: %@; clipped: %@",
                      page.frame.height, area.height, f.minX, f.minY, f.width, f.height,
                      inScroll(sup) ? "yes" : "no", clipped(sup) ? "yes" : "no")
    }

    /// clipped reports whether a box from v up to the page clips its
    /// content at its bottom edge, short of the screen's: a scroll view in
    /// it can't reach past the viewport.
    private func clipped(_ v: UIView) -> Bool {
        let area = contentArea
        var p: UIView? = v
        while let c = p, c !== page {
            if c.clipsToBounds, c.convert(c.bounds, to: page).maxY < area.height + 0.5 { return true }
            p = c.superview
        }
        return false
    }

        private func inScroll(_ v: UIView) -> Bool {
        var p: UIView? = v
        while let c = p, c !== page {
            if c is TernScroll { return true }
            p = c.superview
        }
        return p == nil
    }

    open override func viewDidLayoutSubviews() {
        super.viewDidLayoutSubviews()
        fitEdges()
        layoutFill()
        layoutOverlay()
        updateTopBackdrop()
        // A Mac window (or an iPad's) changes size without changing its
        // safe area: lay the app out at the new size too. screenResized
        // does nothing when the size is the same.
        host?.screenResized(self)
    }

    // MARK: Events

    /// A tap on a box that listens to click: the click goes to the
    /// deepest element under the finger and bubbles up to the box, as in
    /// a browser.
    @objc private func tapped(_ sender: UITapGestureRecognizer) {
        guard let box = sender.view else { return }
        var v: UIView? = box.hitTest(sender.location(in: box), with: nil)
        while let c = v, c !== box, !(c is TernView) { v = c.superview }
        if let t = (v as? TernView) ?? (box as? TernView) { host?.send(t.node, "click") }
    }

    /// A box's tap leaves a touch alone that something inside it handles:
    /// a control (a button, a field, a switch) or a box with a tap of its
    /// own, whose click bubbles up to this box anyway.
    public func gestureRecognizer(_ g: UIGestureRecognizer, shouldReceive touch: UITouch) -> Bool {
        guard g is UITapGestureRecognizer, let box = g.view else { return true }
        var v = touch.view
        while let c = v, c !== box {
            if c is UIControl || c is UITextView { return false }
            if c.gestureRecognizers?.contains(where: { $0 is UITapGestureRecognizer && $0.isEnabled && $0.delegate === self }) == true { return false }
            v = c.superview
        }
        return true
    }

    @objc private func pressed(_ sender: TernButton) {
        host?.send(sender.node, "click")
    }

    @objc private func pressedFile(_ sender: TernFileButton) {
        host?.send(sender.node, "click")
    }

    /// The color input being picked, and the value it had.
    private weak var picking: TernColor?
    private var pickedFrom = ""

    @objc private func pressedColor(_ sender: TernColor) {
        host?.send(sender.node, "click")
        guard let top = host?.presentedViewController ?? host else { return }
        let p = UIColorPickerViewController()
        p.supportsAlpha = false
        p.selectedColor = TernColor.color(sender.value)
        p.delegate = self
        picking = sender
        pickedFrom = sender.value
        top.present(p, animated: true)
    }

    // The color picker: input while it changes, change when it closes
    // with another color, as a browser's color input fires them.
    public func colorPickerViewController(_ p: UIColorPickerViewController, didSelect color: UIColor, continuously: Bool) {
        guard let c = picking else { return }
        let v = TernColor.hex(color)
        guard v != c.value else { return }
        c.set(v)
        host?.send(c.node, "input", ["value": v])
    }

    public func colorPickerViewControllerDidFinish(_ p: UIColorPickerViewController) {
        guard let c = picking else { return }
        picking = nil
        if c.value != pickedFrom { host?.send(c.node, "change", ["value": c.value]) }
    }

    @objc private func toggled(_ sender: TernCheck) {
        sender.checked.toggle()
        host?.send(sender.node, "change", ["checked": sender.checked])
        host?.send(sender.node, "click")
    }

    @objc private func edited(_ sender: TernField) {
        // Wait for a composition (IME, marked text) to end.
        guard sender.markedTextRange == nil else { return }
        host?.send(sender.node, "input", ["value": sender.text ?? ""])
    }

    /// readonly: no keyboard, no editing.
    public func textFieldShouldBeginEditing(_ field: UITextField) -> Bool {
        !((field as? TernField)?.readOnly ?? false)
    }

    public func textFieldDidBeginEditing(_ field: UITextField) {
        if let f = field as? TernField { host?.send(f.node, "focus") }
    }

    public func textFieldDidEndEditing(_ field: UITextField) {
        if let f = field as? TernField {
            host?.send(f.node, "change", ["value": f.text ?? ""])
            host?.send(f.node, "blur")
            host?.send(f.node, "focusout")
        }
        host?.fieldEnded()
    }

    // The user's selection: Go keeps it for selectionStart and
    // selectionEnd (mobile/keyboard.go), without calling the app.
    private var sentSelection: (Int, Int, Int) = (0, -1, -1)

    private func selectionChanged(_ node: Int, _ v: UITextInput) {
        guard node != 0, let r = v.selectedTextRange else { return }
        let a = v.offset(from: v.beginningOfDocument, to: r.start), b = v.offset(from: v.beginningOfDocument, to: r.end)
        guard sentSelection != (node, a, b) else { return }
        sentSelection = (node, a, b)
        _ = host?.send(node, "tern:selection", ["start": a, "end": b])
    }

    public func textFieldDidChangeSelection(_ field: UITextField) {
        if let f = field as? TernField { selectionChanged(f.node, f) }
    }

    public func textViewDidChangeSelection(_ tv: UITextView) {
        if let a = tv as? TernTextArea { selectionChanged(a.node, a) }
    }

    public func textViewDidBeginEditing(_ tv: UITextView) {
        if let a = tv as? TernTextArea { host?.send(a.node, "focus") }
    }

    public func textViewDidChange(_ tv: UITextView) {
        guard let a = tv as? TernTextArea, tv.markedTextRange == nil else { return }
        a.updateHint()
        host?.send(a.node, "input", ["value": tv.text ?? ""])
    }

    public func textViewDidEndEditing(_ tv: UITextView) {
        if let a = tv as? TernTextArea {
            host?.send(a.node, "change", ["value": tv.text ?? ""])
            host?.send(a.node, "blur")
            host?.send(a.node, "focusout")
        }
        host?.fieldEnded()
    }

    @objc private func switched(_ sender: TernSwitch) {
        host?.send(sender.node, "change", ["checked": sender.isOn])
        host?.send(sender.node, "click")
    }

    @objc private func slid(_ sender: TernSlider) {
        let v = sender.snapped()
        guard v != sender.sent else { return }
        sender.sent = v
        host?.send(sender.node, "input", ["value": v])
    }

    @objc private func slideEnded(_ sender: TernSlider) {
        sender.value = Float(sender.sent) ?? sender.value
        host?.send(sender.node, "change", ["value": sender.sent])
    }

    @objc private func dated(_ sender: TernDate) {
        let v = sender.string()
        host?.send(sender.node, "input", ["value": v])
        host?.send(sender.node, "change", ["value": v])
    }

    // MARK: The navigation bar

    /// showBar puts the page's bar items (data-native-bar) into the
    /// navigation bar: buttons, and menus of them.
    /// retint shows the bar items again in the app's tint, and the
    /// switches (the rest follow the window's tint).
    func retint() {
        showBar(barSpec, force: true)
        for case let sw as TernSwitch in views.values { sw.accent = host?.tint }
    }

    func showBar(_ items: [BarSpec], force: Bool = false) {
        guard force || items != barSpec else { return }
        // Only a plain button's state changed (enabled, its node): change
        // the buttons in place. New buttons would drop a tap in progress,
        // such as one that ends a field's editing and so re-renders the
        // bar, and the user would have to tap again.
        if !force, updateBar(items) { return }
        barSpec = items
        barNodes = [:]
        barButtons = [:]
        func image(_ name: String?) -> UIKit.UIImage? { name.flatMap { $0.isEmpty ? nil : UIKit.UIImage(systemName: $0) } }
        func action(_ it: BarSpec) -> UIAction {
            let node = it.n ?? 0
            if let t = it.s, node != 0 { barNodes[t] = node }
            let a = UIAction(title: it.s ?? "", image: image(it.i)) { [weak self] _ in self?.host?.send(node, "click") }
            if it.off == true { a.attributes.insert(.disabled) }
            if it.bad == true { a.attributes.insert(.destructive) }
            if it.chk == "on" { a.state = .on }
            return a
        }
        // A menu's entries: groups in place (between separators),
        // submenus, and actions.
        func element(_ it: BarSpec) -> UIMenuElement {
            if let sub = it.items, !sub.isEmpty {
                if it.grp == true { return UIMenu(title: "", options: .displayInline, children: sub.map(element)) }
                return UIMenu(title: it.s ?? "", image: image(it.i), children: sub.map(element))
            }
            return action(it)
        }
        func button(_ it: BarSpec) -> UIBarButtonItem {
            if let sub = it.items, !sub.isEmpty {
                let b = UIBarButtonItem(image: image(it.i) ?? UIKit.UIImage(systemName: "ellipsis.circle"), menu: UIMenu(title: it.s ?? "", children: sub.map(element)))
                b.accessibilityLabel = it.s
                b.tintColor = host?.tint
                return b
            }
            if let av = it.av, !av.isEmpty {
                return avatar(it, av)
            }
            let a = action(it)
            let b = image(it.i) != nil ? UIBarButtonItem(image: image(it.i), primaryAction: a) : UIBarButtonItem(title: it.s, primaryAction: a)
            b.accessibilityLabel = it.s
            b.isEnabled = it.off != true
            // The app's tint (mobile.tint): iOS 26's glass bar items
            // don't take the window's.
            b.tintColor = host?.tint
            return b
        }
        func made(_ i: Int) -> UIBarButtonItem {
            let b = button(items[i])
            if items[i].items?.isEmpty != false, items[i].av?.isEmpty != false { barButtons[i] = b }
            return b
        }
        var lead = items.indices.filter { items[$0].lead == true }.map(made)
        if closes {
            let close = UIBarButtonItem(systemItem: .close, primaryAction: UIAction { [weak self] _ in self?.host?.closeShown() })
            lead.insert(close, at: 0)
        }
        // UIKit lays trailing items out from the right edge: reversed,
        // they read in the page's order.
        let trail = items.indices.filter { items[$0].lead != true }.map(made).reversed()
        navigationItem.leftBarButtonItems = lead.isEmpty ? nil : lead
        navigationItem.leftItemsSupplementBackButton = true
        navigationItem.rightBarButtonItems = trail.isEmpty ? nil : Array(trail)
    }

    /// updateBar changes the bar's buttons in place to items, if they
    /// differ from what it shows only in a plain button's enabled state or
    /// node. It reports whether it did.
    private func updateBar(_ items: [BarSpec]) -> Bool {
        guard items.count == barSpec.count, !items.isEmpty else { return false }
        for (i, (a, b)) in zip(items, barSpec).enumerated() {
            guard barButtons[i] != nil, a.s == b.s, a.i == b.i, a.lead == b.lead, a.bad == b.bad,
                  a.items == nil || a.items?.isEmpty == true, a.av == nil || a.av?.isEmpty == true else { return false }
        }
        for (i, it) in items.enumerated() where it != barSpec[i] {
            guard let b = barButtons[i] else { continue }
            let node = it.n ?? 0
            if node != (barSpec[i].n ?? 0) {
                let a = UIAction(title: it.s ?? "", image: it.i.flatMap { $0.isEmpty ? nil : UIKit.UIImage(systemName: $0) }) { [weak self] _ in self?.host?.send(node, "click") }
                b.primaryAction = a
                if let t = it.s { barNodes[t] = node }
            }
            b.isEnabled = it.off != true
        }
        barSpec = items
        return true
    }

    /// avatar is a bar item with data-native-avatar: a round picture, the
    /// item's image or else its initials, in the page's colors for them
    /// (Avatar's circle), else on the tint's soft color.
    private func avatar(_ it: BarSpec, _ initials: String) -> UIBarButtonItem {
        let node = it.n ?? 0
        if let t = it.s, node != 0 { barNodes[t] = node }
        let side: CGFloat = 32
        let b = UIButton(type: .custom)
        b.frame = CGRect(x: 0, y: 0, width: side, height: side)
        b.layer.cornerRadius = side / 2
        b.clipsToBounds = true
        let tint = host?.tint ?? view.tintColor ?? .systemBlue
        func color(_ c: [Double]?) -> UIColor? {
            guard let c, c.count == 4 else { return nil }
            return UIColor(red: c[0], green: c[1], blue: c[2], alpha: c[3])
        }
        b.backgroundColor = color(it.avbg) ?? tint.withAlphaComponent(0.16)
        // The initials shrink to fit the circle, on one line.
        let label = UILabel(frame: b.bounds.insetBy(dx: 3, dy: 3))
        label.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        label.text = initials
        label.textColor = color(it.avfg) ?? tint
        label.font = .systemFont(ofSize: 13, weight: .semibold)
        label.textAlignment = .center
        label.numberOfLines = 1
        label.adjustsFontSizeToFitWidth = true
        label.minimumScaleFactor = 0.4
        label.baselineAdjustment = .alignCenters
        label.isUserInteractionEnabled = false
        label.isAccessibilityElement = false
        b.addSubview(label)
        b.imageView?.contentMode = .scaleAspectFill
        b.contentHorizontalAlignment = .fill
        b.contentVerticalAlignment = .fill
        b.isEnabled = it.off != true
        b.accessibilityLabel = it.s
        b.addAction(UIAction { [weak self] _ in self?.host?.send(node, "click") }, for: .touchUpInside)
        b.widthAnchor.constraint(equalToConstant: side).isActive = true
        b.heightAnchor.constraint(equalToConstant: side).isActive = true
        if let url = it.img, !url.isEmpty {
            func show(_ img: UIKit.UIImage?) {
                guard let img else { return }
                label.isHidden = true
                b.setImage(img, for: .normal)
                b.backgroundColor = .clear
            }
            if let img = TernImages.shared.cached(url) { show(img) } else { TernImages.shared.load(url) { [weak b] img in if b != nil { show(img) } } }
        }
        let item = UIBarButtonItem(customView: b)
        item.accessibilityLabel = it.s
        item.isEnabled = it.off != true
        // iOS 26's bar puts items on glass: a picture stands on its own.
        if #available(iOS 26.0, *) { item.hidesSharedBackground = true }
        return item
    }

    // MARK: The search field (data-native-search)

    /// The node of the input the navigation bar's search field stands
    /// for (0: none), and the text Go has.
    public private(set) var searchNode = 0
    private var searchSent = ""

    /// showSearch puts a search field into the navigation bar, for the
    /// input node (0 removes it): UISearchController, under the title.
    /// keepBar keeps the bar and its items while the field is edited, as
    /// a picker in a sheet does (else UIKit moves the bar away).
    func showSearch(_ node: Int, placeholder: String, label: String, value: String, keepBar: Bool = false) {
        guard node != 0 else {
            searchNode = 0
            navigationItem.searchController = nil
            return
        }
        searchNode = node
        let sc: UISearchController
        if let have = navigationItem.searchController {
            sc = have
        } else {
            sc = UISearchController(searchResultsController: nil)
            sc.obscuresBackgroundDuringPresentation = false
            sc.searchResultsUpdater = self
            sc.searchBar.delegate = self
            navigationItem.searchController = sc
            navigationItem.hidesSearchBarWhenScrolling = false
            navigationItem.preferredSearchBarPlacement = .stacked
            // iOS 26 may move a search field into a toolbar at the
            // screen's bottom, as when it arrives while the bar was
            // hidden (content that replaces a signed-out screen): it
            // belongs under the title, as the page put it.
            if #available(iOS 26.0, *) { navigationItem.searchBarPlacementAllowsToolbarIntegration = false }
            definesPresentationContext = true
            if let nc = navigationController, nc.viewControllers.first === self { host?.expandBar(nc) }
        }
        sc.hidesNavigationBarDuringPresentation = !keepBar
        sc.searchBar.placeholder = placeholder.isEmpty ? nil : placeholder
        sc.searchBar.searchTextField.accessibilityLabel = label.isEmpty ? nil : label
        if let tint = host?.tint { sc.searchBar.tintColor = tint }
        searchSent = value
        if (sc.searchBar.text ?? "") != value { sc.searchBar.text = value }
    }

    /// typeSearch types text into the search field, for a script: a
    /// trailing "\n" presses Search too.
    func typeSearch(_ text: String) {
        guard let sc = navigationItem.searchController else { return }
        let submit = text.hasSuffix("\\n")
        let t = submit ? String(text.dropLast(2)) : text
        sc.isActive = true
        sc.searchBar.text = t
        searchInput(t)
        if submit { searchBarSearchButtonClicked(sc.searchBar) }
    }

    /// searchInput tells the app that the text is t: an input event.
    private func searchInput(_ t: String) {
        guard searchNode != 0, t != searchSent else { return }
        searchSent = t
        host?.send(searchNode, "input", ["value": t])
    }

    public func updateSearchResults(for sc: UISearchController) {
        searchInput(sc.searchBar.text ?? "")
    }

    public func searchBar(_ bar: UISearchBar, textDidChange text: String) {
        searchInput(text)
        // The clear button: the web's search event, as for Return.
        if text.isEmpty, searchNode != 0 { host?.send(searchNode, "search") }
    }

    public func searchBarSearchButtonClicked(_ bar: UISearchBar) {
        guard searchNode != 0 else { return }
        searchInput(bar.text ?? "")
        let node = searchNode
        host?.send(node, "keydown", ["key": "Enter", "code": "Enter"])
        host?.send(node, "search")
        host?.send(node, "keyup", ["key": "Enter", "code": "Enter"])
        bar.resignFirstResponder()
    }

    public func searchBarCancelButtonClicked(_ bar: UISearchBar) {
        guard searchNode != 0 else { return }
        let had = searchSent
        searchInput("")
        if !had.isEmpty { host?.send(searchNode, "search") }
    }

    public func searchBarTextDidBeginEditing(_ bar: UISearchBar) {
        if searchNode != 0 { host?.send(searchNode, "focus") }
    }

    public func searchBarTextDidEndEditing(_ bar: UISearchBar) {
        if searchNode != 0 { host?.send(searchNode, "blur") }
    }

    public func textFieldShouldReturn(_ field: UITextField) -> Bool {
        if let f = field as? TernField {
            f.resignFirstResponder()
            host?.send(f.node, "keydown", ["key": "Enter"])
        }
        return false
    }

    /// The page's offset as Go counts it: from the top of the content,
    /// under the navigation bar.
    private func offset(_ sv: UIScrollView) -> CGPoint {
        if let sc = sv as? TernScroll {
            return CGPoint(x: sc.contentOffset.x + sc.edges.left, y: sc.contentOffset.y + sc.edges.top)
        }
        guard sv === scroll else { return sv.contentOffset }
        let inset = sv.adjustedContentInset
        return CGPoint(x: sv.contentOffset.x + inset.left, y: sv.contentOffset.y + inset.top)
    }

    /// Scrolling tells Go when a scroll view has moved far enough that
    /// other rows come into view.
    public func scrollViewDidScroll(_ sv: UIScrollView) {
        if sv === scroll { updateTopBackdrop() }
        guard !applying else { return }
        restick(sv)
        TernWebView.reveal()
        let node = (sv as? TernScroll)?.node ?? 0
        let o = offset(sv)
        let last = reported[node] ?? .zero
        let step = max(40, min(sv.bounds.height, sv.bounds.width) / 4)
        if abs(o.y - last.y) >= step || abs(o.x - last.x) >= step {
            reportScroll(node, o)
        }
    }

    public func scrollViewDidEndDecelerating(_ sv: UIScrollView) {
        reportScroll((sv as? TernScroll)?.node ?? 0, offset(sv))
    }

    public func scrollViewDidEndScrollingAnimation(_ sv: UIScrollView) {
        reportScroll((sv as? TernScroll)?.node ?? 0, offset(sv))
    }

    public func scrollViewDidEndDragging(_ sv: UIScrollView, willDecelerate: Bool) {
        if !willDecelerate { reportScroll((sv as? TernScroll)?.node ?? 0, offset(sv)) }
    }

    public func reportScroll(_ node: Int, _ o: CGPoint) {
        reported[node] = o
        host?.scrolled(id, node, o)
    }

    @objc private func keyboardChanged(_ note: Foundation.Notification) {
        guard let end = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
        host?.keyboardEnd = end
        guard view.window != nil else { return }
        keyboard(end)
    }

    private func keyboard(_ end: CGRect) {
        let local = view.convert(end, from: nil)
        let overlap = end.isNull ? 0 : max(0, view.bounds.maxY - local.minY - view.safeAreaInsets.bottom)
        if overlap != keyboardOverlap {
            keyboardOverlap = overlap
            insets()
            layoutFill()
        }
        host?.keyboardChanged(self, overlap)
    }

    /// remeasureKeyboard measures the keyboard's last frame against this
    /// screen, once it is on top: one that closed (or opened) while
    /// another screen was on top was told to that one, or while patches
    /// were applied (TernHostController.afterApplying).
    func remeasureKeyboard() {
        guard isViewLoaded, view.window != nil, let end = host?.keyboardEnd else { return }
        keyboard(end)
    }

    /// ordered returns the screen's views of a kind, top to bottom.
    /// textFields is the screen's text fields and text areas, in order.
    func textFields() -> [UIView] {
        ordered(UIView.self).filter { $0 is TernField || $0 is TernTextArea }
    }

    func ordered<T: UIView>(_: T.Type) -> [T] {
        views.values.compactMap { $0 as? T }.sorted {
            let a = $0.convert(CGPoint.zero, to: page), b = $1.convert(CGPoint.zero, to: page)
            return a.y != b.y ? a.y < b.y : a.x < b.x
        }
    }

    /// reaches checks that a tap on the middle of the nth text that reads
    /// text gets to target, the button or box tappable found: nil if it
    /// does, else what goes wrong. A button (a UIControl) only hears a
    /// touch that hit-tests to it; a gesture of an ancestor box hears the
    /// touches of its descendants.
    func reaches(_ text: String, _ nth: Int, _ target: UIView) -> String? {
        var seen = 0
        for l in ordered(TernLabel.self) where l.text?.trimmingCharacters(in: .whitespaces) == text {
            guard l.isDescendant(of: target) else { continue }
            if seen < nth {
                seen += 1
                continue
            }
            guard let window = l.window else { return nil }
            // A finger can only tap what is on screen: scroll the text
            // into view first, as a user would, so that a button below
            // the fold of a small phone doesn't hit-test outside the window.
            var sv = l.superview
            while let c = sv, !(c is UIScrollView) { sv = c.superview }
            if let scroll = sv as? UIScrollView {
                scroll.scrollRectToVisible(l.convert(l.bounds, to: scroll).insetBy(dx: 0, dy: -24), animated: false)
                scroll.layoutIfNeeded()
            }
            let p = l.convert(CGPoint(x: l.bounds.midX, y: l.bounds.midY), to: window)
            guard let hit = window.hitTest(p, with: nil) else { return "a tap on \(text) hits nothing" }
            if target is TernButton {
                return hit === target ? nil : "a tap on \(text) lands on a \(type(of: hit)) in the button, which doesn't get it"
            }
            return hit.isDescendant(of: target) ? nil : "a tap on \(text) lands on a \(type(of: hit)) outside it"
        }
        return nil
    }

    /// tappable returns the button or tappable box around the text.
    func tappable(showing text: String, _ nth: Int = 0) -> UIView? {
        var seen = 0
        for l in ordered(TernLabel.self) where l.text?.trimmingCharacters(in: .whitespaces) == text {
            var v: UIView? = l
            while let c = v, c !== page {
                if c is TernButton || (c as? TernBox)?.tap?.isEnabled == true || (c as? TernImage)?.tap?.isEnabled == true {
                    if seen == nth { return c }
                    seen += 1
                    break
                }
                v = c.superview
            }
        }
        return nil
    }

    // MARK: Patches

    /// apply applies one patch to this screen's views.
    public func apply(_ p: Patch) {
        applying = true
        defer { applying = false }
        closeSwipe(for: p)
        switch p.op {
        case "page":
            page.frame = CGRect(x: 0, y: 0, width: p.w ?? 0, height: p.h ?? 0)
            scroll.contentSize = page.frame.size
            if let bg = p.bg, bg[3] > 0 {
                scroll.backgroundColor = color(bg)
                view.backgroundColor = color(bg)
            } else {
                scroll.backgroundColor = nil
                view.backgroundColor = .systemBackground
            }
            pageScrolls = p.type ?? ""
            refreshPage(p.n ?? 0)
        case "fill" where p.type == "top":
            // What the page paints along its top edge: the area above the
            // page, behind the navigation bar and what a pull past the
            // top shows, takes it, as a list's background runs under a
            // UIKit bar.
            if let bg = p.bg, bg[3] > 0 {
                topFill.backgroundColor = color(bg)
                topFill.isHidden = false
            } else {
                topFill.isHidden = true
            }
        case "fill":
            if let bg = p.bg, bg[3] > 0 {
                fill.backgroundColor = color(bg)
                fillWanted = true
                layoutFill()
            } else {
                fillWanted = false
            }
            showFill()
        case "offset":
            // A reload's offsets, and scrolls from script and for the
            // keyboard ("smooth" ones animate).
            let smooth = p.type == "smooth" && !UIAccessibility.isReduceMotionEnabled
            if let k = p.k, !k.isEmpty {
                if let sv = views[k] as? TernScroll {
                    sv.setContentOffset(CGPoint(x: (p.dx ?? 0) - sv.edges.left, y: (p.dy ?? 0) - sv.edges.top), animated: smooth)
                    reported[sv.node] = CGPoint(x: p.dx ?? 0, y: p.dy ?? 0)
                }
            } else {
                let inset = scroll.adjustedContentInset
                scroll.setContentOffset(CGPoint(x: (p.dx ?? 0) - inset.left, y: (p.dy ?? 0) - inset.top), animated: smooth)
                reported[0] = CGPoint(x: p.dx ?? 0, y: p.dy ?? 0)
            }
        case "del":
            if let k = p.k, let v = views[k] {
                if let an = p.an, !an.isEmpty {
                    leaveAfter(v, an)
                    return
                }
                v.removeFromSuperview()
                drop(v)
            }
        case "add":
            guard let k = p.k, let spec = p.v else { return }
            if let old = views[k] {
                old.removeFromSuperview()
                drop(old)
            }
            let v = make(spec.t)
            (v as? TernView)?.key = k
            configure(v, spec)
            insert(v, into: p.p ?? "", after: p.after)
            views[k] = v
            if p.an != nil { play(v, p.an, keep: false) }
        case "anim":
            // An outro: the view stays at its last frame until Go removes it.
            guard let k = p.k, let v = views[k] else { return }
            v.isUserInteractionEnabled = false
            play(v, p.an, keep: true)
        case "set":
            guard let k = p.k, let spec = p.v, let v = views[k] else { return }
            if kind(of: v) == spec.t {
                if let an = p.an, !an.isEmpty {
                    let before = TernBefore(v)
                    configure(v, spec)
                    change(v, an, from: before)
                } else {
                    configure(v, spec)
                }
                return
            }
            // Another kind: a new view in its place, with its children.
            let nv = make(spec.t)
            (nv as? TernView)?.key = k
            configure(nv, spec)
            // In the window first: a focused field among the children
            // keeps the keyboard only if it never leaves the window.
            v.superview?.insertSubview(nv, aboveSubview: v)
            for c in container(v).subviews { container(nv).addSubview(c) }
            v.removeFromSuperview()
            views[k] = nv
        case "layer":
            layer(p)
        case "unlayer":
            unlayer(p)
        case "move":
            guard let k = p.k, let v = views[k] else { return }
            // Straight to its new place: taken out first, a view with a
            // focused field in it would close the keyboard, such as the
            // composer's row, which moves as its send button shows.
            if !insert(v, into: p.p ?? "", after: p.after) { v.removeFromSuperview() }
        case "shift":
            guard let pk = p.p, let from = p.from.flatMap({ views[$0] }), let to = p.to.flatMap({ views[$0] }) else { return }
            let parent = container(of: pk)
            let subs = parent.subviews
            guard let i = subs.firstIndex(of: from), let j = subs.firstIndex(of: to), i <= j else { return }
            let dx = CGFloat(p.dx ?? 0), dy = CGFloat(p.dy ?? 0)
            // The center, not the frame: a transformed view's frame is
            // its transformed bounds.
            for v in subs[i...j] {
                let before = p.an == nil ? nil : TernBefore(v)
                v.center = CGPoint(x: v.center.x + dx, y: v.center.y + dy)
                shiftSticky(v, dy)
                if let before { change(v, p.an, from: before) }
            }
        default:
            break
        }
    }

    func container(of key: String) -> UIView {
        if key.isEmpty { return page }
        return views[key].map(container) ?? page
    }

    private func container(_ v: UIView) -> UIView { (v as? TernScroll)?.content ?? v }

    @discardableResult
    private func insert(_ v: UIView, into parentKey: String, after: String?) -> Bool {
        // A parent that is gone (a closed sheet's views, dropped with it)
        // or not made: the view stays out of the screen rather than in the
        // page, where it would show at its place in that parent.
        guard parentKey.isEmpty || views[parentKey] != nil else { return false }
        let parent = container(of: parentKey)
        if let after, !after.isEmpty, let below = views[after], below.superview === parent {
            parent.insertSubview(v, aboveSubview: below)
        } else {
            parent.insertSubview(v, at: 0)
        }
        return true
    }

    /// drop forgets a removed view and its subtree, and keeps views for reuse.
    func drop(_ v: UIView) {
        for c in container(v).subviews where c is TernView {
            drop(c)
            c.removeFromSuperview()
        }
        if let tv = v as? TernView {
            if views[tv.key] === v { views[tv.key] = nil }
        }
        stickies.remove(v)
        (v as? TernBox)?.dropGestures()
        let k = kind(of: v)
        if k == "text" || k == "box" || k == "rect", pool[k, default: []].count < 300 {
            v.removeFromSuperview()
            // A label in the pool keeps no text, so no bitmap of it: a
            // label's backing store is its size times the screen's scale
            // squared, and the pool holds hundreds.
            (v as? UILabel)?.text = nil
            // Nor an outro's last frame.
            v.layer.removeAllAnimations()
            v.layer.mask = nil
            pool[k, default: []].append(v)
        }
    }

    private func kind(of v: UIView) -> String {
        switch v {
        case let b as TernBox: return b.isRect ? "rect" : "box"
        case is TernScroll: return "scroll"
        case is TernButton: return "button"
        case is TernField: return "input"
        case is TernTextArea: return "textarea"
        case is TernSelect: return "select"
        case is TernSwitch: return "switch"
        case is TernSlider: return "range"
        case is TernDate: return "date"
        case is TernCheck: return "check"
        case is TernLabel: return "text"
        case is TernShape: return "shape"
        case is TernImage: return "image"
        case is TernWebView: return "web"
        case is TernFileButton: return "file"
        case is TernColor: return "color"
        default: return ""
        }
    }

    private func make(_ kind: String) -> UIView {
        if let v = pool[kind]?.popLast() { return v }
        switch kind {
        case "button":
            let b = TernButton()
            b.addTarget(self, action: #selector(pressed(_:)), for: .touchUpInside)
            b.onPress = { [weak self, weak b] on in
                guard let self, let b, b.node != 0 else { return }
                _ = self.host?.send(b.node, "tern:active", ["on": on])
            }
            return b
        case "input":
            let f = TernField()
            f.delegate = self
            f.autocorrectionType = .default
            f.returnKeyType = .done
            f.addTarget(self, action: #selector(edited(_:)), for: .editingChanged)
            return f
        case "check":
            let c = TernCheck()
            c.addTarget(self, action: #selector(toggled(_:)), for: .touchUpInside)
            return c
        case "textarea":
            let a = TernTextArea(frame: .zero, textContainer: nil)
            a.delegate = self
            return a
        case "select":
            let sel = TernSelect(frame: .zero)
            sel.onPick = { [weak self, weak sel] v in
                guard let self, let sel else { return }
                self.host?.send(sel.node, "input", ["value": v])
                self.host?.send(sel.node, "change", ["value": v])
            }
            sel.onPickMany = { [weak self, weak sel] vs in
                guard let self, let sel else { return }
                // A multiple select's values, as JSON (mobile/controls.go).
                let json = (try? JSONSerialization.data(withJSONObject: vs)).flatMap { String(data: $0, encoding: .utf8) } ?? "[]"
                self.host?.send(sel.node, "input", ["value": json])
                self.host?.send(sel.node, "change", ["value": json])
            }
            return sel
        case "color":
            let c = TernColor(frame: .zero)
            c.addTarget(self, action: #selector(pressedColor(_:)), for: .touchUpInside)
            return c
        case "switch":
            let sw = TernSwitch()
            sw.addTarget(self, action: #selector(switched(_:)), for: .valueChanged)
            return sw
        case "range":
            let sl = TernSlider()
            sl.addTarget(self, action: #selector(slid(_:)), for: .valueChanged)
            sl.addTarget(self, action: #selector(slideEnded(_:)), for: [.touchUpInside, .touchUpOutside, .touchCancel])
            return sl
        case "date":
            let d = TernDate()
            d.addTarget(self, action: #selector(dated(_:)), for: .valueChanged)
            return d
        case "text":
            return TernLabel()
        case "image":
            let img = TernImage(frame: .zero)
            img.loaded = { [weak self, weak img] size in
                guard let self, let img, img.node != 0 else { return }
                if let size {
                    self.host?.send(img.node, "load", ["naturalWidth": Int(size.width.rounded()), "naturalHeight": Int(size.height.rounded())])
                } else {
                    self.host?.send(img.node, "error")
                }
            }
            return img
        case "web":
            let w = TernWebView(frame: .zero)
            w.loaded = { [weak self, weak w] in
                guard let self, let w, w.node != 0 else { return }
                self.host?.send(w.node, "load")
            }
            w.message = { [weak self, weak w] detail in
                guard let self, let w, w.node != 0 else { return }
                self.host?.send(w.node, "tern:message", detail)
            }
            return w
        case "file":
            let f = TernFileButton(frame: .zero)
            f.addTarget(self, action: #selector(pressedFile(_:)), for: .touchUpInside)
            return f
        case "shape":
            return TernShape(frame: .zero)
        case "scroll":
            let s = TernScroll()
            s.delegate = self
            return s
        case "rect":
            let b = TernBox()
            b.isRect = true
            return b
        default:
            return TernBox()
        }
    }

    private func configure(_ v: UIView, _ s: ViewSpec) {
        (v as? TernView)?.node = s.n ?? 0
        guard let host else { return }
        if let l = v as? TernLabel {
            let font = host.font(s.f, s.z ?? 16)
            let kern = CGFloat(s.ls ?? 0)
            if kern != 0 {
                // letter-spacing: after each character, as Go measured
                // the run (its width includes it).
                let a = NSAttributedString(string: s.s ?? "", attributes: [.font: font, .foregroundColor: color(s.c), .kern: kern])
                if l.kern != kern || l.attributedText != a { l.attributedText = a }
                l.kern = kern
            } else {
                if l.font != font { l.font = font }
                if l.text != s.s || l.kern != 0 { l.text = s.s }
                l.kern = 0
                l.textColor = color(s.c)
            }
            // UIKit puts a label's baseline at ascender below its top.
            let base = s.y + (s.b ?? s.h)
            let frame = CGRect(x: s.x, y: base - font.ascender, width: s.w + 2, height: font.lineHeight)
            if let tf = s.tf {
                // SVG text, turned about its baseline's start: Go's origin
                // is from its box's top, the label's top is at its ascender.
                var n = tf.split(separator: " ").map(String.init)
                if n.count == 6, let oy = Double(n[5]) {
                    n[5] = String(oy - (frame.minY - s.y))
                }
                place(l, frame, n.joined(separator: " "))
            } else if !l.transform.isIdentity {
                place(l, frame, nil)
            } else {
                l.frame = frame
            }
            accessibility(l, s)
            return
        }
        let frame = CGRect(x: s.x, y: s.y, width: s.w, height: s.h)
        place(v, frame, s.tf)
        if let sc = v as? TernScroll {
            sc.styled = s.tf == nil ? frame : .null
            if sc.edges != .zero, s.tf == nil {
                sc.frame = frame.inset(by: UIEdgeInsets(top: -sc.edges.top, left: 0, bottom: -sc.edges.bottom, right: 0))
            }
            // Wherever it is: one that ends at the page's bottom runs on.
            fitEdgesSoon()
        }
        stick(v, s.sk)
        if let sh = v as? TernShape {
            sh.set(s.s ?? "", fill: s.c[3] > 0 ? color(s.c) : nil, stroke: s.fg[3] > 0 ? color(s.fg) : nil,
                   width: s.bw ?? 0, style: s.it)
            gradient(sh, s.gr)
            sh.maskGradient()
            return
        }
        v.backgroundColor = s.c[3] > 0 ? color(s.c) : nil
        let r = min(s.r ?? 0, min(s.w, s.h) / 2)
        v.layer.cornerRadius = r
        if let rc = s.rc, rc != 0 {
            var m: CACornerMask = []
            if rc & 1 != 0 { m.insert(.layerMinXMinYCorner) }
            if rc & 2 != 0 { m.insert(.layerMaxXMinYCorner) }
            if rc & 4 != 0 { m.insert(.layerMaxXMaxYCorner) }
            if rc & 8 != 0 { m.insert(.layerMinXMaxYCorner) }
            v.layer.maskedCorners = m
        } else {
            v.layer.maskedCorners = [.layerMinXMinYCorner, .layerMaxXMinYCorner, .layerMaxXMaxYCorner, .layerMinXMaxYCorner]
        }
        v.layer.borderWidth = s.bw ?? 0
        v.layer.borderColor = (s.bw ?? 0) > 0 ? color(s.bc).cgColor : nil
        edges(v, s.be, frame.size)
        let alpha = 1 - (s.fd ?? 0)
        if let b = v as? TernButton {
            b.base = alpha
        } else if let f = v as? TernFileButton {
            f.base = alpha
            // Drawn clear rather than at alpha 0 (see TernFileButton.base).
            if f.clear {
                v.backgroundColor = nil
                v.layer.borderWidth = 0
            }
        } else {
            v.alpha = alpha
        }
        v.isHidden = s.hd ?? false
        v.clipsToBounds = s.cl ?? false
        spin(v, s.sp ?? 0)
        css(v, s.ca)
        shadow(v, s.sh, v.layer.cornerRadius)
        gradient(v, s.gr)
        outline(v, s.ol)
        switch v {
        case let f as TernField:
            f.font = host.font(s.f, s.z ?? 16)
            f.textColor = color(s.fg)
            f.placeholder = s.ph
            f.padding = UIEdgeInsets(top: s.p[0], left: s.p[3], bottom: s.p[2], right: s.p[1])
            f.textAlignment = TernKeys.alignment(s.ta)
            f.keyboardType = TernKeys.keyboard(s.kb)
            TernKeys.traits(f, s)
            // autocomplete first; the type's guess without one.
            if s.ac != nil {
                f.textContentType = TernKeys.content(s.ac)
            } else {
                f.textContentType = s.it == "email" ? .username : s.it == "password" ? .password : nil
            }
            f.returnKeyType = TernKeys.returnKey(s.ek, .done)
            f.readOnly = s.ro == true
            f.isSecureTextEntry = s.it == "password"
            // Only a value Go changed: what the user types is already
            // there, and setting it again would move the caret.
            let value = s.s ?? ""
            if f.text != value && f.markedTextRange == nil { f.text = value }
        case let a as TernTextArea:
            let font = host.font(s.f, s.z ?? 16)
            if a.font != font { a.font = font }
            a.textColor = color(s.fg)
            a.tintColor = nil
            a.padding = UIEdgeInsets(top: s.p[0], left: s.p[3], bottom: s.p[2], right: s.p[1])
            a.hint.text = s.ph
            a.textAlignment = TernKeys.alignment(s.ta)
            a.hint.textAlignment = a.textAlignment
            // As for a text field: only a value Go changed.
            let value = s.s ?? ""
            if a.text != value && a.markedTextRange == nil { a.text = value }
            a.lineHeight = s.lh ?? 0
            a.fitLines()
            a.isEditable = s.off != true && s.ro != true
            a.keyboardType = TernKeys.keyboard(s.kb)
            TernKeys.traits(a, s)
            a.returnKeyType = TernKeys.returnKey(s.ek, .default)
            if s.ac != nil { a.textContentType = TernKeys.content(s.ac) }
            a.updateHint()
        case let sel as TernSelect:
            sel.label.font = host.font(s.f, s.z ?? 16)
            sel.label.textColor = color(s.fg)
            sel.chevron.tintColor = color(s.fg).withAlphaComponent(0.6)
            sel.chevron.isHidden = s.pl == true
            sel.padding = UIEdgeInsets(top: s.p[0], left: s.p[3], bottom: s.p[2], right: s.p[1])
            sel.set(s.o ?? "", selected: s.rg ?? "", text: s.s ?? "", multiple: s.it == "multiple")
            sel.isEnabled = s.off != true
            sel.setNeedsLayout()
        case let sw as TernSwitch:
            sw.accent = host.tint
            if sw.isOn != (s.on ?? false) { sw.setOn(s.on ?? false, animated: sw.window != nil) }
            sw.isEnabled = s.off != true
            sw.backgroundColor = nil
        case let sl as TernSlider:
            sl.set(s.rg ?? "0 100 1", s.s ?? "50")
            sl.isEnabled = s.off != true
            sl.backgroundColor = nil
        case let d as TernDate:
            d.set(s.it ?? "date", s.s ?? "", s.rg ?? "")
            d.isEnabled = s.off != true
        case let c as TernCheck:
            c.checked = s.on ?? false
            c.radio = s.it == "radio"
            c.tint = color(s.fg)
        case let sc as TernScroll:
            sc.clipsToBounds = true
            sc.content.frame = CGRect(x: 0, y: 0, width: s.cw ?? s.w, height: s.ch ?? s.h)
            sc.contentSize = sc.content.frame.size
            sc.overscroll = s.os ?? ""
            sc.bounceAsStyled()
        case let cw as TernColor:
            cw.padding = UIEdgeInsets(top: s.p[0], left: s.p[3], bottom: s.p[2], right: s.p[1])
            cw.set(s.s ?? "#000000")
            cw.isEnabled = s.off != true
            cw.setNeedsLayout()
        case let fb as TernFileButton:
            fb.label.font = host.font(s.f, s.z ?? 16)
            fb.label.text = s.s
            fb.label.frame = fb.bounds
            fb.accessibilityValue = s.s
            fb.isEnabled = s.off != true
        case let img as TernImage:
            img.load(s.u ?? "")
            img.fit(s.fit)
            img.clipsToBounds = true
            tappable(img, &img.tap, s.tap ?? false)
        case let w as TernWebView:
            w.set(src: s.u ?? "", doc: s.doc, flags: s.wf ?? 0, referrer: s.rp ?? "")
        case let b as TernBox:
            tappable(b, &b.tap, s.tap ?? false)
        default:
            break
        }
        if let sw = v as? TernSwitch {
            // A switch is its own size (51 by 31 points, larger since
            // iOS 26): centered in the box layout gave it.
            let size = sw.intrinsicContentSize
            sw.frame = CGRect(x: s.x + (s.w - size.width) / 2, y: s.y + (s.h - size.height) / 2, width: size.width, height: size.height)
        }
        // pointer-events: none, and back: a view from the pool, or one
        // that played an outro, may come with touches off; a label or a
        // shape never takes them.
        if let b = v as? TernBox {
            b.noHit = s.nh == true
            b.isUserInteractionEnabled = !b.isRect
        } else if !(v is TernLabel || v is TernShape) {
            v.isUserInteractionEnabled = s.nh != true
        }
        accessibility(v, s)
        gestures(v, s)
        pointer(v, s)
        // A tooltip needs a view that takes the pointer.
        if s.tt != nil, let b = v as? TernBox, s.nh != true { b.isUserInteractionEnabled = true }
    }

    private func tappable(_ v: UIView, _ tap: inout UITapGestureRecognizer?, _ on: Bool) {
        if on && tap == nil {
            let g = UITapGestureRecognizer(target: self, action: #selector(tapped(_:)))
            g.delegate = self
            v.addGestureRecognizer(g)
            tap = g
        }
        tap?.isEnabled = on
        if on { v.isUserInteractionEnabled = true }
    }

    /// edges draws borders whose sides differ as four sublayers.
    private func edges(_ v: UIView, _ spec: String?, _ size: CGSize) {
        let old = v.layer.sublayers?.compactMap { $0.name == "tern.edge" ? $0 as? CAShapeLayer : nil } ?? []
        v.layer.sublayers?.filter { $0.name == "tern.edge" && !($0 is CAShapeLayer) }.forEach { $0.removeFromSuperlayer() }
        guard let spec, !spec.isEmpty else {
            old.forEach { $0.removeFromSuperlayer() }
            return
        }
        let n = spec.split(separator: " ").compactMap { Double($0) }
        guard n.count == 20 else { return }
        var layers = old
        while layers.count < 4 {
            let l = CAShapeLayer()
            l.name = "tern.edge"
            v.layer.addSublayer(l)
            layers.append(l)
        }
        // A circle's sides are its quarters, as a browser draws them (a
        // spinner's ring with one side colored).
        let round = v.layer.cornerRadius >= min(size.width, size.height) / 2 - 0.5 && v.layer.cornerRadius > 0
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        for i in 0..<4 {
            let w = n[i * 5]
            let c = UIColor(red: n[i * 5 + 1], green: n[i * 5 + 2], blue: n[i * 5 + 3], alpha: n[i * 5 + 4])
            let l = layers[i]
            l.zPosition = 1000
            if round {
                let r = min(size.width, size.height) / 2
                let mid = -Double.pi / 2 + Double(i) * Double.pi / 2
                l.frame = CGRect(origin: .zero, size: size)
                l.backgroundColor = nil
                l.path = UIBezierPath(arcCenter: CGPoint(x: size.width / 2, y: size.height / 2), radius: max(0, r - w / 2),
                                      startAngle: mid - Double.pi / 4, endAngle: mid + Double.pi / 4, clockwise: true).cgPath
                l.fillColor = nil
                l.strokeColor = c.cgColor
                l.lineWidth = w
                continue
            }
            l.path = nil
            let r: CGRect
            switch i {
            case 0: r = CGRect(x: 0, y: 0, width: size.width, height: w)
            case 1: r = CGRect(x: size.width - w, y: 0, width: w, height: size.height)
            case 2: r = CGRect(x: 0, y: size.height - w, width: size.width, height: w)
            default: r = CGRect(x: 0, y: 0, width: w, height: size.height)
            }
            l.frame = r
            l.backgroundColor = c.cgColor
        }
        CATransaction.commit()
    }

    func color(_ c: [Double]) -> UIColor {
        UIColor(red: c[0], green: c[1], blue: c[2], alpha: c[3])
    }
}

/// DevListener hears from tern native dev, on another thread, that the
/// bundle changed.
final class DevListener: NSObject, TernnativeListenerProtocol {
    private let onChange: () -> Void
    init(_ onChange: @escaping () -> Void) { self.onChange = onChange }
    func changed() {
        DispatchQueue.main.async(execute: onChange)
    }
}

/// Waker hears from Go, on another thread, that timers fired or responses
/// came: the host then calls Tick.
final class Waker: NSObject, TernnativeWakerProtocol {
    private let onWake: () -> Void
    init(_ onWake: @escaping () -> Void) { self.onWake = onWake }
    func wake() { onWake() }
}

private extension UIScrollView {
    /// endOffset is the offset that shows the end of the content.
    var endOffset: CGFloat {
        max(-adjustedContentInset.top, contentSize.height + adjustedContentInset.bottom - bounds.height)
    }
}

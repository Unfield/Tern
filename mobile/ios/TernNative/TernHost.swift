import CoreText
import Ternnative  // the app's Go side, built by gomobile bind from its package ternnative
import UIKit

// Tern Native's iOS host (experimental): it shows a Tern Native app as
// UIKit views. The Go side (package mobile) lays the app out and sends
// patches; this applies them to a tree of views that mirrors the
// elements, and sends taps, text input and scrolling back. Go runs on the
// main thread, inside each call.
//
// An app's Xcode project compiles these files with the app's own gomobile
// framework, which must be named Ternnative: tern native build and tern
// native dev generate it (see docs/native.md). In the dev host, the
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
    public let sx, sy: Bool?
    public let cw, ch: Double?
    public let s: String?
    public let b: Double?
    public let f: String?
    public let z: Double?
    public let fg: [Double]
    public let p: [Double]
    public let ph: String?
    public let it: String?
    public let on: Bool?
    public let tap: Bool?
    public let a11y: String?
    public let hdr: Bool?
}

/// One change to the views (mobile.Patch).
public struct Patch: Decodable {
    public let op: String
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
}

/// What the host's views have in common: the Go key and node.
public protocol TernView: UIView {
    var key: String { get set }
    var node: Int { get set }
}

/// TernHostController shows a Tern Native app. Start it with props, the
/// JSON its root component gets.
open class TernHostController: UIViewController, UITextFieldDelegate, UIScrollViewDelegate {
    public let scroll = UIScrollView()
    public let page = UIView()
    public private(set) var views: [String: UIView] = [:]
    public var props = ""
    /// Called after the first patches are on screen.
    public var onStart: (() -> Void)?
    /// Logs a line: errors, and timings when verbose.
    public var log: (String) -> Void = { print("tern: \($0)") }
    public var verbose = false
    /// The dev server's URL in the dev host, nil in an app.
    public private(set) var devServer: String?

    private var fonts: [String: String] = [:]  // font key -> PostScript name
    private var fontCache: [FontKey: UIFont] = [:]
    private var started = false
    private let decoder = JSONDecoder()
    private var pool: [String: [UIView]] = [:]
    private var reported: [Int: CGPoint] = [:]
    private var applying = false

    open override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .systemBackground
        scroll.alwaysBounceVertical = true
        scroll.keyboardDismissMode = .interactive
        scroll.contentInsetAdjustmentBehavior = .never
        scroll.delegate = self
        scroll.addSubview(page)
        view.addSubview(scroll)
        NotificationCenter.default.addObserver(
            self, selector: #selector(keyboardChanged(_:)),
            name: UIResponder.keyboardWillChangeFrameNotification, object: nil)
    }

    open override func viewDidLayoutSubviews() {
        super.viewDidLayoutSubviews()
        let area = view.bounds.inset(by: view.safeAreaInsets)
        if scroll.frame != area {
            let resized = started && scroll.frame.size != area.size
            scroll.frame = area
            if resized {
                apply(TernnativeResize(Double(area.width), Double(area.height)))
            }
        }
        guard !started, area.width > 0 else { return }
        started = true
        start(area.size)
    }

    private func start(_ size: CGSize) {
        var err: NSError?
        TernnativeSetFonts(SystemFonts.shared, &err)
        if let err { log("system font: \(err.localizedDescription)") }
        startDev()
        let t = CACurrentMediaTime()
        let json = TernnativeStart(Double(size.width), Double(size.height), props, &err)
        if let err {
            fail(devServer == nil ? "The app couldn't start" : "The app couldn't start in the dev host", err.localizedDescription)
            return
        }
        registerFonts()
        apply(json)
        TernnativeShown((CACurrentMediaTime() - t) * 1000)
        onStart?()
    }

    // MARK: Dev host

    /// startDev connects the dev host to tern native dev: the URL comes
    /// from the launch argument -TernDevURL, which tern native dev passes,
    /// or from TernDevURL in Info.plist.
    private func startDev() {
        guard TernnativeIsDevHost() else { return }
        let url = UserDefaults.standard.string(forKey: "TernDevURL")
            ?? Bundle.main.object(forInfoDictionaryKey: "TernDevURL") as? String ?? ""
        devServer = url
        TernnativeConfigure(url)
        TernnativeWatch(DevListener { [weak self] in self?.reload() })
    }

    /// reload loads the bundle from tern native dev again, after a change.
    public func reload() {
        var err: NSError?
        let t = CACurrentMediaTime()
        let json = TernnativeReload(&err)
        if let err {
            fail("Build or start failed", err.localizedDescription)
            return
        }
        hideError()
        registerFonts()
        let n = apply(json)
        TernnativeShown((CACurrentMediaTime() - t) * 1000)
        if verbose { log("reloaded: \(n) patches") }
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
            guard let data = TernnativeFontData(i), let provider = CGDataProvider(data: data as CFData),
                let font = CGFont(provider)
            else { continue }
            var err: Unmanaged<CFError>?
            CTFontManagerRegisterGraphicsFont(font, &err)
            if let name = font.postScriptName as String? {
                fonts[TernnativeFontKey(i)] = name
            }
        }
    }

    // MARK: Events

    /// send dispatches an event to a node in Go and applies the patches.
    @discardableResult
    public func send(_ node: Int, _ type: String, _ detail: [String: Any]? = nil) -> (go: Double, apply: Double, patches: Int) {
        var json = ""
        if let detail, let d = try? JSONSerialization.data(withJSONObject: detail) {
            json = String(decoding: d, as: UTF8.self)
        }
        let t0 = CACurrentMediaTime()
        var err: NSError?
        let out = TernnativeEvent(node, type, json, &err)
        let t1 = CACurrentMediaTime()
        if let err {
            if devServer != nil {
                fail("Error in \(type) handler", err.localizedDescription)
            } else {
                log("event \(type) #\(node): \(err.localizedDescription)")
            }
            return (0, 0, 0)
        }
        let n = apply(out)
        let t2 = CACurrentMediaTime()
        if verbose {
            log(String(format: "event %@ #%d: go %.2f ms, apply %.2f ms, %d patches; go %@", type, node, (t1 - t0) * 1000, (t2 - t1) * 1000, n, TernnativeStats()))
        }
        return (t1 - t0, t2 - t1, n)
    }

    @objc private func tapped(_ sender: UITapGestureRecognizer) {
        if let v = sender.view as? TernView { send(v.node, "click") }
    }

    @objc private func pressed(_ sender: TernButton) {
        send(sender.node, "click")
    }

    @objc private func toggled(_ sender: TernCheck) {
        sender.checked.toggle()
        send(sender.node, "change", ["checked": sender.checked])
        send(sender.node, "click")
    }

    @objc private func edited(_ sender: TernField) {
        // Wait for a composition (IME, marked text) to end.
        guard sender.markedTextRange == nil else { return }
        send(sender.node, "input", ["value": sender.text ?? ""])
    }

    public func textFieldShouldReturn(_ field: UITextField) -> Bool {
        if let f = field as? TernField { send(f.node, "keydown", ["key": "Enter"]) }
        return false
    }

    /// Scrolling tells Go when a scroll view has moved far enough that
    /// other rows come into view.
    public func scrollViewDidScroll(_ sv: UIScrollView) {
        guard !applying else { return }
        let node = (sv as? TernScroll)?.node ?? 0
        let o = sv.contentOffset
        let last = reported[node] ?? .zero
        let step = max(40, min(sv.bounds.height, sv.bounds.width) / 4)
        if abs(o.y - last.y) >= step || abs(o.x - last.x) >= step {
            reportScroll(node, o)
        }
    }

    public func scrollViewDidEndDecelerating(_ sv: UIScrollView) {
        reportScroll((sv as? TernScroll)?.node ?? 0, sv.contentOffset)
    }

    public func scrollViewDidEndDragging(_ sv: UIScrollView, willDecelerate: Bool) {
        if !willDecelerate { reportScroll((sv as? TernScroll)?.node ?? 0, sv.contentOffset) }
    }

    public func reportScroll(_ node: Int, _ o: CGPoint) {
        reported[node] = o
        apply(TernnativeScroll(node, Double(o.x), Double(o.y)))
    }

    @objc private func keyboardChanged(_ note: Notification) {
        guard let end = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
        let local = scroll.convert(end, from: nil)
        let overlap = max(0, scroll.bounds.maxY - local.minY)
        scroll.contentInset.bottom = overlap
        scroll.verticalScrollIndicatorInsets.bottom = overlap
    }

    // MARK: Patches

    /// apply applies a JSON list of patches and returns how many there were.
    @discardableResult
    public func apply(_ json: String) -> Int {
        guard json != "[]" else { return 0 }
        guard let patches = try? decoder.decode([Patch].self, from: Data(json.utf8)) else {
            log("bad patches: \(json.prefix(200))")
            return 0
        }
        applying = true
        defer { applying = false }
        for p in patches {
            switch p.op {
            case "page":
                page.frame = CGRect(x: 0, y: 0, width: p.w ?? 0, height: p.h ?? 0)
                scroll.contentSize = page.frame.size
                if let bg = p.bg, bg[3] > 0 {
                    scroll.backgroundColor = color(bg)
                    view.backgroundColor = color(bg)
                }
            case "reset":
                // A reload: the new app's views replace all of these. The
                // page keeps its offset.
                for v in page.subviews { v.removeFromSuperview() }
                views.removeAll()
                reported.removeAll()
            case "offset":
                if let k = p.k, let sv = views[k] as? TernScroll {
                    sv.contentOffset = CGPoint(x: p.dx ?? 0, y: p.dy ?? 0)
                    reported[sv.node] = sv.contentOffset
                }
            case "del":
                if let k = p.k, let v = views[k] {
                    v.removeFromSuperview()
                    drop(v)
                }
            case "add":
                guard let k = p.k, let spec = p.v else { continue }
                if let old = views[k] {
                    old.removeFromSuperview()
                    drop(old)
                }
                let v = make(spec.t)
                (v as? TernView)?.key = k
                configure(v, spec)
                insert(v, into: p.p ?? "", after: p.after)
                views[k] = v
            case "set":
                guard let k = p.k, let spec = p.v, let v = views[k] else { continue }
                if kind(of: v) == spec.t {
                    configure(v, spec)
                    continue
                }
                // Another kind: a new view in its place, with its children.
                let nv = make(spec.t)
                (nv as? TernView)?.key = k
                configure(nv, spec)
                for c in container(v).subviews { container(nv).addSubview(c) }
                v.superview?.insertSubview(nv, aboveSubview: v)
                v.removeFromSuperview()
                views[k] = nv
            case "move":
                guard let k = p.k, let v = views[k] else { continue }
                v.removeFromSuperview()
                insert(v, into: p.p ?? "", after: p.after)
            case "shift":
                guard let pk = p.p, let from = p.from.flatMap({ views[$0] }), let to = p.to.flatMap({ views[$0] }) else { continue }
                let parent = container(of: pk)
                let subs = parent.subviews
                guard let i = subs.firstIndex(of: from), let j = subs.firstIndex(of: to), i <= j else { continue }
                let dx = CGFloat(p.dx ?? 0), dy = CGFloat(p.dy ?? 0)
                for v in subs[i...j] { v.frame = v.frame.offsetBy(dx: dx, dy: dy) }
            default:
                break
            }
        }
        return patches.count
    }

    private func container(of key: String) -> UIView {
        if key.isEmpty { return page }
        return views[key].map(container) ?? page
    }

    private func container(_ v: UIView) -> UIView { (v as? TernScroll)?.content ?? v }

    private func insert(_ v: UIView, into parentKey: String, after: String?) {
        let parent = container(of: parentKey)
        if let after, !after.isEmpty, let below = views[after], below.superview === parent {
            parent.insertSubview(v, aboveSubview: below)
        } else {
            parent.insertSubview(v, at: 0)
        }
    }

    /// drop forgets a removed view and its subtree, and keeps views for reuse.
    private func drop(_ v: UIView) {
        for c in container(v).subviews where c is TernView {
            drop(c)
            c.removeFromSuperview()
        }
        if let tv = v as? TernView {
            if views[tv.key] === v { views[tv.key] = nil }
        }
        let k = kind(of: v)
        if k == "text" || k == "box" || k == "rect", pool[k, default: []].count < 300 {
            v.removeFromSuperview()
            pool[k, default: []].append(v)
        }
    }

    private func kind(of v: UIView) -> String {
        switch v {
        case let b as TernBox: return b.isRect ? "rect" : "box"
        case is TernScroll: return "scroll"
        case is TernButton: return "button"
        case is TernField: return "input"
        case is TernCheck: return "check"
        case is TernLabel: return "text"
        default: return ""
        }
    }

    private func make(_ kind: String) -> UIView {
        if let v = pool[kind]?.popLast() { return v }
        switch kind {
        case "button":
            let b = TernButton()
            b.addTarget(self, action: #selector(pressed(_:)), for: .touchUpInside)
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
        case "text":
            return TernLabel()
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
        if let l = v as? TernLabel {
            let font = self.font(s.f, s.z ?? 16)
            if l.font != font { l.font = font }
            if l.text != s.s { l.text = s.s }
            l.textColor = color(s.c)
            // UIKit puts a label's baseline at ascender below its top.
            let base = s.y + (s.b ?? s.h)
            l.frame = CGRect(x: s.x, y: base - font.ascender, width: s.w + 2, height: font.lineHeight)
            return
        }
        let frame = CGRect(x: s.x, y: s.y, width: s.w, height: s.h)
        if v.frame != frame { v.frame = frame }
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
        v.alpha = 1 - (s.fd ?? 0)
        v.isHidden = s.hd ?? false
        v.clipsToBounds = s.cl ?? false
        switch v {
        case let b as TernButton:
            b.accessibilityLabel = s.a11y
        case let f as TernField:
            f.font = font(s.f, s.z ?? 16)
            f.textColor = color(s.fg)
            f.placeholder = s.ph
            f.padding = UIEdgeInsets(top: s.p[0], left: s.p[3], bottom: s.p[2], right: s.p[1])
            f.keyboardType = s.it == "number" ? .decimalPad : s.it == "email" ? .emailAddress : .default
            f.isSecureTextEntry = s.it == "password"
            // Only a value Go changed: what the user types is already
            // there, and setting it again would move the caret.
            let value = s.s ?? ""
            if f.text != value && f.markedTextRange == nil { f.text = value }
        case let c as TernCheck:
            c.checked = s.on ?? false
            c.radio = s.it == "radio"
            c.tint = color(s.fg)
        case let sc as TernScroll:
            sc.clipsToBounds = true
            sc.content.frame = CGRect(x: 0, y: 0, width: s.cw ?? s.w, height: s.ch ?? s.h)
            sc.contentSize = sc.content.frame.size
            sc.alwaysBounceVertical = s.sy ?? false
            sc.alwaysBounceHorizontal = s.sx ?? false
        case let b as TernBox:
            let tap = s.tap ?? false
            if tap && b.tap == nil {
                let g = UITapGestureRecognizer(target: self, action: #selector(tapped(_:)))
                b.addGestureRecognizer(g)
                b.tap = g
            }
            b.tap?.isEnabled = tap
            b.isUserInteractionEnabled = !b.isRect
            b.accessibilityTraits = s.hdr == true ? .header : []
        default:
            break
        }
    }

    /// edges draws borders whose sides differ as four sublayers.
    private func edges(_ v: UIView, _ spec: String?, _ size: CGSize) {
        let old = v.layer.sublayers?.filter { $0.name == "tern.edge" } ?? []
        guard let spec, !spec.isEmpty else {
            old.forEach { $0.removeFromSuperlayer() }
            return
        }
        let n = spec.split(separator: " ").compactMap { Double($0) }
        guard n.count == 20 else { return }
        var layers = old
        while layers.count < 4 {
            let l = CALayer()
            l.name = "tern.edge"
            v.layer.addSublayer(l)
            layers.append(l)
        }
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        for i in 0..<4 {
            let w = n[i * 5]
            let c = UIColor(red: n[i * 5 + 1], green: n[i * 5 + 2], blue: n[i * 5 + 3], alpha: n[i * 5 + 4])
            let r: CGRect
            switch i {
            case 0: r = CGRect(x: 0, y: 0, width: size.width, height: w)
            case 1: r = CGRect(x: size.width - w, y: 0, width: w, height: size.height)
            case 2: r = CGRect(x: 0, y: size.height - w, width: size.width, height: w)
            default: r = CGRect(x: 0, y: 0, width: w, height: size.height)
            }
            layers[i].frame = r
            layers[i].backgroundColor = c.cgColor
            layers[i].zPosition = 1000
        }
        CATransaction.commit()
    }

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

    private func color(_ c: [Double]) -> UIColor {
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

/// A box: background, border, radius; tappable if the element listens.
public final class TernBox: UIView, TernView {
    public var key = ""
    public var node = 0
    var isRect = false
    var tap: UITapGestureRecognizer?
}

/// A scroll view; its children are in content.
public final class TernScroll: UIScrollView, TernView {
    public var key = ""
    public var node = 0
    public let content = UIView()
    override init(frame: CGRect) {
        super.init(frame: frame)
        addSubview(content)
        contentInsetAdjustmentBehavior = .never
    }
    required init?(coder: NSCoder) { fatalError() }
}

/// A <button>; its label is a child.
public final class TernButton: UIControl, TernView {
    public var key = ""
    public var node = 0
    override init(frame: CGRect) {
        super.init(frame: frame)
        isAccessibilityElement = true
        accessibilityTraits = .button
    }
    required init?(coder: NSCoder) { fatalError() }
    public override var isHighlighted: Bool {
        didSet { alpha = isHighlighted ? 0.6 : 1 }
    }
}

/// A checkbox or radio button.
public final class TernCheck: UIControl, TernView {
    public var key = ""
    public var node = 0
    var checked = false { didSet { if checked != oldValue { setNeedsDisplay(); accessibilityValue = checked ? "1" : "0" } } }
    var radio = false
    var tint = UIColor.systemBlue
    override init(frame: CGRect) {
        super.init(frame: frame)
        isOpaque = false
        isAccessibilityElement = true
        accessibilityTraits = .button
        contentMode = .redraw
    }
    required init?(coder: NSCoder) { fatalError() }
    public override func draw(_ rect: CGRect) {
        let r = bounds.insetBy(dx: 1, dy: 1)
        let shape = radio ? UIBezierPath(ovalIn: r) : UIBezierPath(roundedRect: r, cornerRadius: r.width * 0.22)
        if checked {
            UIColor.systemBlue.setFill()
            shape.fill()
            let mark = UIBezierPath()
            mark.move(to: CGPoint(x: r.minX + r.width * 0.25, y: r.midY))
            mark.addLine(to: CGPoint(x: r.minX + r.width * 0.43, y: r.minY + r.height * 0.7))
            mark.addLine(to: CGPoint(x: r.minX + r.width * 0.76, y: r.minY + r.height * 0.3))
            mark.lineWidth = max(1.5, r.width * 0.12)
            mark.lineCapStyle = .round
            mark.lineJoinStyle = .round
            UIColor.white.setStroke()
            mark.stroke()
        } else {
            UIColor.systemBackground.setFill()
            shape.fill()
            UIColor.systemGray.setStroke()
            shape.lineWidth = 1.5
            shape.stroke()
        }
    }
    // A finger is bigger than a checkbox.
    public override func point(inside p: CGPoint, with event: UIEvent?) -> Bool {
        bounds.insetBy(dx: min(0, bounds.width - 44) / 2, dy: min(0, bounds.height - 44) / 2).contains(p)
    }
}

/// An <input> or <textarea>: a native text field, padded as the CSS says.
public final class TernField: UITextField, TernView {
    public var key = ""
    public var node = 0
    var padding = UIEdgeInsets.zero
    public override func textRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
    public override func editingRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
    public override func placeholderRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
}

/// A run of text.
public final class TernLabel: UILabel, TernView {
    public var key = ""
    public var node = 0
    override init(frame: CGRect) {
        super.init(frame: frame)
        lineBreakMode = .byClipping
        isUserInteractionEnabled = false
    }
    required init?(coder: NSCoder) { fatalError() }
}

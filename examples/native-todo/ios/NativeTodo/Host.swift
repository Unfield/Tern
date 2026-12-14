import CoreText
import Ternnative  // the Go side (../../mobile), built by gomobile into Ternnative.xcframework
import UIKit

/// One view as Go describes it (core.View).
struct ViewSpec: Decodable {
    let t: String
    let n: Int?
    let x, y, w, h: Double
    let b: Double?
    let c: [Double]
    let r: Double?
    let bw: Double?
    let bc: [Double]
    let s: String?
    let f: String?
    let z: Double?
    let fg: [Double]
    let p: [Double]
    let ph: String?
    let tap: Bool?
    let a11y: String?
}

/// One change to the views (core.Patch).
struct Patch: Decodable {
    let op: String
    let k: String?
    let after: String?
    let v: ViewSpec?
    let h: Double?
    let bg: [Double]?
}

/// HostViewController shows the Svelte app as UIKit views: it starts the
/// Go side, applies its patches to a flat set of views in a scroll view,
/// and sends taps and text input back as events. Go runs on the main
/// thread, inside each call.
final class HostViewController: UIViewController, UITextFieldDelegate {
    let scroll = UIScrollView()
    let content = UIView()
    private(set) var views: [String: UIView] = [:]
    private var kinds: [String: String] = [:]
    private var fonts: [String: String] = [:]  // font key -> PostScript name
    private var started = false
    private let decoder = JSONDecoder()

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .systemBackground
        scroll.frame = view.bounds
        scroll.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        scroll.alwaysBounceVertical = true
        scroll.keyboardDismissMode = .interactive
        scroll.addSubview(content)
        view.addSubview(scroll)
        NotificationCenter.default.addObserver(
            self, selector: #selector(keyboardChanged(_:)),
            name: UIResponder.keyboardWillChangeFrameNotification, object: nil)
    }

    override func viewDidLayoutSubviews() {
        super.viewDidLayoutSubviews()
        guard !started else { return }
        started = true
        start()
    }

    private func start() {
        Metrics.mark("start Go")
        let todos = Metrics.argument("-todos").flatMap(Int.init) ?? (Metrics.bench ? 500 : 3)
        let t0 = CACurrentMediaTime()
        var err: NSError?
        let json = TernnativeStart(Double(view.bounds.width), todos, &err)
        if let err {
            fail("The app couldn't start: \(err.localizedDescription)")
            return
        }
        let t1 = CACurrentMediaTime()
        registerFonts()
        let n = apply(json)
        view.layoutIfNeeded()
        let t2 = CACurrentMediaTime()
        Metrics.log(
            "mount: \(todos) todos, go \(Metrics.ms(t1 - t0)) ms, apply \(Metrics.ms(t2 - t1)) ms, \(n) patches, \(views.count) views; go \(TernnativeStats())"
        )
        Metrics.mark("patches applied")
        Metrics.firstFrame {
            if Metrics.bench { Bench(host: self).run() }
            if ProcessInfo.processInfo.arguments.contains("-demo") { Demo(host: self).run() }
        }
    }

    private func fail(_ message: String) {
        let label = UILabel(frame: view.bounds.insetBy(dx: 20, dy: 80))
        label.numberOfLines = 0
        label.text = message
        view.addSubview(label)
    }

    /// registerFonts makes the faces Go measured text with available to UIKit,
    /// so that text is as wide here as in the layout.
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
    func send(_ node: Int, _ type: String, _ detail: [String: String]? = nil) -> (go: Double, apply: Double, patches: Int) {
        var json = ""
        if let detail, let d = try? JSONSerialization.data(withJSONObject: detail) {
            json = String(decoding: d, as: UTF8.self)
        }
        let t0 = CACurrentMediaTime()
        var err: NSError?
        let out = TernnativeEvent(node, type, json, &err)
        let t1 = CACurrentMediaTime()
        if let err {
            Metrics.log("event \(type) #\(node): \(err.localizedDescription)")
            return (0, 0, 0)
        }
        let n = apply(out)
        view.layoutIfNeeded()
        let t2 = CACurrentMediaTime()
        if !Metrics.quiet {
            Metrics.log(
                "event \(type) #\(node): go \(Metrics.ms(t1 - t0)) ms, apply \(Metrics.ms(t2 - t1)) ms, \(n) patches; go \(TernnativeStats())"
            )
        }
        return (t1 - t0, t2 - t1, n)
    }

    @objc private func tapped(_ sender: UITapGestureRecognizer) {
        if let v = sender.view as? NodeView { send(v.node, "click") }
    }

    @objc private func pressed(_ sender: NodeButton) {
        send(sender.node, "click")
    }

    @objc private func edited(_ sender: NodeField) {
        // Wait for a composition (IME, marked text) to end.
        guard sender.markedTextRange == nil else { return }
        send(sender.node, "input", ["value": sender.text ?? ""])
    }

    func textFieldShouldReturn(_ field: UITextField) -> Bool {
        if let f = field as? NodeField { send(f.node, "keydown", ["key": "Enter"]) }
        return false
    }

    @objc private func keyboardChanged(_ note: Notification) {
        guard let end = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
        let local = view.convert(end, from: nil)
        let overlap = max(0, view.bounds.maxY - local.minY - view.safeAreaInsets.bottom)
        scroll.contentInset.bottom = overlap
        scroll.verticalScrollIndicatorInsets.bottom = overlap
    }

    // MARK: Patches

    /// apply applies a JSON list of patches and returns how many there were.
    @discardableResult
    func apply(_ json: String) -> Int {
        guard let patches = try? decoder.decode([Patch].self, from: Data(json.utf8)) else {
            Metrics.log("bad patches: \(json.prefix(200))")
            return 0
        }
        for p in patches {
            switch p.op {
            case "page":
                let h = p.h ?? 0
                content.frame = CGRect(x: 0, y: 0, width: view.bounds.width, height: h)
                scroll.contentSize = content.frame.size
                if let bg = p.bg, bg[3] > 0 {
                    scroll.backgroundColor = color(bg)
                    view.backgroundColor = color(bg)
                }
            case "del":
                if let k = p.k, let v = views.removeValue(forKey: k) {
                    v.removeFromSuperview()
                    kinds[k] = nil
                }
            case "add", "set":
                guard let k = p.k, let spec = p.v else { continue }
                if let v = views[k], kinds[k] == spec.t {
                    configure(v, spec)
                    continue
                }
                views.removeValue(forKey: k)?.removeFromSuperview()
                let v = make(spec.t)
                configure(v, spec)
                if let after = p.after, let below = views[after] {
                    content.insertSubview(v, aboveSubview: below)
                } else {
                    content.insertSubview(v, at: 0)
                }
                views[k] = v
                kinds[k] = spec.t
            default:
                break
            }
        }
        return patches.count
    }

    private func make(_ kind: String) -> UIView {
        switch kind {
        case "button":
            let b = NodeButton()
            b.addTarget(self, action: #selector(pressed(_:)), for: .touchUpInside)
            return b
        case "input":
            let f = NodeField()
            f.delegate = self
            f.autocorrectionType = .default
            f.returnKeyType = .done
            f.addTarget(self, action: #selector(edited(_:)), for: .editingChanged)
            return f
        case "text":
            let l = UILabel()
            l.lineBreakMode = .byClipping
            l.isUserInteractionEnabled = false
            return l
        default:
            return NodeView()
        }
    }

    private func configure(_ v: UIView, _ s: ViewSpec) {
        if let l = v as? UILabel {
            let font = self.font(s.f, s.z ?? 16)
            if l.font != font { l.font = font }
            if l.text != s.s { l.text = s.s }
            l.textColor = color(s.c)
            let base = s.b ?? (s.y + s.h)
            // UIKit puts a label's baseline at ascender below its top.
            l.frame = CGRect(x: s.x, y: base - font.ascender, width: s.w + 2, height: font.lineHeight)
            return
        }
        v.frame = CGRect(x: s.x, y: s.y, width: s.w, height: s.h)
        v.backgroundColor = s.c[3] > 0 ? color(s.c) : .clear
        let r = min(s.r ?? 0, min(s.w, s.h) / 2)
        v.layer.cornerRadius = r
        v.layer.borderWidth = s.bw ?? 0
        v.layer.borderColor = (s.bw ?? 0) > 0 ? color(s.bc).cgColor : nil
        switch v {
        case let b as NodeButton:
            b.node = s.n ?? 0
            b.accessibilityLabel = s.a11y
        case let f as NodeField:
            f.node = s.n ?? 0
            f.font = font(s.f, s.z ?? 16)
            f.textColor = color(s.fg)
            f.placeholder = s.ph
            f.padding = UIEdgeInsets(top: s.p[0], left: s.p[3], bottom: s.p[2], right: s.p[1])
            // Only a value Go changed: what the user types is already there,
            // and setting it again would move the caret.
            let value = s.s ?? ""
            if f.text != value && f.markedTextRange == nil { f.text = value }
        case let n as NodeView:
            n.node = s.n ?? 0
            let tap = s.tap ?? false
            if tap && n.gestureRecognizers?.isEmpty ?? true {
                n.addGestureRecognizer(UITapGestureRecognizer(target: self, action: #selector(tapped(_:))))
            }
            n.isUserInteractionEnabled = tap
        default:
            break
        }
    }

    private func font(_ key: String?, _ size: Double) -> UIFont {
        if let key, let name = fonts[key], let f = UIFont(name: name, size: size) { return f }
        return .systemFont(ofSize: size)
    }

    private func color(_ c: [Double]) -> UIColor {
        UIColor(red: c[0], green: c[1], blue: c[2], alpha: c[3])
    }
}

/// A box: background, border, radius; tappable if the element listens.
final class NodeView: UIView {
    var node = 0
}

/// A <button>.
final class NodeButton: UIControl {
    var node = 0
    override init(frame: CGRect) {
        super.init(frame: frame)
        isAccessibilityElement = true
        accessibilityTraits = .button
    }
    required init?(coder: NSCoder) { fatalError() }
    override var isHighlighted: Bool {
        didSet { alpha = isHighlighted ? 0.6 : 1 }
    }
}

/// An <input>: a native text field, padded as the CSS says.
final class NodeField: UITextField {
    var node = 0
    var padding = UIEdgeInsets.zero
    override func textRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
    override func editingRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
    override func placeholderRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
}

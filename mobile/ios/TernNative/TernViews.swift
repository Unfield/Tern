import Foundation
import Ternnative
import ImageIO
import UIKit

// The views Tern Native's host makes (experimental): one class per kind
// of mobile.View.

/// What the host's views have in common: the Go key and node.
public protocol TernView: UIView {
    var key: String { get set }
    var node: Int { get set }
}

/// A box: background, border, radius; tappable if the element listens.
public final class TernBox: UIView, TernView {
    public var key = ""
    public var node = 0
    var isRect = false
    /// pointer-events: none: touches pass through the box to what is
    /// below it; a child with pointer-events: auto still takes them.
    var noHit = false
    var tap: UITapGestureRecognizer?
    // Gestures (TernGestures.swift): swipe actions, the context menu (or
    // a long press) and its items, and a drag.
    var swipe: TernSwipe?
    var menu: UIContextMenuInteraction?
    var menuSpec = ""
    var press = false
    var drag: UIPanGestureRecognizer?
    // Reorder mode (TernReorder.swift): the grip of a row of a list in
    // reorder mode, and its VoiceOver moves (move, label).
    var grip: TernGrip?
    var moves: [(String, String)] = []
    // Accessibility (TernAccessibility.swift): what VoiceOver's actions
    // do. activates: a double tap clicks it; adjustable: swiping up and
    // down presses the arrow keys (vertical: up and down).
    weak var screen: TernScreen?
    var activates = false
    var adjustable = false
    var vertical = false

    public override func accessibilityActivate() -> Bool {
        screen?.axAction(self, "activate") ?? false
    }

    public override func accessibilityIncrement() {
        if adjustable { _ = screen?.axAction(self, "increment") }
    }

    public override func accessibilityDecrement() {
        if adjustable { _ = screen?.axAction(self, "decrement") }
    }

    /// Children may lie outside the box (position: absolute, such as a
    /// dropdown below a field): unless it clips, they get touches there.
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        if let g = grip, !isHidden, alpha > 0.01, self.point(inside: point, with: event) {
            // A row in reorder mode: its grip drags it, the rest takes
            // touches from its content (a scroll still scrolls).
            return g.frame.contains(point) ? g : self
        }
        if let v = super.hitTest(point, with: event) { return noHit && v === self ? nil : v }
        guard !clipsToBounds, !isHidden, isUserInteractionEnabled, alpha > 0.01 else { return nil }
        for s in subviews.reversed() {
            if let v = s.hitTest(convert(point, to: s), with: event) { return v }
        }
        return nil
    }
}

/// A scroll view; its children are in content.
public final class TernScroll: UIScrollView, TernView {
    public var key = ""
    public var node = 0
    /// The node a pull to refresh fires on (0: no refresh control).
    var refreshNode = 0
    /// overscroll-behavior on the block axis: "", contain or none.
    var overscroll = ""
    /// The frame layout gave it, before it reaches under the bars.
    var styled: CGRect = .null
    /// How far it reaches under the navigation bar and below the page
    /// (the home indicator's area, a tab bar): its content inset.
    var edges: UIEdgeInsets = .zero

    /// bounceAsStyled bounces only when the content is larger than the
    /// view, as a browser's overflow: auto box scrolls only then, or with
    /// pull to refresh; overscroll-behavior: none never bounces.
    func bounceAsStyled() {
        bounces = overscroll != "none" || refreshNode != 0
        alwaysBounceVertical = refreshNode != 0
        alwaysBounceHorizontal = false
    }
    public let content = UIView()

    /// A pan that starts on a row's grip (reorder mode) is the row's drag.
    public override func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        if g === panGestureRecognizer, startsOnGrip(self, g) { return false }
        return super.gestureRecognizerShouldBegin(g)
    }

    override init(frame: CGRect) {
        super.init(frame: frame)
        addSubview(content)
        contentInsetAdjustmentBehavior = .never
        // A drag down closes the keyboard, following the finger, as the
        // page's own scroll view does: a scroll container that fills the
        // page (a chat's messages) takes the drags the page used to.
        keyboardDismissMode = .interactive
    }
    required init?(coder: NSCoder) { fatalError() }
}

/// The page's scroll view. A pull down that starts in a scroll view with
/// pull to refresh, scrolled to its top, is left to that one: UIKit would
/// give it to the page, which bounces too.
final class TernPageScroll: UIScrollView {
    override func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        if g === panGestureRecognizer, startsOnGrip(self, g) { return false }
        if g === panGestureRecognizer, panGestureRecognizer.velocity(in: self).y > 0 {
            var v = hitTest(g.location(in: self), with: nil)
            while let c = v, c !== self {
                if let sc = c as? TernScroll, sc.refreshNode != 0 {
                    if sc.contentOffset.y <= -sc.adjustedContentInset.top + 0.5 { return false }
                    break
                }
                v = c.superview
            }
        }
        return super.gestureRecognizerShouldBegin(g)
    }
}

/// startsOnGrip reports whether g's touch began on a row's reorder grip
/// in sv.
func startsOnGrip(_ sv: UIScrollView, _ g: UIGestureRecognizer) -> Bool {
    sv.hitTest(g.location(in: sv), with: nil) is TernGrip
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
    /// The alpha the CSS gives it (opacity); a press dims it from there.
    var base: CGFloat = 1 { didSet { alpha = isHighlighted ? base * 0.6 : base } }
    /// Told when a finger goes down on it or up, for CSS's :active.
    var onPress: ((Bool) -> Void)?
    public override var isHighlighted: Bool {
        didSet {
            alpha = isHighlighted ? base * 0.6 : base
            if isHighlighted != oldValue { onPress?(isHighlighted) }
        }
    }
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        controlHit(self, super.hitTest(point, with: event) ?? transparentHit(self, point, event))
    }
}

/// controlHit is hitTest for a control whose content has views of its
/// own, such as a <button> with display: flex and a <span> or an icon in
/// it: a touch on a descendant that takes no touches itself goes to the
/// control, as a click on a button's child clicks the button in a
/// browser. UIControl tracks only touches that hit it, so a box inside it
/// (whose user interaction is on) used to swallow the tap. A descendant
/// with a gesture of its own (a click or another listener), a control or
/// a scroll view keeps the touch: its event bubbles to the button in Go.
func controlHit(_ control: UIView, _ hit: UIView?) -> UIView? {
    guard let hit, hit !== control else { return hit }
    var v: UIView? = hit
    while let c = v, c !== control {
        if c is UIControl || c is UIScrollView || c is UITextView || (c.gestureRecognizers?.contains { $0.isEnabled } ?? false) {
            return hit
        }
        v = c.superview
    }
    return control
}

/// transparentHit is hitTest for a control styled opacity: 0, such as a
/// file input laid over a drop zone or a checkbox under a drawn one: it is
/// invisible, as in a browser, and still takes taps, which UIKit gives no
/// view under 0.01 alpha.
func transparentHit(_ v: UIView, _ point: CGPoint, _ event: UIEvent?) -> UIView? {
    guard v.alpha < 0.01, !v.isHidden, v.isUserInteractionEnabled, v.point(inside: point, with: event) else { return nil }
    return v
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
            tintColor.setFill()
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
    public override func tintColorDidChange() {
        super.tintColorDidChange()
        setNeedsDisplay()
    }
    // A finger is bigger than a checkbox.
    public override func point(inside p: CGPoint, with event: UIEvent?) -> Bool {
        bounds.insetBy(dx: min(0, bounds.width - 44) / 2, dy: min(0, bounds.height - 44) / 2).contains(p)
    }
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        super.hitTest(point, with: event) ?? transparentHit(self, point, event)
    }
}

/// An <input> or <textarea>: a native text field, padded as the CSS says.
public final class TernField: UITextField, TernView {
    public var key = ""
    public var node = 0
    var padding = UIEdgeInsets.zero
    /// readonly: it shows its text and takes no editing.
    var readOnly = false
    /// opacity: 0 over drawn boxes, as InputOTP's: it still takes taps.
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        super.hitTest(point, with: event) ?? transparentHit(self, point, event)
    }
    public override func textRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
    public override func editingRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
    public override func placeholderRect(forBounds bounds: CGRect) -> CGRect { bounds.inset(by: padding) }
}

/// A run of text.
public final class TernLabel: UILabel, TernView {
    public var key = ""
    public var node = 0
    /// The letter-spacing its text has (kern), 0 for none.
    var kern: CGFloat = 0
    override init(frame: CGRect) {
        super.init(frame: frame)
        lineBreakMode = .byClipping
        isUserInteractionEnabled = false
    }
    required init?(coder: NSCoder) { fatalError() }
    /// Its text: UIKit on a Mac (Mac Catalyst) reads a label's text as
    /// nothing when it has attributed text.
    public override var accessibilityLabel: String? {
        get {
            if let l = super.accessibilityLabel, !l.isEmpty { return l }
            return attributedText?.string ?? text
        }
        set { super.accessibilityLabel = newValue }
    }
}

/// A shape of an inline <svg>, drawn by its CAShapeLayer.
public final class TernShape: UIView, TernView {
    public var key = ""
    public var node = 0
    private var d = ""
    public override class var layerClass: AnyClass { CAShapeLayer.self }
    var shape: CAShapeLayer { layer as! CAShapeLayer }

    override init(frame: CGRect) {
        super.init(frame: frame)
        isUserInteractionEnabled = false
        isOpaque = false
    }
    required init?(coder: NSCoder) { fatalError() }

    /// set draws path data of absolute M, L, C and Z commands, with fill,
    /// stroke and style ("cap join rule", "" parts the defaults).
    func set(_ path: String, fill: UIColor?, stroke: UIColor?, width: Double, style: String?) {
        if path != d {
            d = path
            shape.path = TernShape.parse(path)
        }
        shape.fillColor = fill?.cgColor
        shape.strokeColor = stroke?.cgColor
        shape.lineWidth = width
        let parts = (style ?? "").split(separator: " ", omittingEmptySubsequences: false).map(String.init)
        let part = { (i: Int) in i < parts.count ? parts[i] : "" }
        switch part(0) {
        case "round": shape.lineCap = .round
        case "square": shape.lineCap = .square
        default: shape.lineCap = .butt
        }
        switch part(1) {
        case "round": shape.lineJoin = .round
        case "bevel": shape.lineJoin = .bevel
        default: shape.lineJoin = .miter
        }
        shape.fillRule = part(2) == "evenodd" ? .evenOdd : .nonZero
    }

    /// maskGradient clips an SVG gradient fill (TernLook.gradient's
    /// layer) to the shape, which then has no fill color of its own.
    func maskGradient() {
        guard let g = layer.sublayers?.first(where: { $0.name == "tern.gradient" }) else { return }
        shape.fillColor = nil
        let m = (g.mask as? CAShapeLayer) ?? CAShapeLayer()
        m.path = shape.path
        m.fillRule = shape.fillRule
        g.cornerRadius = 0
        g.mask = m
    }

    static func parse(_ d: String) -> CGPath {
        let p = CGMutablePath()
        var nums: [CGFloat] = []
        var cmd: Character = " "
        func flush() {
            switch cmd {
            case "M" where nums.count >= 2: p.move(to: CGPoint(x: nums[0], y: nums[1]))
            case "L" where nums.count >= 2: p.addLine(to: CGPoint(x: nums[0], y: nums[1]))
            case "C" where nums.count >= 6:
                p.addCurve(to: CGPoint(x: nums[4], y: nums[5]), control1: CGPoint(x: nums[0], y: nums[1]), control2: CGPoint(x: nums[2], y: nums[3]))
            case "Z": p.closeSubpath()
            default: break
            }
            nums.removeAll(keepingCapacity: true)
        }
        for tok in d.split(separator: " ") {
            if let c = tok.first, tok.count == 1, "MLCZ".contains(c) {
                flush()
                cmd = c
            } else if let v = Double(tok) {
                nums.append(CGFloat(v))
            }
        }
        flush()
        return p
    }
}

/// An <img>: loads its URL in the background, through TernImages' cache.
public final class TernImage: UIImageView, TernView {
    public var key = ""
    public var node = 0
    private(set) var url = ""
    var tap: UITapGestureRecognizer?
    /// Called once an image loads, with its size in pixels, or fails
    /// (nil): the element gets load or error, as an <img> does, and Go
    /// lays an image without a CSS size out at the picture's.
    var loaded: ((CGSize?) -> Void)?

    override init(frame: CGRect) {
        super.init(frame: frame)
        clipsToBounds = true
    }
    required init?(coder: NSCoder) { fatalError() }

    /// load shows the image at url, from the cache or once it arrives.
    func load(_ src: String) {
        guard src != url else { return }
        url = src
        image = TernImages.shared.cached(src)
        if src.isEmpty { return }
        if let img = image {
            // A cached picture loads too, as in a browser: after the
            // patch that set src, not during it.
            DispatchQueue.main.async { [weak self] in
                guard let self, self.url == src else { return }
                self.loaded?(Self.pixels(img))
            }
            return
        }
        TernImages.shared.load(src) { [weak self] img in
            guard let self, self.url == src else { return }
            self.image = img
            self.loaded?(img.map(Self.pixels))
        }
    }

    /// pixels is an image's size in pixels: its natural size in CSS
    /// pixels, as a browser has it.
    static func pixels(_ img: UIKit.UIImage) -> CGSize {
        CGSize(width: img.size.width * img.scale, height: img.size.height * img.scale)
    }

    /// fit sets how the image fills its box: CSS's object-fit.
    func fit(_ f: String?) {
        switch f {
        case "contain": contentMode = .scaleAspectFit
        case "cover": contentMode = .scaleAspectFill
        case "none": contentMode = .center
        case "scale-down":
            if let i = image, i.size.width > bounds.width || i.size.height > bounds.height {
                contentMode = .scaleAspectFit
            } else {
                contentMode = .center
            }
        default: contentMode = .scaleToFill
        }
    }
}

/// TernImages loads images for <img>: data: URLs and http(s) URLs through
/// URLSession (with its URL cache on disk), decoded off the main thread,
/// and kept in memory while memory allows. An image on the app's server
/// is loaded with the app's cookies, which Go holds (ImageCookies); no
/// other host gets them, a redirect included.
public final class TernImages: NSObject, URLSessionTaskDelegate {
    public static let shared = TernImages()
    private let cache = NSCache<NSString, UIKit.UIImage>()
    private var waiting: [String: [(UIKit.UIImage?) -> Void]] = [:]
    private lazy var session: URLSession = {
        let c = URLSessionConfiguration.default
        c.urlCache = URLCache(memoryCapacity: 8 << 20, diskCapacity: 100 << 20)
        c.requestCachePolicy = .useProtocolCachePolicy
        // The cookies are Go's: URLSession's own store stays out of it.
        c.httpCookieStorage = nil
        c.httpShouldSetCookies = false
        return URLSession(configuration: c, delegate: self, delegateQueue: nil)
    }()

    /// request is a GET of u with the app's cookies, if u is on its server.
    private static func request(_ u: Foundation.URL) -> URLRequest {
        var r = URLRequest(url: u)
        let cookies = TernnativeImageCookies(u.absoluteString)
        if !cookies.isEmpty { r.setValue(cookies, forHTTPHeaderField: "Cookie") }
        return r
    }

    /// A redirect gets the cookies of where it goes: none on another host.
    public func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                           newRequest: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
        guard let u = newRequest.url else { return completionHandler(nil) }
        var r = Self.request(u)
        r.cachePolicy = newRequest.cachePolicy
        completionHandler(r)
    }

    override init() {
        super.init()
        cache.totalCostLimit = 64 << 20
    }

    func cached(_ url: String) -> UIKit.UIImage? { cache.object(forKey: url as NSString) }

    func load(_ url: String, _ done: @escaping (UIKit.UIImage?) -> Void) {
        if waiting[url] != nil {
            waiting[url]!.append(done)
            return
        }
        waiting[url] = [done]
        let finish: (UIKit.UIImage?) -> Void = { [weak self] img in
            DispatchQueue.main.async {
                guard let self else { return }
                if let img { self.cache.setObject(img, forKey: url as NSString, cost: Int(img.size.width * img.size.height * img.scale * img.scale * 4)) }
                let list = self.waiting.removeValue(forKey: url) ?? []
                for f in list { f(img) }
            }
        }
        if url.hasPrefix("data:") {
            DispatchQueue.global(qos: .userInitiated).async {
                guard let comma = url.firstIndex(of: ",") else { return finish(nil) }
                let meta = url[..<comma]
                let payload = String(url[url.index(after: comma)...])
                let data = meta.hasSuffix(";base64") ? Foundation.Data(base64Encoded: payload) : payload.removingPercentEncoding?.data(using: .utf8)
                finish(data.flatMap { UIKit.UIImage(data: $0)?.preparingForDisplay() })
            }
            return
        }
        if url.hasPrefix("file://"), let u = Foundation.URL(string: url) {
            // A photo the user picked (URL.createObjectURL): decoded at
            // the screen's size, not the camera's 12 or 48 megapixels.
            let side = max(UIScreen.main.bounds.width, UIScreen.main.bounds.height) * UIScreen.main.scale
            DispatchQueue.global(qos: .userInitiated).async {
                guard let src = CGImageSourceCreateWithURL(u as CFURL, [kCGImageSourceShouldCache: false] as CFDictionary),
                      let cg = CGImageSourceCreateThumbnailAtIndex(src, 0, [
                          kCGImageSourceCreateThumbnailFromImageAlways: true,
                          kCGImageSourceCreateThumbnailWithTransform: true,
                          kCGImageSourceShouldCacheImmediately: true,
                          kCGImageSourceThumbnailMaxPixelSize: side,
                      ] as CFDictionary)
                else { return finish(nil) }
                finish(UIKit.UIImage(cgImage: cg, scale: UIScreen.main.scale, orientation: .up))
            }
            return
        }
        guard let u = Foundation.URL(string: url) else { return finish(nil) }
        session.dataTask(with: Self.request(u)) { data, _, _ in
            finish(data.flatMap { UIKit.UIImage(data: $0)?.preparingForDisplay() })
        }.resume()
    }
}

/// A <textarea>: a text view as tall as layout makes it (its lines),
/// padded as the CSS says, with its placeholder.
public final class TernTextArea: UITextView, TernView {
    public var key = ""
    public var node = 0
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        super.hitTest(point, with: event) ?? transparentHit(self, point, event)
    }
    let hint = UILabel()

    override init(frame: CGRect, textContainer: NSTextContainer?) {
        super.init(frame: frame, textContainer: textContainer)
        // self's: the parameter is nil, and the text would start 5 points
        // beside its placeholder.
        self.textContainer.lineFragmentPadding = 0
        backgroundColor = nil
        hint.textColor = .placeholderText
        hint.numberOfLines = 0
        hint.isUserInteractionEnabled = false
        addSubview(hint)
    }
    required init?(coder: NSCoder) { fatalError() }

    /// The CSS padding; textContainerInset adds half the line height's
    /// extra space above the first line, as CSS centers text in its line.
    var padding = UIEdgeInsets.zero {
        didSet { fitLines() }
    }

    /// lineHeight is CSS line-height (0: the font's): lines are drawn
    /// that far apart, as layout measured them.
    var lineHeight: CGFloat = 0 {
        didSet { fitLines() }
    }

    /// The caret is as tall as the font, on the text: UIKit's own would
    /// take in the space between the lines (lineSpacing) too.
    public override func caretRect(for position: UITextPosition) -> CGRect {
        var r = super.caretRect(for: position)
        if let f = font, r.height > f.lineHeight { r.size.height = f.lineHeight }
        return r
    }

    func fitLines() {
        let f = font ?? .systemFont(ofSize: 16)
        let extra = max(0, lineHeight - f.lineHeight)
        var inset = padding
        inset.top += extra / 2
        inset.bottom = max(0, inset.bottom - extra / 2)
        if textContainerInset != inset { textContainerInset = inset }
        var style: NSParagraphStyle?
        if extra > 0 {
            let p = NSMutableParagraphStyle()
            p.lineSpacing = extra
            style = p
        }
        // Also after a text Go set, which resets them.
        if typingAttributes[.paragraphStyle] as? NSParagraphStyle != style {
            var typing = typingAttributes
            typing[.paragraphStyle] = style
            typingAttributes = typing
        }
        // The text's lines too, also a text Go just set.
        guard markedTextRange == nil, textStorage.length > 0,
              textStorage.attribute(.paragraphStyle, at: 0, effectiveRange: nil) as? NSParagraphStyle != style
        else { return }
        let all = NSRange(location: 0, length: textStorage.length), sel = selectedRange
        textStorage.removeAttribute(.paragraphStyle, range: all)
        if let style { textStorage.addAttribute(.paragraphStyle, value: style, range: all) }
        selectedRange = sel
    }

    func updateHint() {
        // Shown while the text is empty, focused or not, as a text
        // field's placeholder is.
        hint.isHidden = !text.isEmpty
        hint.font = font
        let r = bounds.inset(by: textContainerInset)
        hint.frame = CGRect(x: r.minX, y: r.minY, width: r.width, height: hint.sizeThatFits(r.size).height)
    }

    public override func layoutSubviews() {
        super.layoutSubviews()
        updateHint()
    }
}

/// A <select>: a button with a menu of its options, showing the
/// selected one's label and a chevron.
public final class TernSelect: UIButton, TernView {
    public var key = ""
    public var node = 0
    let label = UILabel()
    let chevron = UIImageView(image: UIKit.UIImage(systemName: "chevron.up.chevron.down"))
    var padding = UIEdgeInsets.zero
    var options: [(label: String, value: String)] = []
    var picked = -1
    /// Called with the value the user picked.
    var onPick: ((String) -> Void)?
    private var spec = ""

    override init(frame: CGRect) {
        super.init(frame: frame)
        showsMenuAsPrimaryAction = true
        label.isUserInteractionEnabled = false
        label.lineBreakMode = .byTruncatingTail
        chevron.contentMode = .scaleAspectFit
        chevron.isUserInteractionEnabled = false
        addSubview(label)
        addSubview(chevron)
        isAccessibilityElement = true
        accessibilityTraits = .button
    }
    required init?(coder: NSCoder) { fatalError() }

    /// <select multiple>: the menu stays open and toggles options.
    var multiple = false
    /// A multiple select's selected indexes.
    var chosen = Set<Int>()
    /// Called with a multiple select's values after a toggle.
    var onPickMany: (([String]) -> Void)?

    /// set shows opts ("label\tvalue" lines) with the selected index, or
    /// for a multiple select the selected indexes separated by spaces.
    func set(_ opts: String, selected sel: String, text: String, multiple: Bool) {
        label.text = text
        accessibilityValue = text
        let key = opts + "#\(sel)#\(multiple)"
        guard key != spec else { return }
        spec = key
        self.multiple = multiple
        options = opts.isEmpty ? [] : opts.split(separator: "\n", omittingEmptySubsequences: false).map {
            let parts = $0.split(separator: "\t", maxSplits: 1, omittingEmptySubsequences: false).map(String.init)
            return (parts[0], parts.count > 1 ? parts[1] : parts[0])
        }
        if multiple {
            chosen = Set(sel.split(separator: " ").compactMap { Int($0) })
            picked = chosen.min() ?? -1
            rebuild()
            return
        }
        let i = Int(sel) ?? -1
        picked = i
        let actions = options.enumerated().map { (j, o) in
            UIAction(title: o.label, state: j == i ? .on : .off) { [weak self] _ in self?.onPick?(o.value) }
        }
        menu = UIMenu(children: actions)
    }

    /// A multiple select's menu: each option toggles, and the menu stays
    /// open, as a list box with checkmarks.
    private func rebuild() {
        let actions = options.enumerated().map { (j, o) in
            UIAction(title: o.label, attributes: .keepsMenuPresented, state: chosen.contains(j) ? .on : .off) { [weak self] _ in
                guard let self else { return }
                if self.chosen.contains(j) { self.chosen.remove(j) } else { self.chosen.insert(j) }
                self.rebuild()
                self.onPickMany?(self.chosen.sorted().map { self.options[$0].value })
            }
        }
        menu = UIMenu(children: actions)
    }

    public override func layoutSubviews() {
        super.layoutSubviews()
        let r = bounds.inset(by: padding)
        let c = min(14, r.height)
        chevron.frame = CGRect(x: bounds.width - padding.right + (padding.right - c) / 2 - 1, y: (bounds.height - c) / 2, width: c, height: c)
        label.frame = CGRect(x: r.minX, y: r.minY, width: max(0, r.width), height: r.height)
    }
}

/// <input type=checkbox switch>: a UISwitch, on in the app's tint
/// (mobile.tint) when it has one: UISwitch's on color is green, not the
/// tint, unless it is told.
public final class TernSwitch: UISwitch, TernView {
    public var key = ""
    public var node = 0
    /// The app's tint, nil for the system's green.
    var accent: UIColor? {
        didSet { if accent != oldValue { onTintColor = accent } }
    }
}

/// <input type=range>: a slider whose value snaps to its step.
public final class TernSlider: UISlider, TernView {
    public var key = ""
    public var node = 0
    var step: Float = 1
    /// The value as last sent or set, as the app writes it.
    var sent = ""

    /// set takes "min max step" and the value.
    func set(_ range: String, _ value: String) {
        let n = range.split(separator: " ").compactMap { Float($0) }
        if n.count == 3 {
            if minimumValue != n[0] { minimumValue = n[0] }
            if maximumValue != n[1] { maximumValue = n[1] }
            step = n[2]
        }
        if value != sent, let v = Float(value) {
            sent = value
            if !isTracking { self.value = v }
        }
    }

    /// snapped is the value on its step, as a string, as an <input>'s
    /// value is.
    func snapped() -> String {
        var v = value
        if step > 0 {
            v = minimumValue + ((v - minimumValue) / step).rounded() * step
            v = Swift.min(Swift.max(v, minimumValue), maximumValue)
        }
        if v == v.rounded(), abs(v) < 1e9 { return String(Int(v)) }
        return String(v)
    }
}

/// <input type=date>, time or datetime-local: a compact date picker.
public final class TernDate: UIDatePicker, TernView {
    public var key = ""
    public var node = 0
    private(set) var type = ""
    private var shown = ""

    private static let formats = ["date": "yyyy-MM-dd", "time": "HH:mm", "datetime-local": "yyyy-MM-dd'T'HH:mm"]
    private func formatter() -> DateFormatter {
        let f = DateFormatter()
        f.locale = Foundation.Locale(identifier: "en_US_POSIX")
        f.dateFormat = TernDate.formats[type] ?? "yyyy-MM-dd"
        return f
    }

    func set(_ type: String, _ value: String, _ range: String) {
        if type != self.type {
            self.type = type
            preferredDatePickerStyle = .compact
            datePickerMode = type == "time" ? .time : type == "datetime-local" ? .dateAndTime : .date
            contentHorizontalAlignment = .leading
        }
        let f = formatter()
        let r = range.split(separator: " ", omittingEmptySubsequences: false).map(String.init)
        minimumDate = r.first.flatMap { f.date(from: $0) }
        maximumDate = r.count > 1 ? f.date(from: r[1]) : nil
        if value != shown {
            shown = value
            if let d = f.date(from: value) { setDate(d, animated: false) }
        }
    }

    /// The date as the input's value.
    func string() -> String {
        shown = formatter().string(from: date)
        return shown
    }
}

/// Keyboards: what a text field's View.kb, ek and ac ask for
/// (mobile/keyboard.go), with the type's defaults where they say nothing.
enum TernKeys {
    /// alignment is a text field's NSTextAlignment for CSS text-align
    /// (View.Align): left and right are physical, nil the start edge
    /// (natural, which follows the writing direction).
    static func alignment(_ ta: String?) -> NSTextAlignment {
        switch ta {
        case "left": return .left
        case "right": return .right
        case "center": return .center
        default: return .natural
        }
    }

    static func keyboard(_ kb: String?) -> UIKeyboardType {
        switch kb {
        case "numeric": return .numberPad
        case "decimal": return .decimalPad
        case "tel": return .phonePad
        case "email": return .emailAddress
        case "url": return .URL
        case "search": return .webSearch
        default: return .default
        }
    }

    /// Autocapitalization, autocorrection and spell checking: the
    /// type's defaults (none of them for email, url and password, nor
    /// capitals and corrections on a number or phone keyboard), then
    /// autocapitalize, autocorrect, spellcheck and autocomplete="off".
    static func traits(_ t: UITextInputTraits, _ s: ViewSpec) {
        let plainType = s.it == "email" || s.it == "url" || s.it == "password"
        let plainKeys = s.kb == "numeric" || s.kb == "decimal" || s.kb == "tel" || s.kb == "email" || s.kb == "url"
        var caps: UITextAutocapitalizationType = plainType || plainKeys ? .none : .sentences
        switch s.cp {
        case "none": caps = .none
        case "sentences": caps = .sentences
        case "words": caps = .words
        case "characters": caps = .allCharacters
        default: break
        }
        var correct: UITextAutocorrectionType = plainType || plainKeys || s.ac == "off" ? .no : .default
        switch s.cr {
        case "off": correct = .no
        case "on": correct = .yes
        default: break
        }
        var spell: UITextSpellCheckingType = plainType ? .no : .default
        switch s.sc {
        case "off": spell = .no
        case "on": spell = .yes
        default: break
        }
        // UITextField and UITextView both adopt these as settable.
        if let f = t as? UITextField {
            f.autocapitalizationType = caps
            f.autocorrectionType = correct
            f.spellCheckingType = spell
        } else if let v = t as? UITextView {
            v.autocapitalizationType = caps
            v.autocorrectionType = correct
            v.spellCheckingType = spell
        }
    }

    static func returnKey(_ ek: String?, _ fallback: UIReturnKeyType) -> UIReturnKeyType {
        switch ek {
        case "enter": return .default
        case "done": return .done
        case "go": return .go
        case "next": return .next
        case "previous": return .default
        case "search": return .search
        case "send": return .send
        default: return fallback
        }
    }

    /// The text content type for autocomplete's token; nil for off or one
    /// UIKit has none for.
    static func content(_ ac: String?) -> UITextContentType? {
        switch ac {
        case "username": return .username
        case "current-password": return .password
        case "new-password": return .newPassword
        case "one-time-code": return .oneTimeCode
        case "email": return .emailAddress
        case "name": return .name
        case "given-name": return .givenName
        case "additional-name": return .middleName
        case "family-name": return .familyName
        case "honorific-prefix": return .namePrefix
        case "honorific-suffix": return .nameSuffix
        case "nickname": return .nickname
        case "organization": return .organizationName
        case "organization-title": return .jobTitle
        case "street-address": return .fullStreetAddress
        case "address-line1": return .streetAddressLine1
        case "address-line2": return .streetAddressLine2
        case "address-level2": return .addressCity
        case "address-level1": return .addressState
        case "postal-code": return .postalCode
        case "country-name", "country": return .countryName
        case "tel", "tel-national": return .telephoneNumber
        case "url": return .URL
        case "cc-number": return .creditCardNumber
        case "cc-name": return .creditCardName
        case "cc-csc": return .creditCardSecurityCode
        case "cc-exp": return .creditCardExpiration
        case "bday": return .birthdate
        default: return nil
        }
    }

    /// Selects a text input's text from start to end (-1: its end), in
    /// UTF-16 offsets.
    static func select(_ v: UITextInput, _ arg: String, length: Int) {
        let f = arg.split(separator: " ").compactMap { Int($0) }
        guard f.count == 2 else { return }
        let start = min(max(0, f[0]), length)
        let end = f[1] < 0 ? length : min(max(start, f[1]), length)
        guard let a = v.position(from: v.beginningOfDocument, offset: start),
            let b = v.position(from: v.beginningOfDocument, offset: end)
        else { return }
        v.selectedTextRange = v.textRange(from: a, to: b)
    }
}

/// <input type=color>: a swatch of the value inside the CSS box; a tap
/// opens UIColorPickerViewController.
public final class TernColor: UIControl, TernView {
    public var key = ""
    public var node = 0
    let swatch = UIView()
    var padding = UIEdgeInsets.zero
    /// The value, #rrggbb.
    var value = "#000000"
    override init(frame: CGRect) {
        super.init(frame: frame)
        isAccessibilityElement = true
        accessibilityTraits = .button
        swatch.isUserInteractionEnabled = false
        swatch.layer.cornerRadius = 2
        swatch.layer.borderWidth = 1 / UIScreen.main.scale
        swatch.layer.borderColor = UIColor.separator.cgColor
        addSubview(swatch)
    }
    required init?(coder: NSCoder) { fatalError() }
    func set(_ v: String) {
        value = v
        swatch.backgroundColor = TernColor.color(v)
        accessibilityValue = v
    }
    public override func layoutSubviews() {
        super.layoutSubviews()
        swatch.frame = bounds.inset(by: padding)
    }
    public override var isHighlighted: Bool {
        didSet { swatch.alpha = isHighlighted ? 0.6 : 1 }
    }
    static func color(_ hex: String) -> UIColor {
        let h = hex.hasPrefix("#") ? String(hex.dropFirst()) : hex
        guard h.count == 6, let n = UInt32(h, radix: 16) else { return .black }
        return UIColor(red: CGFloat((n >> 16) & 255) / 255, green: CGFloat((n >> 8) & 255) / 255, blue: CGFloat(n & 255) / 255, alpha: 1)
    }
    static func hex(_ c: UIColor) -> String {
        var r: CGFloat = 0, g: CGFloat = 0, b: CGFloat = 0, a: CGFloat = 0
        c.getRed(&r, green: &g, blue: &b, alpha: &a)
        let f = { (x: CGFloat) in Int((min(max(x, 0), 1) * 255).rounded()) }
        return String(format: "#%02x%02x%02x", f(r), f(g), f(b))
    }
}

import Ternnative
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
    var tap: UITapGestureRecognizer?

    /// Children may lie outside the box (position: absolute, such as a
    /// dropdown below a field): unless it clips, they get touches there.
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        if let v = super.hitTest(point, with: event) { return v }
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
        if image != nil || src.isEmpty { return }
        TernImages.shared.load(src) { [weak self] img in
            guard let self, self.url == src else { return }
            self.image = img
        }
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
/// and kept in memory while memory allows.
public final class TernImages {
    public static let shared = TernImages()
    private let cache = NSCache<NSString, UIImage>()
    private var waiting: [String: [(UIImage?) -> Void]] = [:]
    private let session: URLSession = {
        let c = URLSessionConfiguration.default
        c.urlCache = URLCache(memoryCapacity: 8 << 20, diskCapacity: 100 << 20)
        c.requestCachePolicy = .useProtocolCachePolicy
        return URLSession(configuration: c)
    }()

    init() { cache.totalCostLimit = 64 << 20 }

    func cached(_ url: String) -> UIImage? { cache.object(forKey: url as NSString) }

    func load(_ url: String, _ done: @escaping (UIImage?) -> Void) {
        if waiting[url] != nil {
            waiting[url]!.append(done)
            return
        }
        waiting[url] = [done]
        let finish: (UIImage?) -> Void = { [weak self] img in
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
                let data = meta.hasSuffix(";base64") ? Data(base64Encoded: payload) : payload.removingPercentEncoding?.data(using: .utf8)
                finish(data.flatMap { UIImage(data: $0)?.preparingForDisplay() })
            }
            return
        }
        guard let u = URL(string: url) else { return finish(nil) }
        session.dataTask(with: u) { data, _, _ in
            finish(data.flatMap { UIImage(data: $0)?.preparingForDisplay() })
        }.resume()
    }
}

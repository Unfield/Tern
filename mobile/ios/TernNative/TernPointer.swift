import ObjectiveC
import UIKit

// The pointer, where a mouse or trackpad points (a Mac; an iPad with a
// trackpad gets the same): a UIHoverGestureRecognizer on each screen
// finds the element under the pointer and tells Go when it changes
// ("tern:hover"), which restyles :hover and fires pointerenter,
// pointerleave, pointerover, pointerout and their mouse events
// (mobile/hover.go); pointermove goes to the element under the pointer
// while it moves, when an element there listens (View.hm). The cursor
// follows CSS cursor (View.cu: a pointing hand over links and over
// cursor: pointer), and an element's title shows as a tooltip (View.tt)
// with UIToolTipInteraction. A right click opens the context menu
// (TernGestures.swift), which fires contextmenu.

private var cursorKey = 0
private var movesKey = 0
private var noHitKey = 0
private var tipKey = 0

extension UIView {
    /// The cursor over the view (View.cu), "" the arrow.
    var ternCursor: String {
        get { objc_getAssociatedObject(self, &cursorKey) as? String ?? "" }
        set { objc_setAssociatedObject(self, &cursorKey, newValue.isEmpty ? nil : newValue, .OBJC_ASSOCIATION_RETAIN_NONATOMIC) }
    }

    /// The element listens for pointermove or mousemove (View.hm).
    var ternMoves: Bool {
        get { objc_getAssociatedObject(self, &movesKey) as? Bool ?? false }
        set { objc_setAssociatedObject(self, &movesKey, newValue ? true : nil, .OBJC_ASSOCIATION_RETAIN_NONATOMIC) }
    }

    /// pointer-events: none (View.nh): the pointer goes to what is below.
    var ternNoHit: Bool {
        get { objc_getAssociatedObject(self, &noHitKey) as? Bool ?? false }
        set { objc_setAssociatedObject(self, &noHitKey, newValue ? true : nil, .OBJC_ASSOCIATION_RETAIN_NONATOMIC) }
    }

    /// The tooltip's interaction (View.tt).
    var ternTip: UIToolTipInteraction? {
        get { objc_getAssociatedObject(self, &tipKey) as? UIToolTipInteraction }
        set { objc_setAssociatedObject(self, &tipKey, newValue, .OBJC_ASSOCIATION_RETAIN_NONATOMIC) }
    }
}

/// The hover state of a screen: the element under the pointer.
final class TernHover: NSObject {
    weak var screen: TernScreen?
    let recognizer = UIHoverGestureRecognizer()
    /// The element under the pointer, as last sent; 0 none.
    private(set) var node = 0
    private var cursor = ""

    init(screen: TernScreen) {
        self.screen = screen
        super.init()
        recognizer.addTarget(self, action: #selector(hovered(_:)))
        screen.view.addGestureRecognizer(recognizer)
    }

    @objc private func hovered(_ g: UIHoverGestureRecognizer) {
        guard let s = screen else { return }
        switch g.state {
        case .began, .changed:
            point(at: g.location(in: s.view))
        case .ended, .cancelled, .failed:
            leave()
        default:
            break
        }
    }

    /// point handles the pointer at p, in the screen's view: what is under
    /// it, the cursor, and pointermove.
    func point(at p: CGPoint) {
        guard let s = screen, let host = s.host else { return }
        let hit = TernHover.hit(s.view, p)
        let n = (hit as? TernView)?.node ?? 0
        let inset = s.pageInset
        let detail: [String: Any] = ["x": p.x - inset.left, "y": p.y - inset.top]
        if n != node {
            node = n
            host.send(n, "tern:hover", detail)
        } else if n != 0, TernHover.up(hit, { $0.ternMoves }) != nil {
            var d = detail
            d["clientX"] = d.removeValue(forKey: "x")
            d["clientY"] = d.removeValue(forKey: "y")
            d["pointerType"] = "mouse"
            d["buttons"] = 0
            host.send(n, "pointermove", d)
        }
        setCursor(TernHover.up(hit, { !$0.ternCursor.isEmpty })?.ternCursor ?? "")
    }

    /// leave: the pointer left the window, or the screen went away.
    func leave() {
        setCursor("")
        guard node != 0 else { return }
        node = 0
        screen?.host?.send(0, "tern:hover", [:])
    }

    private func setCursor(_ c: String) {
        // UIKit sets the arrow (or the I-beam over text) as the pointer
        // moves: a cursor of the app's is set again on every move.
        if c.isEmpty && cursor.isEmpty { return }
        cursor = c
        TernMac.setCursor(c)
    }

    /// hit is the deepest element view under p (in v's coordinates) that
    /// is shown, as the web's hit testing finds it: unlike UIKit's
    /// hitTest, labels and boxes that take no touches count.
    static func hit(_ v: UIView, _ p: CGPoint) -> UIView? {
        if v.isHidden || v.alpha < 0.01 || v.ternNoHit { return nil }
        let inside = v.bounds.contains(p)
        if v.clipsToBounds && !inside { return nil }
        for sub in v.subviews.reversed() {
            if let h = hit(sub, sub.convert(p, from: v)) { return h }
        }
        if inside, let t = v as? TernView, t.node != 0 { return v }
        return nil
    }

    /// up returns v or its nearest ancestor for which test holds.
    static func up(_ v: UIView?, _ test: (UIView) -> Bool) -> UIView? {
        var c = v
        while let x = c {
            if test(x) { return x }
            c = x.superview
        }
        return nil
    }
}

extension TernScreen {
    /// pointer gives a view its cursor, tooltip and pointermove flag.
    func pointer(_ v: UIView, _ s: ViewSpec) {
        v.ternCursor = s.cu ?? ""
        v.ternMoves = s.hm ?? false
        v.ternNoHit = s.nh ?? false
        let tip = s.tt ?? ""
        if tip.isEmpty {
            if let i = v.ternTip {
                v.removeInteraction(i)
                v.ternTip = nil
            }
        } else if let i = v.ternTip {
            if i.defaultToolTip != tip { i.defaultToolTip = tip }
        } else {
            let i = UIToolTipInteraction(defaultToolTip: tip)
            v.addInteraction(i)
            v.ternTip = i
        }
    }
}

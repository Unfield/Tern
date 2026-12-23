import UIKit

// Reorder mode (mobile/reorder.go, docs/native/gestures.md#reordering):
// a row of a list in reorder mode (View.rr) gets a grip at its trailing
// edge, as UITableView's reorder control. Tern's rows are plain views,
// not table cells, so the drag is drawn here as UIKit draws it: the grip
// lifts the row at a touch (an impact), the row follows the finger with
// a shadow, the other rows slide aside (a selection tick each time the
// row would land somewhere else), the list scrolls near its edges, and
// the drop (an impact) sends the move to Go, which has the app move the
// row. View.mv are the row's VoiceOver actions (Move up, Move down, Move
// to top, Move to bottom). While a row has its grip, touches on the rest
// of it do nothing: Go gives it no tap, swipe actions or menu.

/// TernGrip is a row's reorder control: three lines.
final class TernGrip: UIView {
    let icon = UIImageView()

    override init(frame: CGRect) {
        super.init(frame: frame)
        let cfg = UIKit.UIImage.SymbolConfiguration(pointSize: 17, weight: .regular)
        icon.image = UIKit.UIImage(systemName: "line.3.horizontal", withConfiguration: cfg)
        icon.tintColor = .tertiaryLabel
        icon.contentMode = .center
        addSubview(icon)
        // The row is the element, with its Move actions.
        accessibilityElementsHidden = true
        isAccessibilityElement = false
    }
    required init?(coder: NSCoder) { fatalError() }

    override func layoutSubviews() {
        super.layoutSubviews()
        icon.frame = bounds
    }
}

extension TernBox {
    /// dropReorder takes a pooled box's grip off, and a drag's look.
    func dropReorder() {
        grip?.removeFromSuperview()
        grip = nil
        moves = []
        accessibilityCustomActions = nil
        transform = .identity
        layer.zPosition = 0
        layer.shadowOpacity = 0
    }

    /// The row's top, without a drag's transform.
    var restingTop: CGFloat { center.y - bounds.height / 2 }
}

extension TernScreen {
    /// The width of a row's grip, its touch area.
    static let gripWidth: CGFloat = 44

    /// reorder gives a row of a list in reorder mode its grip and its
    /// VoiceOver actions, or takes them off.
    func reorder(_ b: TernBox, _ s: ViewSpec) {
        guard s.rr == true else {
            if let g = b.grip {
                b.grip = nil
                UIView.animate(withDuration: UIAccessibility.isReduceMotionEnabled ? 0 : 0.2, animations: { g.alpha = 0 }) { _ in g.removeFromSuperview() }
            }
            if !b.moves.isEmpty {
                b.moves = []
                b.accessibilityCustomActions = nil
            }
            return
        }
        if b.grip == nil {
            let g = TernGrip()
            let press = UILongPressGestureRecognizer(target: self, action: #selector(gripped(_:)))
            press.minimumPressDuration = 0
            press.allowableMovement = .greatestFiniteMagnitude
            g.addGestureRecognizer(press)
            b.addSubview(g)
            b.grip = g
            if !UIAccessibility.isReduceMotionEnabled {
                g.alpha = 0
                UIView.animate(withDuration: 0.2) { g.alpha = 1 }
            }
        }
        layoutGrip(b)
        b.isUserInteractionEnabled = true
        let moves = (s.mv ?? "").split(separator: "\n").compactMap { l -> (String, String)? in
            let f = l.split(separator: "\t", maxSplits: 1).map(String.init)
            return f.count == 2 ? (f[0], f[1]) : nil
        }
        if moves.map({ $0.0 + $0.1 }) != b.moves.map({ $0.0 + $0.1 }) {
            b.moves = moves
            b.accessibilityCustomActions = moves.map { m in
                UIAccessibilityCustomAction(name: m.1) { [weak self, weak b] _ in
                    guard let self, let b else { return false }
                    return self.axMove(b, m.0)
                }
            }
        }
    }

    /// layoutGrip puts a row's grip at its trailing edge, the row's height.
    func layoutGrip(_ b: TernBox) {
        guard let g = b.grip else { return }
        let w = min(Self.gripWidth, b.bounds.width)
        let rtl = b.effectiveUserInterfaceLayoutDirection == .rightToLeft
        g.frame = CGRect(x: rtl ? 0 : b.bounds.width - w, y: 0, width: w, height: b.bounds.height)
        if b.subviews.last !== g { b.bringSubviewToFront(g) }
    }

    /// axMove does a row's VoiceOver action: up, down, top or bottom.
    func axMove(_ b: TernBox, _ move: String) -> Bool {
        guard let host else { return false }
        _ = host.send(b.node, "reorder", ["move": move])
        // VoiceOver stays on the row, in its new place.
        UIAccessibility.post(notification: .layoutChanged, argument: b)
        return true
    }

    @objc func gripped(_ g: UILongPressGestureRecognizer) {
        guard let row = g.view?.superview as? TernBox else { return }
        let p = g.location(in: nil)
        switch g.state {
        case .began:
            reorderDrag?.end(cancelled: true)
            closeSwipes()
            reorderDrag = TernReorderDrag(row: row, at: p, screen: self)
        case .changed:
            reorderDrag?.move(to: p)
        case .ended:
            reorderDrag?.end(cancelled: false)
            reorderDrag = nil
        case .cancelled, .failed:
            reorderDrag?.end(cancelled: true)
            reorderDrag = nil
        default:
            break
        }
    }

    /// reorderRow returns the row in reorder mode that shows text.
    func reorderRow(showing text: String) -> TernBox? {
        for l in ordered(TernLabel.self) where l.text?.trimmingCharacters(in: .whitespaces) == text {
            var v: UIView? = l
            while let c = v, c !== page {
                if let b = c as? TernBox, b.grip != nil { return b }
                v = c.superview
            }
        }
        return nil
    }

    /// scriptDrag drags the row that shows text by n rows (down when n is
    /// positive), from its grip, as a finger would: and drops it, unless
    /// hold, where it stays lifted until scriptDrop. nil, or what is
    /// missing.
    func scriptDrag(_ text: String, by n: Int, hold: Bool) -> String? {
        guard let row = reorderRow(showing: text), let grip = row.grip, let list = row.superview else {
            return "no row in reorder mode shows \(text)"
        }
        let rows = TernReorderDrag.rows(of: list).sorted { $0.restingTop < $1.restingTop }
        guard let i = rows.firstIndex(where: { $0 === row }), rows.indices.contains(i + n), n != 0 else {
            return "no row \(n) from \(text)"
        }
        let target = rows[i + n]
        reorderDrag?.end(cancelled: true)
        let start = grip.convert(CGPoint(x: grip.bounds.midX, y: grip.bounds.midY), to: nil)
        guard let d = TernReorderDrag(row: row, at: start, screen: self) else { return "can't lift \(text)" }
        // Past the target's middle, in steps, as a finger moves.
        let dy = (target.center.y - row.center.y) + (n > 0 ? 1 : -1) * min(8, target.bounds.height / 4)
        let steps = 8
        for k in 1...steps {
            d.move(to: CGPoint(x: start.x, y: start.y + dy * CGFloat(k) / CGFloat(steps)))
        }
        if hold {
            reorderDrag = d
        } else {
            d.end(cancelled: false)
        }
        return nil
    }

    /// scriptDrop drops the row a scriptDrag holds.
    func scriptDrop() -> Bool {
        guard let d = reorderDrag else { return false }
        d.end(cancelled: false)
        reorderDrag = nil
        return true
    }
}

/// TernReorderDrag is a row being dragged by its grip: it follows the
/// finger, the rows it passes slide aside, and the list scrolls near its
/// edges. The rows are the list's views that have a grip, which windowing
/// adds and removes as the list scrolls, so each move looks at them again.
final class TernReorderDrag {
    weak var screen: TernScreen?
    let row: TernBox
    weak var list: UIView?
    /// The row's resting top and height, and how far a row it passes
    /// slides: its height and the gap between rows.
    private let top0: CGFloat
    private let height: CGFloat
    private var step: CGFloat = 0
    /// Where the finger went down, in the list, and where it is now, in
    /// the window (the list moves under it as it scrolls).
    private let start: CGFloat
    private var finger: CGPoint
    /// The row the dragged one takes the place of (itself: none).
    private(set) var target: TernBox
    private var link: CADisplayLink?
    private weak var scroller: UIScrollView?
    private let selection = UISelectionFeedbackGenerator()
    /// The row's own background and shadow, put back on the drop.
    private let background: UIColor?
    private let shadow: (Float, CGFloat, CGSize, CGColor?, CGPath?)
    private let border: (CGFloat, CGColor?)
    private var ended = false

    static func rows(of list: UIView) -> [TernBox] {
        list.subviews.compactMap { $0 as? TernBox }.filter { $0.grip != nil && !$0.isHidden }
    }

    init?(row: TernBox, at window: CGPoint, screen: TernScreen) {
        guard let list = row.superview else { return nil }
        self.row = row
        self.list = list
        self.screen = screen
        top0 = row.restingTop
        height = row.bounds.height
        start = list.convert(window, from: nil).y
        finger = window
        target = row
        background = row.backgroundColor
        let l = row.layer
        shadow = (l.shadowOpacity, l.shadowRadius, l.shadowOffset, l.shadowColor, l.shadowPath)
        border = (l.borderWidth, l.borderColor)
        // The gap to the next row, else the one before.
        let others = Self.rows(of: list).filter { $0 !== row }
        if let next = others.filter({ $0.restingTop > top0 }).min(by: { $0.restingTop < $1.restingTop }) {
            step = height + max(0, next.restingTop - (top0 + height))
        } else if let prev = others.filter({ $0.restingTop < top0 }).max(by: { $0.restingTop < $1.restingTop }) {
            step = height + max(0, top0 - (prev.restingTop + prev.bounds.height))
        } else {
            step = height
        }
        var v = list.superview
        while let c = v {
            if let sc = c as? UIScrollView, sc.isScrollEnabled, sc.contentSize.height > sc.bounds.height - sc.adjustedContentInset.top - sc.adjustedContentInset.bottom + 1 {
                scroller = sc
                break
            }
            v = c.superview
        }
        lift()
        let l2 = CADisplayLink(target: self, selector: #selector(tick))
        l2.add(to: .main, forMode: .common)
        link = l2
    }

    private func lift() {
        let l = row.layer
        l.zPosition = 10
        if (row.backgroundColor?.cgColor.alpha ?? 0) < 0.5 { row.backgroundColor = .systemBackground }
        l.shadowColor = UIColor.black.cgColor
        l.shadowOffset = CGSize(width: 0, height: 4)
        l.shadowRadius = 10
        l.shadowPath = UIBezierPath(roundedRect: row.bounds, cornerRadius: l.cornerRadius).cgPath
        // A shadow hardly shows on a dark page: a hairline edge does, as
        // UIKit's lifted cells have in dark mode.
        let dark = row.traitCollection.userInterfaceStyle == .dark
        if dark, border.0 == 0 {
            l.borderWidth = 1
            l.borderColor = UIColor.separator.resolvedColor(with: row.traitCollection).cgColor
        }
        let still = UIAccessibility.isReduceMotionEnabled
        UIView.animate(withDuration: still ? 0 : 0.15) {
            l.shadowOpacity = dark ? 0.6 : 0.22
            self.row.transform = CGAffineTransform(scaleX: 1.02, y: 1.02)
        }
        UIImpactFeedbackGenerator(style: .medium).impactOccurred()
        selection.prepare()
    }

    /// move follows the finger, at window in the window.
    func move(to window: CGPoint) {
        finger = window
        update()
    }

    private func update() {
        guard !ended, let list else { return }
        let rows = Self.rows(of: list)
        guard !rows.isEmpty else { return }
        let others = rows.filter { $0 !== row }
        // Within the rows shown: from the first's top to the last's end.
        let lo = rows.map(\.restingTop).min() ?? top0
        let hi = rows.map { $0.restingTop + $0.bounds.height }.max() ?? (top0 + height)
        let dy = max(lo - top0, min(hi - height - top0, list.convert(finger, from: nil).y - start))
        row.transform = CGAffineTransform(translationX: 0, y: dy).scaledBy(x: 1.02, y: 1.02)
        let mid = top0 + height / 2 + dy
        var below: TernBox?, above: TernBox?
        let still = UIAccessibility.isReduceMotionEnabled
        for r in others {
            let t = r.restingTop
            var s: CGFloat = 0
            if t > top0, mid > t + r.bounds.height / 2 {
                s = -step
                if below == nil || t > below!.restingTop { below = r }
            } else if t < top0, mid < t + r.bounds.height / 2 {
                s = step
                if above == nil || t < above!.restingTop { above = r }
            }
            if abs(r.transform.ty - s) > 0.5 {
                UIView.animate(withDuration: still ? 0 : 0.2, delay: 0, options: [.beginFromCurrentState, .allowUserInteraction]) {
                    r.transform = s == 0 ? .identity : CGAffineTransform(translationX: 0, y: s)
                }
            }
        }
        let t = below ?? above ?? row
        if t !== target {
            target = t
            selection.selectionChanged()
            selection.prepare()
        }
    }

    /// tick scrolls the list's scroll view while the finger is near its
    /// top or bottom edge, faster nearer the edge.
    @objc private func tick() {
        guard let sc = scroller else { return }
        let r = sc.convert(sc.bounds, to: nil)
        let top = r.minY + sc.adjustedContentInset.top, bottom = r.maxY - sc.adjustedContentInset.bottom
        let edge: CGFloat = 56, fastest: CGFloat = 14
        var v: CGFloat = 0
        if finger.y < top + edge {
            v = -fastest * min(1, (top + edge - finger.y) / edge)
        } else if finger.y > bottom - edge {
            v = fastest * min(1, (finger.y - (bottom - edge)) / edge)
        }
        guard v != 0 else { return }
        let minY = -sc.adjustedContentInset.top
        let maxY = max(minY, sc.contentSize.height + sc.adjustedContentInset.bottom - sc.bounds.height)
        let y = max(minY, min(maxY, sc.contentOffset.y + v))
        guard abs(y - sc.contentOffset.y) > 0.01 else { return }
        sc.contentOffset.y = y
        update()
    }

    /// end drops the row where it would land, or puts it back.
    func end(cancelled: Bool) {
        guard !ended else { return }
        ended = true
        link?.invalidate()
        link = nil
        guard let list else { return }
        let target = cancelled ? row : self.target
        var dy: CGFloat = 0
        if target !== row {
            let t = target.restingTop
            dy = t > top0 ? t + target.bounds.height - height - top0 : t - top0
        }
        let still = UIAccessibility.isReduceMotionEnabled
        UIView.animate(withDuration: still ? 0 : 0.2, delay: 0, options: [.beginFromCurrentState]) {
            self.row.transform = CGAffineTransform(translationX: 0, y: dy)
            if target === self.row {
                for r in Self.rows(of: list) { r.transform = .identity }
            }
            self.row.layer.shadowOpacity = self.shadow.0
        } completion: { _ in
            self.settle(target, list)
        }
    }

    /// settle has Go move the row, then takes the drag's offsets off: the
    /// rows are where the move put them, in the same runloop turn.
    private func settle(_ target: TernBox, _ list: UIView) {
        let rows = Self.rows(of: list) + [row]
        let before = rows.map { ($0, $0.transform) }
        let at = row.center
        for r in rows { r.transform = .identity }
        restore()
        guard target !== row, let screen, let host = screen.host else { return }
        UIImpactFeedbackGenerator(style: .light).impactOccurred()
        _ = host.send(row.node, "reorder", ["to": target.node])
        if abs(row.center.y - at.y) < 0.5 {
            // The app didn't move it: back to its place.
            for (r, t) in before where r.superview === list { r.transform = t }
            UIView.animate(withDuration: UIAccessibility.isReduceMotionEnabled ? 0 : 0.25) {
                for (r, _) in before { r.transform = .identity }
            }
        }
        if UIAccessibility.isVoiceOverRunning { UIAccessibility.post(notification: .layoutChanged, argument: row) }
    }

    private func restore() {
        let l = row.layer
        l.zPosition = 0
        row.backgroundColor = background
        (l.shadowOpacity, l.shadowRadius, l.shadowOffset, l.shadowColor, l.shadowPath) = shadow
        (l.borderWidth, l.borderColor) = border
    }
}

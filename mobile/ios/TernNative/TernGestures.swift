import CoreHaptics
import UIKit

// Gestures beyond a tap, with UIKit's recognizers (experimental; see
// docs/native/gestures.md and mobile/gestures.go):
//
//   - swipe actions on a row (View.sw): a pan recognizer reveals the
//     actions behind the row, as UITableView's UIContextualActions do
//     (those exist only for table and collection view cells, and Tern's
//     rows are plain views); a full swipe performs the first action, with
//     an impact when it arms;
//   - a context menu (View.cm) with UIContextMenuInteraction: a long
//     press lifts the row and shows a UIMenu; a long press on a view
//     without items but with a contextmenu listener (View.lp) fires the
//     event, with an impact;
//   - pull to refresh (View.rf, the page patch's n) with UIRefreshControl:
//     it fires refresh, and the refreshed patch ends it;
//   - a drag (View.pan) with UIPanGestureRecognizer: pointerdown,
//     pointermove, pointerup and pointercancel, as Pointer Events;
//   - haptics (the haptic and vibrate patches): UIKit's feedback
//     generators, and Core Haptics for navigator.vibrate's patterns.

/// A swipe action or a context menu item (mobile.Action).
struct GestureAction: Equatable {
    var node = 0
    var label = ""
    var icon = ""
    var leading = false
    var destructive = false
    var disabled = false
    var color: [Double]?
    /// A context menu item's state: selected (checked), in a palette, and
    /// its section.
    var selected = false
    var palette = false
    var section = 0
    /// The submenu the item is in (0: the menu itself), and on a submenu
    /// its own id, from 1 (its node is 0).
    var parent = 0
    var submenu = 0

    /// The actions of View.sw: "side node label icon flags color" lines.
    static func swipes(_ spec: String) -> [GestureAction] {
        spec.split(separator: "\n").compactMap { line in
            let f = line.split(separator: "\t", omittingEmptySubsequences: false).map(String.init)
            guard f.count >= 6 else { return nil }
            let c = f[5].split(separator: " ").compactMap { Double($0) }
            return GestureAction(node: Int(f[1]) ?? 0, label: f[2], icon: f[3], leading: f[0] == "l",
                                 destructive: f[4].contains("d"), disabled: f[4].contains("o"), color: c.count == 4 ? c : nil)
        }
    }

    /// The title and items of View.cm: "node label icon flags section
    /// [submenu [id]]" lines, node 0 the title (section 0), a section's
    /// title, or with the flag m a submenu (see mobile/gestures.go).
    static func menu(_ spec: String) -> (String, [GestureAction]) {
        let (title, items, _) = menuSections(spec)
        return (title, items)
    }

    /// menuSections is menu with the sections' titles.
    static func menuSections(_ spec: String) -> (String, [GestureAction], [Int: String]) {
        var title = ""
        var heads: [Int: String] = [:]
        var items: [GestureAction] = []
        for line in spec.split(separator: "\n") {
            let f = line.split(separator: "\t", omittingEmptySubsequences: false).map(String.init)
            guard f.count >= 4 else { continue }
            let n = Int(f[0]) ?? 0
            let sec = f.count > 4 ? Int(f[4]) ?? 0 : 0
            let parent = f.count > 5 ? Int(f[5]) ?? 0 : 0
            if n == 0, f[3].contains("m"), f.count > 6 {
                // A submenu, before its items.
                items.append(GestureAction(label: f[1], icon: f[2], disabled: f[3].contains("o"), section: sec,
                                           parent: parent, submenu: Int(f[6]) ?? 0))
                continue
            }
            if n == 0 {
                if sec == 0 { title = f[1] } else { heads[sec] = f[1] }
                continue
            }
            items.append(GestureAction(node: n, label: f[1], icon: f[2], destructive: f[3].contains("d"), disabled: f[3].contains("o"),
                                       selected: f[3].contains("s"), palette: f[3].contains("p"), section: sec, parent: parent))
        }
        return (title, items, heads)
    }

    var image: UIKit.UIImage? {
        if icon.isEmpty { return nil }
        if let i = UIKit.UIImage(systemName: icon) { return i }
        // Not a symbol: its text, such as an emoji in a palette.
        return palette ? GestureAction.glyph(icon) : nil
    }

    /// glyph draws text, an emoji, as an image the size of a symbol in a
    /// menu's palette.
    static func glyph(_ text: String) -> UIKit.UIImage {
        let font = UIFont.systemFont(ofSize: 26)
        let s = (text as NSString).size(withAttributes: [.font: font])
        let size = CGSize(width: max(30, ceil(s.width)), height: max(30, ceil(s.height)))
        let img = UIGraphicsImageRenderer(size: size).image { _ in
            (text as NSString).draw(at: CGPoint(x: (size.width - s.width) / 2, y: (size.height - s.height) / 2), withAttributes: [.font: font])
        }
        // Drawn in its own colors, not tinted as a symbol.
        return img.withRenderingMode(.alwaysOriginal)
    }

    var background: UIColor {
        if let c = color { return UIColor(red: c[0], green: c[1], blue: c[2], alpha: c[3]) }
        return destructive ? .systemRed : .systemGray
    }
}

/// TernSwipe reveals a row's swipe actions under a horizontal drag: the
/// row slides, the actions show in the space it leaves, and they share
/// it as UIKit's swipe actions do. A full swipe performs the first one.
final class TernSwipe: NSObject, UIGestureRecognizerDelegate {
    weak var row: TernBox?
    weak var screen: TernScreen?
    private(set) var leading: [GestureAction] = []
    private(set) var trailing: [GestureAction] = []
    let pan = UIPanGestureRecognizer()
    /// How far the row is moved: negative shows the trailing actions.
    private(set) var offset: CGFloat = 0
    /// The side the tray shows: -1 trailing, 1 leading, 0 none.
    private var side: CGFloat = 0
    /// The row's x when it is closed.
    private var origin: CGFloat = 0
    private var start: CGFloat = 0
    private var full = false
    private var tray: UIView?
    private var buttons: [(button: UIButton, width: CGFloat)] = []
    private var shield: UIControl?
    private let impact = UIImpactFeedbackGenerator(style: .medium)

    init(row: TernBox, screen: TernScreen) {
        self.row = row
        self.screen = screen
        super.init()
        pan.addTarget(self, action: #selector(panned(_:)))
        pan.delegate = self
        row.addGestureRecognizer(pan)
    }

    var isOpen: Bool { tray != nil }

    func set(_ spec: String) {
        let all = GestureAction.swipes(spec)
        let l = all.filter(\.leading), t = all.filter { !$0.leading }
        if l != leading || t != trailing {
            close(animated: false)
            leading = l
            trailing = t
        }
    }

    func remove() {
        close(animated: false)
        row?.removeGestureRecognizer(pan)
    }

    // Only a drag that is more across than down, toward actions (or
    // back, when they show): the list keeps its vertical scrolling.
    func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        guard let row, g === pan else { return true }
        let v = pan.velocity(in: row)
        guard abs(v.x) > abs(v.y) * 1.2 else { return false }
        if isOpen { return true }
        return v.x < 0 ? !trailing.isEmpty : !leading.isEmpty
    }

    private func actions(_ side: CGFloat) -> [GestureAction] { side < 0 ? trailing : leading }

    /// The width the tray's actions take when the row stays open.
    private var openWidth: CGFloat { buttons.reduce(0) { $0 + $1.width } }

    @objc private func panned(_ p: UIPanGestureRecognizer) {
        guard let row, let parent = row.superview else { return }
        switch p.state {
        case .began:
            screen?.closeSwipes(except: self)
            if !isOpen { origin = row.frame.origin.x }
            row.layer.removeAllAnimations()
            start = offset
            impact.prepare()
        case .changed:
            var x = start + p.translation(in: parent).x
            if x < 0 && trailing.isEmpty || x > 0 && leading.isEmpty { x = 0 }
            // Past the row's width it resists, as a scroll view does.
            let w = row.bounds.width
            if abs(x) > w { x = (x < 0 ? -1 : 1) * (w + (abs(x) - w) * 0.2) }
            move(to: x)
        case .ended, .cancelled, .failed:
            guard offset != 0 else {
                tearDown()
                return
            }
            if p.state == .ended, full, let first = actions(side).first {
                perform(first)
                return
            }
            let v = p.velocity(in: parent).x
            let keep = p.state == .ended && (abs(v) > 500 ? v * side > 0 : abs(offset) > openWidth / 2)
            settle(keep ? side * openWidth : 0)
        default:
            break
        }
    }

    /// open shows a side's actions (-1 trailing, 1 leading), as a drag
    /// that is let go would: for scripts.
    func open(_ side: CGFloat) {
        guard let row, !actions(side).isEmpty else { return }
        screen?.closeSwipes(except: self)
        if !isOpen { origin = row.frame.origin.x }
        makeTray(side)
        settle(side * openWidth)
    }

    /// move puts the row at x from where it was, with the tray behind it,
    /// while the finger moves it.
    private func move(to x: CGFloat) {
        guard let row else { return }
        if x == 0 {
            offset = 0
            row.frame.origin.x = origin
            tearDown()
            return
        }
        let s: CGFloat = x < 0 ? -1 : 1
        if !isOpen || s != side { makeTray(s) }
        offset = x
        row.frame.origin.x = origin + x
        let isFull = abs(x) > max(row.bounds.width * 0.55, openWidth + 30)
        if isFull != full {
            full = isFull
            impact.impactOccurred()
            impact.prepare()
            UIView.animate(withDuration: 0.2) { self.layoutTray(x) }
        } else {
            layoutTray(x)
        }
    }

    private func makeTray(_ s: CGFloat) {
        tearDown()
        guard let row, let parent = row.superview else { return }
        side = s
        let t = UIView(frame: CGRect(x: origin, y: row.frame.minY, width: row.bounds.width, height: row.bounds.height))
        t.clipsToBounds = true
        t.layer.cornerRadius = row.layer.cornerRadius
        t.layer.maskedCorners = row.layer.maskedCorners
        parent.insertSubview(t, belowSubview: row)
        tray = t
        let font = UIFont.systemFont(ofSize: 15, weight: .medium)
        for a in actions(s) {
            var c = UIButton.Configuration.filled()
            c.baseBackgroundColor = a.background
            c.baseForegroundColor = .white
            c.cornerStyle = .fixed
            c.background.cornerRadius = 0
            c.image = a.image
            c.imagePlacement = .top
            c.imagePadding = 4
            // A short row shows the icon alone, as UIKit does.
            c.title = a.image == nil || row.bounds.height >= 56 ? a.label : nil
            c.titleLineBreakMode = .byTruncatingTail
            c.titleTextAttributesTransformer = UIConfigurationTextAttributesTransformer { t in
                var t = t
                t.font = font
                return t
            }
            let b = UIButton(configuration: c)
            b.accessibilityLabel = a.label
            b.isEnabled = !a.disabled
            b.clipsToBounds = true
            b.addAction(UIAction { [weak self] _ in self?.perform(a) }, for: .touchUpInside)
            let w = max(74, ceil((a.label as NSString).size(withAttributes: [.font: font]).width) + 28)
            t.addSubview(b)
            buttons.append((b, w))
        }
        // The first action is on top: a full swipe stretches it over the others.
        if let first = buttons.first?.button { t.bringSubviewToFront(first) }
        // While open, a tap on the row closes it rather than tapping it.
        let sh = UIControl(frame: row.bounds)
        sh.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        sh.addAction(UIAction { [weak self] _ in self?.settle(0) }, for: .touchUpInside)
        row.addSubview(sh)
        shield = sh
        screen?.openSwipe = self
    }

    /// layoutTray shares the space the row leaves at offset x between
    /// the buttons, in proportion to their widths, or gives all of it to
    /// the first on a full swipe. A side's first action is at its edge.
    private func layoutTray(_ x: CGFloat) {
        guard let tray else { return }
        let r = abs(x), w = tray.bounds.width, h = tray.bounds.height
        let total = max(1, openWidth)
        var edge: CGFloat = side < 0 ? w : 0
        for (i, b) in buttons.enumerated() {
            let share = full ? (i == 0 ? r : 0) : r * b.width / total
            b.button.frame = side < 0 ? CGRect(x: edge - share, y: 0, width: share, height: h) : CGRect(x: edge, y: 0, width: share, height: h)
            edge += side < 0 ? -share : share
        }
        if full, let first = buttons.first?.button {
            first.frame = side < 0 ? CGRect(x: w - r, y: 0, width: r, height: h) : CGRect(x: 0, y: 0, width: r, height: h)
        }
    }

    /// settle animates the row to x: open, or closed (0).
    func settle(_ x: CGFloat) {
        guard let row, isOpen else { return }
        full = false
        offset = x
        UIView.animate(withDuration: 0.32, delay: 0, usingSpringWithDamping: 0.92, initialSpringVelocity: 0,
                       options: [.allowUserInteraction, .beginFromCurrentState]) {
            row.frame.origin.x = self.origin + x
            self.layoutTray(x)
        } completion: { _ in
            if self.offset == 0 { self.tearDown() }
        }
    }

    /// perform runs an action: a destructive one slides the row out,
    /// others close it; then its element gets a click.
    private func perform(_ a: GestureAction) {
        guard let row, !a.disabled else { return }
        let node = a.node
        let host = screen?.host
        if a.destructive {
            full = true
            offset = side * row.bounds.width
            UIView.animate(withDuration: 0.22, delay: 0, options: [.curveEaseIn, .beginFromCurrentState]) {
                row.frame.origin.x = self.origin + self.offset
                self.layoutTray(self.offset)
            } completion: { _ in
                host?.send(node, "click")
                // The row may stay (the app kept it): back in place.
                self.close(animated: false)
            }
            return
        }
        full = false
        offset = 0
        UIView.animate(withDuration: 0.25, delay: 0, usingSpringWithDamping: 0.92, initialSpringVelocity: 0, options: [.beginFromCurrentState]) {
            row.frame.origin.x = self.origin
            self.layoutTray(0)
        } completion: { _ in
            self.tearDown()
            host?.send(node, "click")
        }
    }

    /// close puts the row back: at once, or animated.
    func close(animated: Bool) {
        guard isOpen else { return }
        if animated {
            settle(0)
            return
        }
        if let row {
            row.layer.removeAllAnimations()
            row.frame.origin.x = origin
        }
        offset = 0
        full = false
        tearDown()
    }

    private func tearDown() {
        tray?.removeFromSuperview()
        tray = nil
        buttons = []
        shield?.removeFromSuperview()
        shield = nil
        side = 0
        if screen?.openSwipe === self { screen?.openSwipe = nil }
    }
}

extension TernBox {
    /// dropGestures takes a pooled box's gestures off.
    func dropGestures() {
        swipe?.remove()
        swipe = nil
        if let m = menu { removeInteraction(m) }
        menu = nil
        menuSpec = ""
        press = false
        if let d = drag { removeGestureRecognizer(d) }
        drag = nil
        dropReorder()
    }
}

extension TernScreen: UIContextMenuInteractionDelegate {
    /// gestures gives a view the gestures its spec asks for.
    func gestures(_ v: UIView, _ s: ViewSpec) {
        if let sc = v as? TernScroll {
            refresh(sc, s.rf ?? 0)
            return
        }
        guard let b = v as? TernBox, !b.isRect else { return }
        reorder(b, s)
        // Swipe actions.
        let sw = s.sw ?? ""
        if !sw.isEmpty {
            if b.swipe == nil { b.swipe = TernSwipe(row: b, screen: self) }
            b.swipe?.set(sw)
            b.isUserInteractionEnabled = true
        } else if let old = b.swipe {
            old.remove()
            b.swipe = nil
        }
        // The context menu, or a long press without one.
        b.menuSpec = s.cm ?? ""
        b.press = s.lp ?? false
        if !b.menuSpec.isEmpty || b.press {
            if b.menu == nil {
                let i = UIContextMenuInteraction(delegate: self)
                b.addInteraction(i)
                b.menu = i
            }
            b.isUserInteractionEnabled = true
        } else if let i = b.menu {
            b.removeInteraction(i)
            b.menu = nil
        }
        // A drag.
        if s.pan == true {
            if b.drag == nil {
                let g = UIPanGestureRecognizer(target: self, action: #selector(dragged(_:)))
                g.maximumNumberOfTouches = 1
                b.addGestureRecognizer(g)
                b.drag = g
            }
            b.isUserInteractionEnabled = true
        } else if let g = b.drag {
            b.removeGestureRecognizer(g)
            b.drag = nil
        }
    }

    // MARK: Swipe actions

    /// closeSwipes closes the open swipe actions but those of keep.
    func closeSwipes(except keep: TernSwipe? = nil) {
        if let o = openSwipe, o !== keep { o.close(animated: true) }
    }

    /// closeSwipe closes open swipe actions before a patch that moves
    /// views around them or changes the row.
    func closeSwipe(for p: Patch) {
        guard let o = openSwipe, let row = o.row else { return }
        switch p.op {
        case "shift", "move", "del", "page":
            o.close(animated: false)
        case "set", "add":
            if p.k == row.key { o.close(animated: false) }
        default:
            break
        }
    }

    public func scrollViewWillBeginDragging(_ sv: UIScrollView) {
        closeSwipes()
    }

    /// swipeRow returns the swipe actions of the row that shows text.
    func swipeRow(showing text: String) -> TernSwipe? {
        for l in ordered(TernLabel.self) where l.text?.trimmingCharacters(in: .whitespaces) == text {
            var v: UIView? = l
            while let c = v, c !== page {
                if let sw = (c as? TernBox)?.swipe { return sw }
                v = c.superview
            }
        }
        return nil
    }

    // MARK: Context menus

    public func contextMenuInteraction(_ i: UIContextMenuInteraction, configurationForMenuAtLocation location: CGPoint) -> UIContextMenuConfiguration? {
        guard let b = i.view as? TernBox else { return nil }
        closeSwipes()
        if b.press { firePress(b, at: i.location(in: b)) }
        // The event may have changed the items: they are read now.
        let (title, items, heads) = GestureAction.menuSections(b.menuSpec)
        if items.isEmpty {
            if b.press { UIImpactFeedbackGenerator(style: .medium).impactOccurred() }
            return nil
        }
        return UIContextMenuConfiguration(identifier: nil, previewProvider: nil) { [weak self] _ in
            self?.contextMenu(title, items, heads)
        }
    }

    /// contextMenu builds a context menu's UIMenu: its sections inline,
    /// parted by lines, a section's title over it, a palette's items side
    /// by side as icons (iOS 17; before, an inline section), and a
    /// submenu as a child UIMenu with its title and symbol.
    func contextMenu(_ title: String, _ all: [GestureAction], _ heads: [Int: String]) -> UIMenu {
        let items = all.filter { $0.parent == 0 }
        func element(_ a: GestureAction) -> UIMenuElement {
            guard a.submenu > 0 else { return action(a) }
            return UIMenu(title: a.label, image: a.image, children: all.filter { $0.parent == a.submenu }.map(element))
        }
        func action(_ a: GestureAction) -> UIAction {
            var attrs: UIMenuElement.Attributes = []
            if a.destructive { attrs.insert(.destructive) }
            if a.disabled { attrs.insert(.disabled) }
            // A palette shows images: its label goes to VoiceOver.
            let img = a.image
            let u = UIAction(title: a.palette && img != nil ? "" : a.label, image: img, attributes: attrs,
                             state: a.selected ? .on : .off) { [weak self] _ in self?.host?.send(a.node, "click") }
            if a.palette { u.accessibilityLabel = a.label }
            return u
        }
        var sections: [[GestureAction]] = []
        for a in items {
            if let last = sections.last?.last, last.section == a.section { sections[sections.count - 1].append(a) } else { sections.append([a]) }
        }
        if sections.count == 1, !(sections[0].first?.palette ?? false), heads.isEmpty {
            return UIMenu(title: title, children: sections[0].map(element))
        }
        let children: [UIMenuElement] = sections.map { sec in
            let head = heads[sec[0].section] ?? ""
            var opts: UIMenu.Options = [.displayInline]
            if sec[0].palette, #available(iOS 17.0, *) { opts.insert(.displayAsPalette) }
            return UIMenu(title: head, options: opts, children: sec.map(element))
        }
        return UIMenu(title: title, children: children)
    }

    /// firePress fires contextmenu for a long press at `at` in b: on the
    /// element under the finger, from which it bubbles up to the box that
    /// listens, as in a browser (a chat's bubble in its thread, not the
    /// thread). The press isn't also a tap when the finger lifts: the taps
    /// under it and the box's own stop recognizing this touch.
    func firePress(_ b: TernBox, at: CGPoint) {
        let p = b.convert(at, to: view)
        let inset = pageInset
        var v: UIView? = b.hitTest(at, with: nil)
        while let c = v, c !== b, !((c as? TernView).map { $0.node != 0 } ?? false) { v = c.superview }
        let target = (v as? TernView)?.node ?? b.node
        host?.send(target, "contextmenu", ["clientX": p.x - inset.left, "clientY": p.y - inset.top, "button": 2, "pointerType": "touch"])
        var t: UIView? = v ?? b
        while let c = t {
            for g in c.gestureRecognizers ?? [] where g is UITapGestureRecognizer && g.isEnabled {
                g.isEnabled = false
                g.isEnabled = true
            }
            if c === b { break }
            t = c.superview
        }
    }

    /// pressRow long-presses the text Text, as a finger would, for a
    /// script's press step: the box around it that has a context menu or
    /// listens to contextmenu fires it on the text's element. Its native
    /// menu's items, if any, are returned (a script can't open a UIMenu).
    func pressRow(showing text: String) -> [String]? {
        // The label that reads the text, else one that holds it, as a
        // bubble whose text runs on into "(edited)", else an image whose
        // description (alt) holds it.
        func spaced(_ s: String) -> String { s.split(whereSeparator: \.isWhitespace).joined(separator: " ") }
        let want = spaced(text)
        let labels = ordered(TernLabel.self)
        let exact = labels.filter { spaced($0.text ?? "") == want }
        let holding = labels.filter { spaced($0.text ?? "") != want && spaced($0.text ?? "").contains(want) }
        let images: [UIView] = ordered(TernImage.self).filter { spaced($0.accessibilityLabel ?? "").contains(want) }
        for l in (exact + holding) as [UIView] + images {
            var v: UIView? = l
            while let c = v, c !== page {
                if let b = c as? TernBox, b.press || !b.menuSpec.isEmpty {
                    // Into view first, as a finger needs it: the thread or
                    // the page scrolls to it.
                    var s: UIView? = l.superview
                    while let sv = s {
                        if let sc = sv as? UIScrollView { sc.scrollRectToVisible(l.convert(l.bounds, to: sc), animated: false) }
                        s = sv.superview
                    }
                    view.layoutIfNeeded()
                    if b.press { firePress(b, at: l.convert(CGPoint(x: l.bounds.midX, y: l.bounds.midY), to: b)) }
                    return GestureAction.menu(b.menuSpec).1.map(\.label)
                }
                v = c.superview
            }
        }
        return nil
    }

    public func contextMenuInteraction(_ i: UIContextMenuInteraction, configuration: UIContextMenuConfiguration, highlightPreviewForItemWithIdentifier identifier: any NSCopying) -> UITargetedPreview? {
        preview(i)
    }

    public func contextMenuInteraction(_ i: UIContextMenuInteraction, configuration: UIContextMenuConfiguration, dismissalPreviewForItemWithIdentifier identifier: any NSCopying) -> UITargetedPreview? {
        preview(i)
    }

    /// preview lifts the row with its own rounded corners.
    private func preview(_ i: UIContextMenuInteraction) -> UITargetedPreview? {
        guard let v = i.view, v.window != nil else { return nil }
        let p = UIPreviewParameters()
        p.visiblePath = UIBezierPath(roundedRect: v.bounds, cornerRadius: v.layer.cornerRadius)
        return UITargetedPreview(view: v, parameters: p)
    }

    // MARK: Pull to refresh

    private func refresh(_ sc: UIScrollView, _ node: Int) {
        if let t = sc as? TernScroll { t.refreshNode = node }
        if node != 0 {
            // A Mac refreshes with ⌘R (TernHostController's key commands):
            // UIKit throws for a UIRefreshControl in the Mac idiom.
            if TernMac.isMac {
            } else if sc.refreshControl == nil {
                let rc = UIRefreshControl()
                rc.addTarget(self, action: #selector(pulled(_:)), for: .valueChanged)
                sc.refreshControl = rc
            }
            // A nested scroll view whose content fits does not take a pan
            // (TernPageScroll leaves the pull to it): a point more does.
            if sc is TernScroll, sc.contentSize.height <= sc.bounds.height { sc.contentSize.height = sc.bounds.height + 1 }
        } else if let rc = sc.refreshControl {
            if rc.isRefreshing { rc.endRefreshing() }
            sc.refreshControl = nil
        }
        if let t = sc as? TernScroll { t.bounceAsStyled() } else { pageBounce() }
    }

    /// pageBounce makes the page scroll and bounce as its CSS says
    /// (the page patch's type): only when it is taller than the screen,
    /// or with pull to refresh; never past its ends with
    /// overscroll-behavior: none; not at all with overflow-y: hidden on
    /// <html> or <body>.
    func pageBounce() {
        scroll.isScrollEnabled = pageScrolls != "hidden"
        scroll.bounces = pageScrolls != "none" || pageRefresh != 0
        scroll.alwaysBounceVertical = pageRefresh != 0 && pageScrolls != "hidden"
        scroll.alwaysBounceHorizontal = false
    }

    /// canRefresh reports whether the page or a scroll view in it has pull
    /// to refresh.
    var canRefresh: Bool { refreshTarget != nil }

    /// refreshTarget is the node the page's refresh fires on, else the
    /// first scroll view's with one.
    private var refreshTarget: Int? {
        if pageRefresh != 0 { return pageRefresh }
        return ordered(TernScroll.self).first { $0.refreshNode != 0 }?.refreshNode
    }

    /// refreshPage gives the page pull to refresh, firing on node.
    func refreshPage(_ node: Int) {
        pageRefresh = node
        refresh(scroll, node)
    }

    @objc private func pulled(_ rc: UIRefreshControl) {
        let sv = rc.superview as? UIScrollView
        let node = (sv as? TernScroll)?.refreshNode ?? (sv === scroll ? pageRefresh : 0)
        guard node != 0 else {
            rc.endRefreshing()
            return
        }
        closeSwipes()
        refreshing[node] = rc
        host?.send(node, "refresh")
    }

    /// endRefresh stops the spinner of the refresh that fired on node.
    func endRefresh(_ node: Int) {
        guard let rc = refreshing.removeValue(forKey: node) else { return }
        rc.endRefreshing()
        // Back to the top, if a script (or UIKit) left the content pulled down.
        if let sv = rc.superview as? UIScrollView, !sv.isDragging {
            let top = -sv.adjustedContentInset.top
            if sv.contentOffset.y < top { sv.setContentOffset(CGPoint(x: sv.contentOffset.x, y: top), animated: true) }
        }
    }

    /// pullToRefresh starts the first refresh control, as a pull would:
    /// for scripts.
    func pullToRefresh() -> Bool {
        if TernMac.isMac {
            // No refresh control: the refresh fires at once (⌘R).
            guard let node = refreshTarget, refreshing[node] == nil else { return false }
            closeSwipes()
            host?.send(node, "refresh")
            return true
        }
        let all: [UIScrollView] = [scroll] + ordered(TernScroll.self)
        guard let sv = all.first(where: { $0.refreshControl != nil }), let rc = sv.refreshControl else { return false }
        rc.beginRefreshing()
        sv.setContentOffset(CGPoint(x: sv.contentOffset.x, y: sv.contentOffset.y - rc.frame.height), animated: true)
        rc.sendActions(for: .valueChanged)
        return true
    }

    // MARK: Drags

    @objc private func dragged(_ g: UIPanGestureRecognizer) {
        guard let b = g.view as? TernBox else { return }
        let inset = pageInset
        let p = g.location(in: view)
        let t = CACurrentMediaTime() * 1000
        func send(_ type: String, _ at: CGPoint) {
            host?.send(b.node, type, ["clientX": at.x - inset.left, "clientY": at.y - inset.top, "pointerId": 1,
                                      "pointerType": "touch", "isPrimary": true, "button": 0, "buttons": type == "pointerup" ? 0 : 1,
                                      "timeStamp": t])
        }
        switch g.state {
        case .began:
            closeSwipes()
            let d = g.translation(in: view)
            send("pointerdown", CGPoint(x: p.x - d.x, y: p.y - d.y))
            send("pointermove", p)
        case .changed:
            send("pointermove", p)
        case .ended:
            send("pointerup", p)
        case .cancelled, .failed:
            send("pointercancel", p)
        default:
            break
        }
    }
}

/// TernFeedback plays haptic feedback (@ternkit/tern/device's haptics)
/// with UIKit's feedback generators, and navigator.vibrate's patterns with
/// Core Haptics. Devices without haptics (the Simulator) play nothing.
final class TernFeedback {
    private var engine: CHHapticEngine?
    private var player: CHHapticPatternPlayer?

    func play(_ kind: String) {
        switch kind {
        case "light": UIImpactFeedbackGenerator(style: .light).impactOccurred()
        case "medium": UIImpactFeedbackGenerator(style: .medium).impactOccurred()
        case "heavy": UIImpactFeedbackGenerator(style: .heavy).impactOccurred()
        case "selection": UISelectionFeedbackGenerator().selectionChanged()
        case "success": UINotificationFeedbackGenerator().notificationOccurred(.success)
        case "warning": UINotificationFeedbackGenerator().notificationOccurred(.warning)
        case "error": UINotificationFeedbackGenerator().notificationOccurred(.error)
        default: break
        }
    }

    /// vibrate plays a pattern: milliseconds on, off, on, …; "" stops.
    func vibrate(_ pattern: String) {
        try? player?.stop(atTime: CHHapticTimeImmediate)
        player = nil
        let ms = pattern.split(separator: ",").compactMap { Double($0) }
        guard ms.contains(where: { $0 > 0 }), CHHapticEngine.capabilitiesForHardware().supportsHaptics else { return }
        do {
            if engine == nil {
                let e = try CHHapticEngine()
                e.isAutoShutdownEnabled = true
                e.resetHandler = { [weak self] in self?.engine = nil }
                engine = e
            }
            guard let engine else { return }
            try engine.start()
            var events: [CHHapticEvent] = []
            var at = 0.0
            for (i, d) in ms.enumerated() {
                if i % 2 == 0, d > 0 {
                    events.append(CHHapticEvent(eventType: .hapticContinuous, parameters: [
                        CHHapticEventParameter(parameterID: .hapticIntensity, value: 1),
                        CHHapticEventParameter(parameterID: .hapticSharpness, value: 0.5),
                    ], relativeTime: at, duration: d / 1000))
                }
                at += d / 1000
            }
            let p = try engine.makePlayer(with: CHHapticPattern(events: events, parameters: []))
            try p.start(atTime: CHHapticTimeImmediate)
            player = p
        } catch {
            player = nil
        }
    }
}

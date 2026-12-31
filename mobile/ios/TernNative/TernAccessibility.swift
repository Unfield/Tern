import Ternnative
import UIKit

// Accessibility (mobile's a11y.go and live.go): Go works out each view's
// role, name, states, value and hint from the elements, and this maps
// them to UIKit's accessibility for VoiceOver. Nothing here knows a
// component. Experimental.

/// A view's accessibility flags (mobile.View.AX).
struct AXFlags: OptionSet {
    let rawValue: Int
    static let element = AXFlags(rawValue: 1)
    static let hidden = AXFlags(rawValue: 2)
    static let modal = AXFlags(rawValue: 4)
    static let checked = AXFlags(rawValue: 8)
    static let mixed = AXFlags(rawValue: 16)
    static let selected = AXFlags(rawValue: 32)
    static let expanded = AXFlags(rawValue: 64)
    static let collapsed = AXFlags(rawValue: 128)
    static let pressed = AXFlags(rawValue: 256)
    static let toggle = AXFlags(rawValue: 512)
    static let disabled = AXFlags(rawValue: 1024)
    static let invalid = AXFlags(rawValue: 2048)
    static let required = AXFlags(rawValue: 4096)
    static let current = AXFlags(rawValue: 8192)
    static let adjustable = AXFlags(rawValue: 16384)
    static let vertical = AXFlags(rawValue: 32768)
    static let landmark = AXFlags(rawValue: 65536)
}

extension TernScreen {
    /// accessibility gives v what VoiceOver reads of its spec. Views are
    /// reused, so it sets every property each time.
    func accessibility(_ v: UIView, _ s: ViewSpec) {
        let ax = AXFlags(rawValue: s.ax ?? 0)
        let hidden = ax.contains(.hidden)
        if v.accessibilityElementsHidden != hidden { v.accessibilityElementsHidden = hidden }
        v.accessibilityViewIsModal = ax.contains(.modal)
        if let l = v as? TernLabel {
            // A run of text: read unless it is part of an element (the
            // element hides it) or a label read as its field's name.
            l.isAccessibilityElement = !hidden && !(s.s ?? "").trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
            return
        }
        let role = s.role ?? ""
        let label = (s.a11y ?? "").isEmpty ? nil : s.a11y
        // UIKit has no required state: VoiceOver reads it in the hint,
        // after the name, the value and the traits.
        var hint = (s.ad ?? "").isEmpty ? nil : s.ad
        if ax.contains(.required) { hint = hint.map { "Required. " + $0 } ?? "Required" }
        // Nor an invalid state (aria-invalid, or a field a blocked
        // submit marked): read first in the hint.
        if ax.contains(.invalid) { hint = hint.map { "Invalid. " + $0 } ?? "Invalid" }
        switch v {
        case let b as TernBox:
            b.screen = self
            b.adjustable = ax.contains(.adjustable)
            b.vertical = ax.contains(.vertical)
            b.activates = s.tap == true
            let element = ax.contains(.element) && !hidden
            b.isAccessibilityElement = element
            b.accessibilityLabel = label
            b.accessibilityHint = element ? hint : nil
            b.accessibilityValue = element ? value(role, ax, s) : nil
            b.accessibilityTraits = element ? traits(role, ax) : (role == "tablist" ? .tabBar : [])
            heading(b, element && role == "heading" ? s.lv ?? 0 : 0, label)
            b.accessibilityContainerType = element ? .none : container(role, label != nil)
            if !element { landmark(b, ax, role, label) }
            expanded(b, ax)
        case let sc as TernScroll:
            sc.accessibilityLabel = label
            sc.accessibilityContainerType = container(role, label != nil)
            landmark(sc, ax, role, label)
        case let b as TernButton:
            b.accessibilityLabel = label
            b.accessibilityHint = hint
            b.accessibilityValue = value(role, ax, s)
            b.accessibilityTraits = traits(role.isEmpty ? "button" : role, ax)
            expanded(b, ax)
        case let img as TernImage:
            img.isAccessibilityElement = label != nil && !hidden
            img.accessibilityLabel = label
            img.accessibilityHint = hint
            img.accessibilityTraits = s.tap == true ? [.image, .link] : .image
        case let w as TernWebView:
            // A container named by the iframe's title: VoiceOver reads
            // the page inside it.
            w.accessibilityLabel = label
        case is TernField, is TernTextArea:
            // UIKit reads the value and the kind; the label is the name.
            v.accessibilityLabel = label
            v.accessibilityHint = hint
        case let c as TernCheck:
            c.accessibilityLabel = label
            c.accessibilityHint = hint
            c.accessibilityTraits = traits(c.radio ? "radio" : "checkbox", ax)
            c.accessibilityValue = value(c.radio ? "radio" : "checkbox", ax, s)
        case is TernSwitch, is TernSlider, is TernDate, is TernSelect, is TernFileButton, is TernColor:
            if let label { v.accessibilityLabel = label }
            v.accessibilityHint = hint
        default:
            break
        }
    }

    /// traits maps a role and states to UIKit's traits.
    private func traits(_ role: String, _ ax: AXFlags) -> UIAccessibilityTraits {
        var t: UIAccessibilityTraits = []
        switch role {
        case "button", "menuitem", "combobox", "option", "tab", "treeitem":
            t.insert(.button)
        case "checkbox", "switch", "menuitemcheckbox":
            t.formUnion([.button, .toggleButton])
        case "radio", "menuitemradio":
            t.insert(.button)
            if ax.contains(.checked) { t.insert(.selected) }
        case "link":
            t.insert(.link)
        case "heading":
            t.insert(.header)
        case "image":
            t.insert(.image)
        case "slider":
            t.insert(.adjustable)
        case "searchbox":
            t.insert(.searchField)
        case "progressbar":
            t.insert(.updatesFrequently)
        case "text", "alert", "status", "log", "note", "listitem", "row", "cell", "columnheader", "rowheader", "term":
            t.insert(.staticText)
        default:
            break
        }
        if ax.contains(.toggle) { t.formUnion([.button, .toggleButton]) }
        if ax.contains(.selected) || ax.contains(.current) { t.insert(.selected) }
        if ax.contains(.disabled) { t.insert(.notEnabled) }
        return t
    }

    /// value is what VoiceOver reads after the name and the traits: a
    /// toggle's state (1 and 0, which it reads as on and off), a slider's
    /// or progress bar's value, a combobox's choice.
    private func value(_ role: String, _ ax: AXFlags, _ s: ViewSpec) -> String? {
        if let v = s.av, !v.isEmpty { return v }
        switch role {
        case "checkbox", "switch", "menuitemcheckbox":
            if ax.contains(.mixed) { return "2" }
            return ax.contains(.checked) ? "1" : "0"
        default:
            break
        }
        if ax.contains(.toggle) { return ax.contains(.pressed) ? "1" : "0" }
        return nil
    }

    /// landmark makes a landmark a landmark container, which VoiceOver's
    /// rotor (Landmarks) moves between; without a name it is read by its
    /// role, as Safari's VoiceOver does.
    private func landmark(_ v: UIView, _ ax: AXFlags, _ role: String, _ label: String?) {
        guard ax.contains(.landmark) else { return }
        v.accessibilityContainerType = .landmark
        if label == nil { v.accessibilityLabel = Self.landmarkNames[role] }
    }

    private static let landmarkNames = ["banner": "banner", "navigation": "navigation", "main": "main", "complementary": "complementary",
                                        "contentinfo": "content information", "search": "search", "region": "region", "form": "form"]

    /// container is how VoiceOver groups a container's elements: a list
    /// (it says where the list starts and ends), or a named group.
    private func container(_ role: String, _ named: Bool) -> UIAccessibilityContainerType {
        switch role {
        case "list", "listbox", "menu", "menubar", "tree", "radiogroup":
            return .list
        case "group", "region", "navigation", "form", "search", "toolbar", "tablist", "dialog", "alertdialog", "main", "complementary", "table", "grid":
            return named ? .semanticGroup : .none
        default:
            return .none
        }
    }

    /// heading gives a heading its level. VoiceOver's rotor moves by the
    /// header trait; UIKit has no heading level for a view, so the level
    /// is the value ("Fields, heading, level 2", where Safari reads
    /// "heading level 2, Fields") and the label carries it as the
    /// accessibility text attribute too.
    private func heading(_ v: UIView, _ level: Int, _ label: String?) {
        guard level > 0, let label else {
            if v.accessibilityAttributedLabel?.attribute(.accessibilityTextHeadingLevel, at: 0, effectiveRange: nil) != nil {
                v.accessibilityAttributedLabel = nil
                v.accessibilityLabel = label
            }
            return
        }
        if v.accessibilityValue == nil { v.accessibilityValue = "level \(level)" }
        if !label.isEmpty {
            v.accessibilityAttributedLabel = NSAttributedString(string: label, attributes: [.accessibilityTextHeadingLevel: level])
        }
    }

    private func expanded(_ v: UIView, _ ax: AXFlags) {
        if #available(iOS 18.0, *) {
            v.accessibilityExpandedStatus = ax.contains(.expanded) ? .expanded : ax.contains(.collapsed) ? .collapsed : .unsupported
        }
    }

    /// axAction is what VoiceOver asks of a box: activate (a double tap)
    /// clicks it; increment and decrement press the arrow keys, as a
    /// browser does for an ARIA slider.
    func axAction(_ b: TernBox, _ action: String) -> Bool {
        switch action {
        case "activate":
            guard b.activates else { return false }
            host?.send(b.node, "click")
            return true
        case "increment", "decrement":
            let up = action == "increment"
            let key = b.vertical ? (up ? "ArrowUp" : "ArrowDown") : (up ? "ArrowRight" : "ArrowLeft")
            host?.send(b.node, "keydown", ["key": key, "code": key])
            host?.send(b.node, "keyup", ["key": key, "code": key])
            return true
        default:
            return false
        }
    }

    /// accessibilityFocus moves VoiceOver to v, or to the first element
    /// in it.
    func accessibilityFocus(_ v: UIView) {
        guard UIAccessibility.isVoiceOverRunning || host?.verbose == true else { return }
        let target = firstElement(v) ?? v
        if host?.verbose == true {
            host?.log("focus \((v as? TernView)?.key ?? "?"): \(target.accessibilityLabel ?? String(describing: type(of: target)))")
        }
        // After this pass's views are laid out.
        DispatchQueue.main.async {
            UIAccessibility.post(notification: .layoutChanged, argument: target)
        }
    }

    private func firstElement(_ v: UIView) -> UIView? {
        if v.accessibilityElementsHidden || v.isHidden { return nil }
        if v.isAccessibilityElement { return v }
        let kids = v.subviews.sorted { a, b in a.frame.minY != b.frame.minY ? a.frame.minY < b.frame.minY : a.frame.minX < b.frame.minX }
        for c in kids {
            if let e = firstElement(c) { return e }
        }
        return nil
    }
}

extension TernHostController {
    /// announce has VoiceOver say text: a live region's change (mobile's
    /// live.go). A polite one waits for what VoiceOver is saying.
    func announce(_ text: String, assertive: Bool) {
        if verbose { log("announce \(assertive ? "assertive" : "polite"): \(text)") }
        guard UIAccessibility.isVoiceOverRunning else { return }
        let s = NSAttributedString(string: text, attributes: [.accessibilitySpeechQueueAnnouncement: !assertive])
        UIAccessibility.post(notification: .announcement, argument: s)
    }

    /// textScale is the phone's text size as a factor of the default:
    /// what Dynamic Type makes of the body style's 17 points.
    static var textScale: Double {
        let traits = UITraitCollection(preferredContentSizeCategory: UIApplication.shared.preferredContentSizeCategory)
        return Double(UIFontMetrics(forTextStyle: .body).scaledValue(for: 17, compatibleWith: traits) / 17)
    }

    /// preferences tells Go the accessibility settings CSS sees: the text
    /// size, reduced motion and more contrast.
    @discardableResult
    func preferences() -> String {
        TernnativeSetPreferences(Self.textScale, UIAccessibility.isReduceMotionEnabled, UIAccessibility.isDarkerSystemColorsEnabled)
    }

    /// watchPreferences lays the app out again when a setting changes.
    func watchPreferences() {
        for name in [UIContentSizeCategory.didChangeNotification, UIAccessibility.reduceMotionStatusDidChangeNotification,
                     UIAccessibility.darkerSystemColorsStatusDidChangeNotification]
        {
            NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { [weak self] _ in
                self?.preferencesChanged()
            }
        }
    }
}

extension TernHostController {
    /// axRoot is what VoiceOver reads: a presented sheet or alert, else
    /// the window.
    var axRoot: UIView? {
        var vc: UIViewController = self
        while let p = vc.presentedViewController, !p.isBeingDismissed { vc = p }
        return vc === self ? view.window : vc.view
    }

    /// axElements lists the accessibility elements under v in the order
    /// VoiceOver moves through them (top to bottom, then left to right),
    /// skipping hidden subtrees and, with a modal view, its siblings.
    static func axElements(_ v: UIView) -> [UIView] {
        var out: [UIView] = []
        func walk(_ v: UIView) {
            if v.isHidden || v.alpha < 0.01 || v.accessibilityElementsHidden { return }
            // UIKit makes text fields and text areas elements only once its
            // accessibility bundles are loaded: a script can be earlier.
            if v.isAccessibilityElement || v is UITextView || v is UITextField {
                out.append(v)
                return
            }
            var kids = v.subviews
            if let modal = kids.last(where: { $0.accessibilityViewIsModal && !$0.isHidden }) { kids = [modal] }
            for c in kids { walk(c) }
        }
        walk(v)
        func y(_ v: UIView) -> CGRect { v.convert(v.bounds, to: nil) }
        return out.sorted { a, b in
            let ra = y(a), rb = y(b)
            return abs(ra.minY - rb.minY) > 2 ? ra.minY < rb.minY : ra.minX < rb.minX
        }
    }

    /// axValue is e's value; for a field its text, which UIKit gives as
    /// the value only once its accessibility bundles are loaded.
    static func axValue(_ e: UIView) -> String {
        if let v = e.accessibilityValue, !v.isEmpty { return v }
        if let f = e as? UITextField { return f.isSecureTextEntry ? "" : f.text ?? "" }
        return (e as? UITextView)?.text ?? ""
    }

    /// axDump describes what VoiceOver reads under v, one element a line.
    static func axDump(_ v: UIView) -> String {
        let names: [(UIAccessibilityTraits, String)] = [
            (.button, "button"), (.link, "link"), (.header, "header"), (.image, "image"), (.selected, "selected"),
            (.notEnabled, "disabled"), (.adjustable, "adjustable"), (.staticText, "text"), (.searchField, "search"),
            (.toggleButton, "toggle"), (.updatesFrequently, "updates"), (.tabBar, "tabbar"),
        ]
        return axElements(v).map { e in
            var line = "\"\(e.accessibilityLabel ?? "")\""
            let t = names.filter { e.accessibilityTraits.contains($0.0) }.map(\.1)
            if !t.isEmpty { line += " [" + t.joined(separator: " ") + "]" }
            let val = axValue(e)
            if !val.isEmpty { line += " value=\(val)" }
            if let h = e.accessibilityHint, !h.isEmpty { line += " hint=\(h)" }
            if #available(iOS 18.0, *), e.accessibilityExpandedStatus != .unsupported {
                line += e.accessibilityExpandedStatus == .expanded ? " expanded" : " collapsed"
            }
            line += " <\(type(of: e))>"
            return line
        }.joined(separator: "\n") + landmarkDump(v)
    }

    /// landmarkDump lists the landmarks under v, as VoiceOver's rotor
    /// offers them, in order.
    static func landmarkDump(_ v: UIView) -> String {
        var out: [String] = []
        func walk(_ v: UIView) {
            if v.isHidden || v.accessibilityElementsHidden { return }
            if v.accessibilityContainerType == .landmark { out.append(v.accessibilityLabel ?? "") }
            for c in v.subviews { walk(c) }
        }
        walk(v)
        return out.isEmpty ? "" : "\nlandmarks: " + out.joined(separator: " | ")
    }

    /// axReads reports whether an element under v reads text: its label
    /// or value contains it (script steps expect and absent).
    static func axReads(_ v: UIView, _ text: String) -> Bool {
        axElements(v).contains { e in
            (e.accessibilityLabel ?? "").contains(text) || axValue(e).contains(text)
        }
    }

    /// axElement finds the element read as label under v.
    static func axElement(_ v: UIView, _ label: String) -> UIView? {
        axElements(v).first { $0.accessibilityLabel == label }
    }
}

extension TernScreen {
    /// trapModal keeps VoiceOver in an open modal dialog: VoiceOver skips
    /// the siblings of a view that is accessibilityViewIsModal, so the
    /// dialog's layer box, the overlay that holds it, and the bars are
    /// marked too. With no modal dialog open it undoes that.
    func trapModal() {
        guard let o = screenOverlay else { return }
        var modal: UIView?
        for box in o.subviews.reversed() where !box.isHidden {
            if hasModal(box) { modal = box; break }
        }
        if !o.accessibilityViewIsModal, modal == nil { return }
        for box in o.subviews { box.accessibilityViewIsModal = box === modal }
        o.accessibilityViewIsModal = modal != nil
        navigationController?.navigationBar.accessibilityElementsHidden = modal != nil
        tabBarController?.tabBar.accessibilityElementsHidden = modal != nil
    }

    private func hasModal(_ v: UIView) -> Bool {
        for c in v.subviews where !c.isHidden {
            // accessibility(_:_:) marks the dialog's own view.
            if c.accessibilityViewIsModal || hasModal(c) { return true }
        }
        return false
    }
}

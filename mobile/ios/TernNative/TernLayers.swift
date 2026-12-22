import Foundation
import UIKit

// The top layer (mobile's layers.go): modal dialogs as sheets or alerts,
// popovers above the page. Experimental.

/// A layer's views: the element at its top left.
final class TernLayerBox: UIView, TernView {
    var key = ""
    var node = 0
    /// Taps go through it: a tooltip, a toast region.
    var pass = false
    /// A tap outside it closes it.
    var dismissOutside = false
    /// A tap outside it goes on below, and it hears of it (a field's list).
    var passOutside = false
    /// VoiceOver's escape (a two-finger scrub) closes it as a tap outside does.
    var onEscape: ((TernLayerBox) -> Void)?

    override func accessibilityPerformEscape() -> Bool {
        guard dismissOutside, let onEscape else { return false }
        onEscape(self)
        return true
    }

    override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        if pass { return nil }
        if let v = super.hitTest(point, with: event) { return v }
        // Children may lie outside the box, as in TernBox.
        for s in subviews.reversed() {
            if let v = s.hitTest(convert(point, to: s), with: event) { return v }
        }
        return nil
    }
}

/// The popovers above a screen or a sheet. Taps outside a popover that
/// closes on them close it; other taps go to what is below. A tap
/// outside a field's list goes below too, and the list hears of it.
final class TernOverlay: UIView {
    var onOutside: ((TernLayerBox) -> Void)?
    /// A tap outside a field's list: the list, and the element under the
    /// finger (0: none).
    var onPassOutside: ((TernLayerBox, Int) -> Void)?

    override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        for s in subviews.reversed() {
            if let v = s.hitTest(convert(point, to: s), with: event) { return v }
        }
        if event?.type == .touches, !pendingPass {
            let lists = subviews.compactMap { $0 as? TernLayerBox }.filter { $0.passOutside }
            if !lists.isEmpty {
                pendingPass = true
                let at = elementBelow(point, with: event)
                DispatchQueue.main.async { [weak self] in
                    self?.pendingPass = false
                    for l in lists { self?.onPassOutside?(l, at) }
                }
            }
        }
        // Outside every popover: the top one that closes on it does, and
        // the tap ends there, as a press outside a menu does.
        if let top = subviews.reversed().compactMap({ $0 as? TernLayerBox }).first(where: { $0.dismissOutside }) {
            if event?.type == .touches, !pendingOutside {
                pendingOutside = true
                DispatchQueue.main.async { [weak self] in
                    self?.pendingOutside = false
                    self?.onOutside?(top)
                }
            }
            return self
        }
        return nil
    }
    private var pendingOutside = false
    private var pendingPass = false

    /// The element under point in the views below the overlay, which the
    /// tap goes on to: a press there that is in the list's field doesn't
    /// close the list, as in a browser.
    private func elementBelow(_ point: CGPoint, with event: UIEvent?) -> Int {
        guard let parent = superview, let mine = parent.subviews.firstIndex(of: self) else { return 0 }
        for s in parent.subviews[..<mine].reversed() where !s.isHidden && s.alpha > 0.01 {
            guard var v = s.hitTest(convert(point, to: s), with: event) else { continue }
            while true {
                if let t = v as? TernView, t.node != 0 { return t.node }
                guard let up = v.superview else { return 0 }
                v = up
            }
        }
        return 0
    }
}

/// A modal dialog as a sheet: its views scroll in it.
final class TernSheetController: UIViewController, UIAdaptivePresentationControllerDelegate {
    let scroll = UIScrollView()
    let box = TernLayerBox()
    let overlay = TernOverlay()
    var height: CGFloat = 0
    var onDismiss: (() -> Void)?
    /// Go closed it: dismissing it isn't the user's.
    var closing = false

    override func viewDidLoad() {
        super.viewDidLoad()
        scroll.frame = view.bounds
        scroll.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        scroll.keyboardDismissMode = .interactive
        scroll.addSubview(box)
        view.addSubview(scroll)
        overlay.frame = view.bounds
        overlay.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.addSubview(overlay)
        presentationController?.delegate = self
    }

    func size(_ w: CGFloat, _ h: CGFloat) {
        box.frame = CGRect(x: 0, y: 0, width: w, height: h)
        scroll.contentSize = box.frame.size
        guard h != height else { return }
        height = h
        if let sheet = sheetPresentationController {
            let fit = UISheetPresentationController.Detent.custom(identifier: .init("tern")) { ctx in
                min(h, ctx.maximumDetentValue)
            }
            sheet.animateChanges {
                sheet.detents = [fit, .large()]
                sheet.invalidateDetents()
            }
        }
    }

    func presentationControllerDidDismiss(_ pc: UIPresentationController) {
        if !closing { onDismiss?() }
    }

    /// VoiceOver's escape closes the sheet as swiping it down does.
    override func accessibilityPerformEscape() -> Bool {
        guard presentingViewController != nil, !closing else { return false }
        dismiss(animated: !UIAccessibility.isReduceMotionEnabled) { [weak self] in self?.onDismiss?() }
        return true
    }
}

extension TernScreen {
    /// The overlay that holds popovers in parent ("" is the screen).
    private func overlay(in parent: String) -> TernOverlay {
        if !parent.isEmpty, let sheet = sheets[parent] {
            // A sheet's popovers close on a tap outside them as the
            // screen's do. (Without this, such a tap went nowhere.)
            sheet.overlay.onOutside = { [weak self] box in self?.host?.send(box.node, "dismiss") }
            sheet.overlay.onPassOutside = { [weak self] box, at in _ = self?.host?.send(box.node, "outside", ["at": at]) }
            return sheet.overlay
        }
        if let o = screenOverlay { return o }
        let o = TernOverlay(frame: visibleArea)
        o.autoresizingMask = []
        o.onOutside = { [weak self] box in self?.host?.send(box.node, "dismiss") }
        o.onPassOutside = { [weak self] box, at in _ = self?.host?.send(box.node, "outside", ["at": at]) }
        view.addSubview(o)
        screenOverlay = o
        return o
    }

    /// The part of the screen the page shows, under the bars: popovers
    /// are placed in it.
    var visibleArea: CGRect {
        scroll.frame.inset(by: scroll.adjustedContentInset)
    }

    /// layoutOverlay keeps the overlay over the visible area.
    func layoutOverlay() {
        screenOverlay?.frame = visibleArea
        if let o = screenOverlay { view.bringSubviewToFront(o) }
    }

    func layer(_ p: Patch) {
        guard let key = p.k, let node = p.n else { return }
        switch p.title {
        case "alert":
            guard alerts[key] == nil, let host else { return }
            struct Action: Decodable { let s: String; let n: Int; let role: String?; let off: Bool? }
            struct Alert: Decodable { let title: String?; let message: String?; let actions: [Action] }
            guard let data = p.arg?.data(using: .utf8), let spec = try? Foundation.JSONDecoder().decode(Alert.self, from: data) else { return }
            let ac = UIAlertController(title: spec.title, message: spec.message, preferredStyle: .alert)
            var taps: [String: () -> Void] = [:]
            for a in spec.actions {
                let style: UIAlertAction.Style = a.role == "cancel" ? .cancel : a.role == "destructive" ? .destructive : .default
                let tap = { [weak self, weak host] in
                    self?.alerts[key] = nil
                    self?.alertTaps[key] = nil
                    host?.send(a.n, "click")
                }
                let act = UIAlertAction(title: a.s, style: style) { _ in tap() }
                act.isEnabled = a.off != true
                ac.addAction(act)
                if a.off != true { taps[a.s] = tap }
            }
            alerts[key] = ac
            alertTaps[key] = taps
            presenter().present(ac, animated: true)
        case "sheet":
            if let sheet = sheets[key] {
                sheet.size(p.w ?? 0, p.h ?? 0)
                if let bg = p.bg { sheet.view.backgroundColor = color(bg) }
                return
            }
            let sheet = TernSheetController()
            sheet.modalPresentationStyle = .pageSheet
            sheet.loadViewIfNeeded()
            sheet.box.key = key
            sheet.box.node = node
            if let bg = p.bg, bg[3] > 0 {
                sheet.view.backgroundColor = color(bg)
            } else {
                sheet.view.backgroundColor = .systemBackground
            }
            if let sp = sheet.sheetPresentationController {
                sp.prefersGrabberVisible = true
                sp.prefersScrollingExpandsWhenScrolledToEdge = true
            }
            sheet.size(p.w ?? 0, p.h ?? 0)
            sheet.onDismiss = { [weak self] in
                guard let self else { return }
                self.forgetLayer(key)
                self.host?.send(node, "dismiss")
            }
            sheets[key] = sheet
            views[key] = sheet.box
            presenter().present(sheet, animated: !UIAccessibility.isReduceMotionEnabled)
        default:
            let box = (views[key] as? TernLayerBox) ?? TernLayerBox()
            box.key = key
            box.node = node
            box.pass = p.type == "pass"
            box.dismissOutside = p.type == "dismiss"
            box.passOutside = p.type == "outside"
            box.onEscape = { [weak self] b in self?.host?.send(b.node, "dismiss") }
            let parent = p.p ?? ""
            let o = overlay(in: parent)
            layoutOverlay()
            var y = p.dy ?? 0
            let h = p.h ?? 0
            box.autoresizingMask = []
            if parent.isEmpty {
                // Go places layers against its viewport, which runs from
                // the status bar to the tab bar; they show below the
                // title. A fixed element keeps its distance to the nearer
                // edge (a toaster stays at the bottom), a popover stays
                // in the visible area.
                let visible = o.bounds.height, full = host?.viewport.height ?? visible
                if p.title == "fixed", full > 0, y + h / 2 > full / 2 {
                    y = visible - (full - y)
                    box.autoresizingMask = [.flexibleTopMargin]
                } else if p.title != "fixed", y + h > visible {
                    y = max(0, visible - h)
                }
            }
            box.frame = CGRect(x: p.dx ?? 0, y: y, width: p.w ?? 0, height: h)
            if box.superview == nil {
                o.addSubview(box)
                views[key] = box
            }
        }
    }

    /// tapAlert taps the button titled text of an alert the screen shows,
    /// for a script: the alert closes and the button's element gets the
    /// click. It returns what is missing, or nil.
    func tapAlert(_ text: String) -> String? {
        for (key, ac) in alerts {
            guard let tap = alertTaps[key]?[text] else { continue }
            Self.dismiss(ac)
            tap()
            return nil
        }
        return alerts.isEmpty ? "no alert" : "no enabled button \(text) in the alert"
    }

    func unlayer(_ p: Patch) {
        guard let key = p.k else { return }
        alertTaps[key] = nil
        if let ac = alerts.removeValue(forKey: key) {
            Self.dismiss(ac)
            return
        }
        if let sheet = sheets[key] {
            sheet.closing = true
            Self.dismiss(sheet)
        }
        forgetLayer(key)
    }

    /// closeLayers closes the screen's sheets and alerts, which are
    /// presented over the app, not in the screen: the router left it, and
    /// the dialogs went with its page, as in a browser.
    func closeLayers() {
        for (key, ac) in alerts {
            alerts[key] = nil
            Self.dismiss(ac)
        }
        alertTaps = [:]
        for key in Array(sheets.keys) {
            sheets[key]?.closing = true
            if let sheet = sheets[key] { Self.dismiss(sheet) }
            forgetLayer(key)
        }
    }

    /// dismiss dismisses vc, also while it is still being presented (an
    /// element opened and removed at once), when UIKit would ignore it:
    /// then once the presentation ends.
    static func dismiss(_ vc: UIViewController) {
        guard vc.presentingViewController != nil else { return }
        if vc.isBeingPresented, let tc = vc.transitionCoordinator {
            tc.animate(alongsideTransition: nil) { [weak vc] _ in
                guard let vc, vc.presentingViewController != nil else { return }
                vc.dismiss(animated: !UIAccessibility.isReduceMotionEnabled)
            }
            return
        }
        vc.dismiss(animated: !UIAccessibility.isReduceMotionEnabled)
    }

    /// forgetLayer drops a layer's views.
    private func forgetLayer(_ key: String) {
        sheets[key] = nil
        if let box = views[key] {
            drop(box)
            box.removeFromSuperview()
            views[key] = nil
        }
    }

    /// The controller to present from: the top one presented.
    private func presenter() -> UIViewController {
        var top: UIViewController = host ?? self
        while let p = top.presentedViewController, !p.isBeingDismissed { top = p }
        return top
    }

    /// spin turns a view once every seconds (0 stops), as a CSS spinner's
    /// rotate animation does.
    func spin(_ v: UIView, _ seconds: Double) {
        let key = "tern-spin"
        if seconds <= 0 {
            v.layer.removeAnimation(forKey: key)
            return
        }
        if let a = v.layer.animation(forKey: key) as? CABasicAnimation, a.duration == seconds { return }
        let a = CABasicAnimation(keyPath: "transform.rotation.z")
        a.fromValue = 0
        a.toValue = 2 * Double.pi
        a.duration = seconds
        a.repeatCount = .infinity
        a.isRemovedOnCompletion = false
        v.layer.add(a, forKey: key)
    }
}

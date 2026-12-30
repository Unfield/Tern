import UIKit

/// TernTapAway hears taps while a text field has the keyboard and tells Go
/// where they landed: Go closes the keyboard unless it was a control
/// (mobile/keyboard.go). What is under the finger gets the tap as always.
final class TernTapAway: NSObject, UIGestureRecognizerDelegate {
    private weak var host: TernHostController?
    private weak var window: UIWindow?
    /// The element the tap began on, and when.
    private var node = 0
    private var began: CFTimeInterval = 0
    /// When the app last gave a field the keyboard: a tap whose handler
    /// did so leaves it there.
    var focused: CFTimeInterval = 0

    func watch(_ window: UIWindow?, _ host: TernHostController) {
        guard let window, window !== self.window else { return }
        self.host = host
        self.window = window
        let g = UITapGestureRecognizer(target: self, action: #selector(tap))
        g.cancelsTouchesInView = false
        g.delaysTouchesEnded = false
        g.delegate = self
        window.addGestureRecognizer(g)
    }

    func gestureRecognizer(_ g: UIGestureRecognizer, shouldReceive touch: UITouch) -> Bool {
        guard let host, host.typing, let n = host.owner(touch.view) else { return false }
        node = n
        began = CACurrentMediaTime()
        return true
    }

    func gestureRecognizer(_ g: UIGestureRecognizer, shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer) -> Bool { true }

    @objc private func tap() {
        // A long press is no tap: it opened a menu.
        if CACurrentMediaTime() - began < 0.5 { tapped(node, at: began) }
    }

    /// tapped: after the tap's own handlers, which may focus a field.
    func tapped(_ node: Int, at began: CFTimeInterval) {
        DispatchQueue.main.async { [weak self] in
            guard let self, let host = self.host, self.focused < began, host.typing else { return }
            _ = host.send(node, "tern:away")
        }
    }
}

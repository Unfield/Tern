import UIKit

/// Demo runs with -demo: it uses the app as a person would, through the
/// same UIKit paths a touch or the keyboard takes (sendActions on the
/// controls, insertText on the field), one step every few seconds, so
/// that screenshots can be taken in between (see ../../SPIKE.md).
final class Demo {
    let host: TernHostController
    var step = 0
    init(host: TernHostController) { self.host = host }

    static let interval = 3.0

    func run() {
        Metrics.log("demo 0: start")
        next()
    }

    private func next() {
        DispatchQueue.main.asyncAfter(deadline: .now() + Demo.interval) {
            self.step += 1
            self.perform(self.step)
            if self.step < 9 { self.next() }
        }
    }

    private func onScreen<T: UIView>(_ type: T.Type) -> [T] {
        host.views.values.compactMap { $0 as? T }.sorted {
            let a = $0.convert($0.bounds.origin, to: nil), b = $1.convert($1.bounds.origin, to: nil)
            return (a.y, a.x) < (b.y, b.x)
        }
    }

    private func button(_ label: String) -> TernButton? { onScreen(TernButton.self).first { $0.accessibilityLabel == label } }

    private func field(_ hint: String) -> TernField? { onScreen(TernField.self).first { $0.placeholder == hint } }

    private func perform(_ step: Int) {
        switch step {
        case 1:
            let f = field("Was ist zu tun?")
            f?.becomeFirstResponder()
            for ch in "Milch kaufen" { f?.insertText(String(ch)) }
            if let f, let r = f.selectedTextRange {
                let atEnd = f.offset(from: f.endOfDocument, to: r.end) == 0
                Metrics.log("demo 1: typed \"\(f.text ?? "")\", caret at end: \(atEnd)")
            }
        case 2:
            button("Hinzufügen")?.sendActions(for: .touchUpInside)
            Metrics.log("demo 2: added, field now \"\(field("Was ist zu tun?")?.text ?? "")\"")
        case 3:
            host.view.endEditing(true)
            let checks = onScreen(TernButton.self).filter { $0.accessibilityLabel == nil || $0.accessibilityLabel == "" || $0.accessibilityLabel == "✓" }
            if checks.count > 1 { checks[1].sendActions(for: .touchUpInside) }
            Metrics.log("demo 3: toggled the second todo")
        case 4:
            button("Erledigt")?.sendActions(for: .touchUpInside)
            Metrics.log("demo 4: filter Erledigt")
        case 5:
            button("Alle")?.sendActions(for: .touchUpInside)
            button("×")?.sendActions(for: .touchUpInside)
            Metrics.log("demo 5: filter Alle, deleted the first todo")
        case 6:
            onScreen(TernButton.self).first { $0.accessibilityLabel?.hasSuffix("Zeilen") ?? false }?.sendActions(for: .touchUpInside)
            Metrics.log("demo 6: the long list, \(host.views.count) views")
        case 7:
            let f = field("Notiz")
            f?.becomeFirstResponder()
            for ch in "Hallo" { f?.insertText(String(ch)) }
            f?.resignFirstResponder()
            let boxes = onScreen(TernCheck.self)
            if boxes.count > 2 { boxes[1].sendActions(for: .touchUpInside); boxes[2].sendActions(for: .touchUpInside) }
            Metrics.log("demo 7: typed a note, ticked two rows")
        case 8:
            if let s = onScreen(TernScroll.self).first {
                s.setContentOffset(CGPoint(x: 0, y: 20000), animated: false)
                host.reportScroll(s.node, s.contentOffset)
            }
            Metrics.log("demo 8: scrolled to 20000 pt, \(host.views.count) views")
        default:
            Metrics.log("demo done")
        }
    }
}

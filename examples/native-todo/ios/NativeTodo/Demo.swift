import UIKit

/// Demo runs with -demo: it uses the app as a person would, through the
/// same UIKit paths a touch or the keyboard takes (sendActions on the
/// controls, insertText on the field), one step every few seconds, so
/// that screenshots can be taken in between (see ../../SPIKE.md).
final class Demo {
    let host: HostViewController
    var step = 0
    init(host: HostViewController) { self.host = host }

    static let interval = 3.0

    func run() {
        Metrics.log("demo 0: start")
        next()
    }

    private func next() {
        DispatchQueue.main.asyncAfter(deadline: .now() + Demo.interval) {
            self.step += 1
            self.perform(self.step)
            if self.step < 6 { self.next() }
        }
    }

    private func buttons() -> [NodeButton] {
        host.views.values.compactMap { $0 as? NodeButton }.sorted { ($0.frame.minY, $0.frame.minX) < ($1.frame.minY, $1.frame.minX) }
    }

    private func button(_ label: String) -> NodeButton? { buttons().first { $0.accessibilityLabel == label } }

    private func perform(_ step: Int) {
        let field = host.views.values.compactMap { $0 as? NodeField }.first
        switch step {
        case 1:
            field?.becomeFirstResponder()
            for ch in "Milch kaufen" { field?.insertText(String(ch)) }
            if let f = field, let r = f.selectedTextRange {
                let atEnd = f.offset(from: f.endOfDocument, to: r.end) == 0
                Metrics.log("demo 1: typed \"\(f.text ?? "")\", caret at end: \(atEnd)")
            }
        case 2:
            button("Hinzufügen")?.sendActions(for: .touchUpInside)
            Metrics.log("demo 2: added, field now \"\(field?.text ?? "")\"")
        case 3:
            field?.resignFirstResponder()
            // The second row's check.
            let checks = buttons().filter { $0.accessibilityLabel == nil || $0.accessibilityLabel == "✓" }
            if checks.count > 1 { checks[1].sendActions(for: .touchUpInside) }
            Metrics.log("demo 3: toggled the second todo")
        case 4:
            button("Erledigt")?.sendActions(for: .touchUpInside)
            Metrics.log("demo 4: filter Erledigt")
        case 5:
            button("Alle")?.sendActions(for: .touchUpInside)
            button("×")?.sendActions(for: .touchUpInside)
            Metrics.log("demo 5: filter Alle, deleted the first todo")
        default:
            Metrics.log("demo done")
        }
    }
}

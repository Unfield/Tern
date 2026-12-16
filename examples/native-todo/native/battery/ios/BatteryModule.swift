import UIKit

// The battery module's iOS glue (package battery): UIDevice's battery
// monitoring. It reports the level and the state; Go makes the State.
final class BatteryModule: TernModule {
    private var observers: [NSObjectProtocol] = []

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        guard method == "read" else { return super.call(method, args, reply) }
        UIDevice.current.isBatteryMonitoringEnabled = true
        reply.value(reading())
        if observers.isEmpty { UIDevice.current.isBatteryMonitoringEnabled = false }
    }

    /// The first listener turns monitoring on, the last one off.
    override func listen(_ event: String, _ on: Bool) {
        guard event == "change" else { return }
        if on {
            UIDevice.current.isBatteryMonitoringEnabled = true
            let center = NotificationCenter.default
            for name in [UIDevice.batteryLevelDidChangeNotification, UIDevice.batteryStateDidChangeNotification] {
                observers.append(center.addObserver(forName: name, object: nil, queue: .main) { [weak self] _ in
                    guard let self else { return }
                    self.emit("change", self.reading())
                })
            }
        } else {
            reset()
        }
    }

    override func reset() {
        for o in observers { NotificationCenter.default.removeObserver(o) }
        observers.removeAll()
        UIDevice.current.isBatteryMonitoringEnabled = false
    }

    private func reading() -> [String: Any] {
        let d = UIDevice.current
        let status: String
        switch d.batteryState {
        case .charging: status = "charging"
        case .full: status = "full"
        case .unplugged: status = "unplugged"
        default: status = "unknown"
        }
        return ["level": Double(d.batteryLevel), "status": status]
    }
}

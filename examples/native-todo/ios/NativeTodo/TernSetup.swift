import Foundation
import Ternnative

/// TernSetup sets up Tern Native's host (mobile/ios/TernApp) for the
/// measurements in ../../SPIKE.md. Launch arguments: -todos N, -rows N,
/// -tab rows, -bench, -demo, -verbose, and -probe for the comparison with
/// React Native (bench/native-vs-rn). Without them the app starts with
/// tern.json's props.
final class TernSetup: NSObject, TernAppSetup {
    static func setUp(_ host: TernHostController) {
        BenchProbe.install()
        Metrics.mark("setUp")
        let args = ProcessInfo.processInfo.arguments
        if Metrics.bench || ["-todos", "-rows", "-tab"].contains(where: args.contains) {
            let todos = Metrics.argument("-todos").flatMap(Int.init) ?? (Metrics.bench ? 500 : 3)
            let rows = Metrics.argument("-rows").flatMap(Int.init) ?? 1000
            host.props = props(todos, rows, Metrics.argument("-tab") ?? "todos")
        }
        host.log = { Metrics.log($0) }
        host.verbose = args.contains("-verbose")
        host.onStart = { [weak host] in
            guard let host else { return }
            Metrics.log("mount: \(host.views.count) views; go \(TernnativeStats())")
            Metrics.mark("patches applied")
            Metrics.firstFrame {
                if Metrics.bench { Bench(host: host).run() }
                if args.contains("-demo") { Demo(host: host).run() }
            }
        }
    }

    /// props are the app's props with n todos, rows rows and a start tab,
    /// as core.Props makes them for the headless runs.
    static func props(_ n: Int, _ rows: Int, _ tab: String) -> String {
        var todos: [[String: Any]] = [
            ["id": 1, "title": "Release v1.30 schreiben", "done": true],
            ["id": 2, "title": "Tern Native: Phase 1", "done": false],
            ["id": 3, "title": "Simulator-Screenshots", "done": false],
        ]
        for i in todos.count..<max(n, todos.count) {
            todos.append(["id": i + 1, "title": "Aufgabe \(i + 1) mit etwas längerem Titel", "done": i % 3 == 0])
        }
        let json: [String: Any] = ["todos": Array(todos.prefix(n)), "rows": rows, "tab": tab]
        let data = try! JSONSerialization.data(withJSONObject: json)
        return String(decoding: data, as: UTF8.self)
    }
}

import Foundation

/// BenchProps makes the app's initial props from launch arguments, as
/// examples/native-todo's TernSetup does for Tern Native: -todos N,
/// -rows N, -tab todos|rows|form, -remote URL. Without any of them the app
/// starts with its own defaults (3 todos, 1000 rows, the todo tab).
enum BenchProps {
  static func fromLaunchArguments() -> [String: Any]? {
    let args = ProcessInfo.processInfo.arguments
    func arg(_ name: String) -> String? {
      guard let i = args.firstIndex(of: name), i + 1 < args.count else { return nil }
      return args[i + 1]
    }
    var props: [String: Any] = [:]
    if let n = arg("-todos").flatMap(Int.init) { props["todos"] = todos(n) }
    if let n = arg("-rows").flatMap(Int.init) { props["rows"] = n }
    if let t = arg("-tab") { props["tab"] = t }
    if let r = arg("-remote") { props["remote"] = r }
    return props.isEmpty ? nil : props
  }

  static func todos(_ n: Int) -> [[String: Any]] {
    var todos: [[String: Any]] = [
      ["id": 1, "title": "Release v1.30 schreiben", "done": true],
      ["id": 2, "title": "Tern Native: Phase 1", "done": false],
      ["id": 3, "title": "Simulator-Screenshots", "done": false],
    ]
    for i in todos.count..<max(n, todos.count) {
      todos.append(["id": i + 1, "title": "Aufgabe \(i + 1) mit etwas längerem Titel", "done": i % 3 == 0])
    }
    return Array(todos.prefix(n))
  }
}

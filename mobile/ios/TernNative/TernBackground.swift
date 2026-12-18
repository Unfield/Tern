import Ternnative
import UIKit

// Running the app's listeners for what reaches it in the background
// (experimental): an action handled without opening the app, a push that
// wakes it. When a TernHostController runs the app, the notice goes to
// it; otherwise this starts the app without its screens (iOS launched it
// in the background, with no scene): Go runs the app as usual, and of its
// patches only the device requests for notifications and push are done,
// others refused. The notice carries a wait id; the app answers with
// notify.done when its listeners' waitUntil promises have settled, or
// limit ends the wait. When a scene connects later, its host starts the
// app again, with its screens (Bridge.Start replaces the app).

public final class TernBackground {
    public static let shared = TernBackground()
    /// How long a run may take: iOS gives a background launch about 30 s.
    static let limit: TimeInterval = 25

    private var waits: [Int: () -> Void] = [:]
    private var nextWait = 1
    /// This class started the app (no host controller runs it).
    private var headless = false
    private var hostRunning = false
    private var generation = 0
    private var task: UIBackgroundTaskIdentifier = .invalid

    /// hostStarted: a TernHostController starts the app with its screens.
    func hostStarted() {
        hostRunning = true
        if headless {
            headless = false
            generation += 1
        }
    }

    /// deliver gives the app a notice (kind click or push) and calls done
    /// when its listeners are done, or after limit. On the main thread.
    func deliver(_ kind: String, _ body: [String: Any], done: @escaping () -> Void) {
        let w = nextWait
        nextWait += 1
        waits[w] = done
        if task == .invalid {
            task = UIApplication.shared.beginBackgroundTask(withName: "tern.notification") { [weak self] in
                self?.finishAll()
            }
        }
        DispatchQueue.main.asyncAfter(deadline: .now() + Self.limit) { [weak self] in self?.finish(w) }
        var b = body
        b["wait"] = w
        if hostRunning || headless {
            TernNotifications.shared.notify(kind, b)
            if headless { tick() }
            return
        }
        if TernnativeIsDevHost() {
            // The dev host gets its bundle from tern native dev, with its
            // screens: nothing to run here.
            finish(w)
            return
        }
        // Notification.permission must be right before the app starts.
        TernNotifications.shared.refreshPermission { [weak self] _ in
            guard let self else { return }
            if !self.headless && !self.hostRunning && !self.start() {
                self.finish(w)
                return
            }
            TernNotifications.shared.notify(kind, b)
            if self.headless { self.tick() }
        }
    }

    /// finish ends the wait w (notify.done, or the limit).
    func finish(_ w: Int) {
        guard let done = waits.removeValue(forKey: w) else { return }
        done()
        if waits.isEmpty { endTask() }
    }

    private func finishAll() {
        let all = waits
        waits.removeAll()
        for (_, done) in all { done() }
        endTask()
    }

    private func endTask() {
        guard task != .invalid else { return }
        UIApplication.shared.endBackgroundTask(task)
        task = .invalid
    }

    /// start starts the app without its screens, as TernHostController's
    /// start does with them.
    private func start() -> Bool {
        var err: NSError?
        TernnativeSetLogger(TernLog.shared)
        TernnativePrepare()
        SystemFonts.shared.prepare()
        TernnativeSetFonts(SystemFonts.shared, &err)
        if let dir = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first?.appendingPathComponent("tern") {
            TernnativeSetDataDir(dir.path)
        }
        if let dir = FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask).first?.appendingPathComponent("tern-pages") {
            TernnativeSetCacheDir(dir.path)
        }
        TernnativeSetTimeZone(TimeZone.current.identifier, TimeZone.current.secondsFromGMT())
        if let server = UserDefaults.standard.string(forKey: "TernServer") { TernnativeSetServer(server) }
        TernnativeSetWaker(Waker { [weak self] in DispatchQueue.main.async { self?.tick() } })
        headless = true
        generation += 1
        let size = UIScreen.main.bounds.size
        let json = TernnativeStart(Double(size.width), Double(size.height), "", &err)
        if let err {
            NSLog("tern: the app couldn't start in the background: %@", err.localizedDescription)
            headless = false
            return false
        }
        NSLog("tern: started in the background")
        apply(json)
        return true
    }

    private func tick() {
        guard headless else { return }
        var err: NSError?
        let out = TernnativeTick(&err)
        if let err {
            NSLog("tern: background tick: %@", err.localizedDescription)
            return
        }
        apply(out)
    }

    /// apply does the device requests among patches; the views have no screen.
    private func apply(_ json: String) {
        guard json != "[]", let list = (try? JSONSerialization.jsonObject(with: Data(json.utf8))) as? [[String: Any]] else { return }
        for p in list where p["op"] as? String == "device" {
            let id = p["n"] as? Int ?? 0
            let api = p["title"] as? String ?? ""
            let arg = p["arg"] as? String ?? ""
            let g = generation
            if api.hasPrefix("notify.") || api.hasPrefix("push.") {
                let args = (try? JSONSerialization.jsonObject(with: Data(arg.utf8))) as? [String: Any] ?? [:]
                TernNotifications.shared.handle(id, api, args) { [weak self] v in
                    guard let self, self.headless, g == self.generation else { return }
                    Self.answer(id, v)
                }
            } else if id != 0 && api != "module.listen" && !api.hasSuffix(".stop") {
                Self.answer(id, ["error": "NotSupportedError", "message": "\(api) is not available while the app runs in the background"])
            }
        }
    }

    private static func answer(_ id: Int, _ v: [String: Any]) {
        guard let data = try? JSONSerialization.data(withJSONObject: v), let json = String(data: data, encoding: .utf8) else { return }
        TernnativeAnswer(id, json)
    }
}

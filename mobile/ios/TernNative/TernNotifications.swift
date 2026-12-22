import Foundation
import Ternnative
import UIKit
import UserNotifications

// Notifications and push on iOS (experimental; ADR 0035, milestone 4). The
// app uses the web's Notification and @ternkit/tern/device's pushManager
// and notifications; Go sends device patches (mobile/notify.go), which
// TernDevice passes here, and this tells Go what happens to notifications
// through TernnativeNotice:
//
//   notify.request              UNUserNotificationCenter's authorization
//   notify.show, notify.close   a notification request (with a calendar
//                               trigger for notifications.schedule)
//   notify.pending, notify.cancel
//   notify.badge                the app icon's badge (setBadgeCount)
//   push.subscribe, push.get, push.unsubscribe
//                               APNs: registerForRemoteNotifications; the
//                               subscription's endpoint is APNs' URL for
//                               the device token, in the environment
//                               tern.json's mobile.push chose
//
// Notifications show in the foreground too (willPresent). A tap is a click
// event; a push that arrives while the app runs is a push event. The app
// delegate (TernApp.swift) installs this at launch, so that a tap that
// launches the app isn't lost: Go keeps it until the app has started.
//
// An image is an attachment (TernAttachments.swift), downloaded before
// the notification is added. Actions are a category's
// (TernCategories.swift). A tap on one with the foreground option opens
// the app, as a tap on the notification does; any other runs the app's
// listeners in the background (TernBackground), and the completion
// handler waits for them. So does a push with content-available, which
// iOS gives the app delegate (received) even when the app isn't running.

public final class TernNotifications: NSObject, UNUserNotificationCenterDelegate {
    public static let shared = TernNotifications()

    private let center = UNUserNotificationCenter.current()
    private var installed = false
    /// Waiting for APNs' token: push.subscribe's answers.
    private var tokenWaiters: [([String: Any]) -> Void] = []
    private var registration = 0
    /// The notification requests the app showed, by its id, for close.
    private var identifiers: [Int: String] = [:]
    /// Where the subscription's endpoint is kept between launches.
    private let endpointKey = "TernPushEndpoint"
    private let keyKey = "TernPushServerKey"

    /// install makes this the notification center's delegate, and tells Go
    /// the permission, now and whenever the app comes back.
    public func install() {
        guard !installed else { return }
        installed = true
        center.delegate = self
        refreshPermission()
        NotificationCenter.default.addObserver(forName: UIApplication.didBecomeActiveNotification, object: nil, queue: .main) {
            [weak self] _ in self?.refreshPermission()
        }
    }

    /// refreshPermission tells Go what Notification.permission is.
    func refreshPermission(then: ((String) -> Void)? = nil) {
        center.getNotificationSettings { s in
            let state: String
            switch s.authorizationStatus {
            case .authorized, .provisional, .ephemeral: state = "granted"
            case .denied: state = "denied"
            default: state = "default"
            }
            DispatchQueue.main.async {
                TernnativeSetNotificationPermission(state)
                then?(state)
            }
        }
    }

    // MARK: Requests

    /// handle does what a notify.* or push.* device patch asks; answer
    /// answers it (TernDevice's, which drops answers to a replaced app).
    func handle(_ id: Int, _ api: String, _ args: [String: Any], answer: @escaping ([String: Any]) -> Void) {
        install()
        switch api {
        case "notify.request":
            center.requestAuthorization(options: [.alert, .sound, .badge]) { [weak self] _, _ in
                DispatchQueue.main.async {
                    self?.refreshPermission { answer(["value": $0]) }
                }
            }
        case "notify.show": show(id, args, answer: answer)
        case "notify.done": TernBackground.shared.finish(args["wait"] as? Int ?? 0)
        case "notify.close":
            if let localID = args["id"] as? Int, let ident = identifiers.removeValue(forKey: localID) {
                center.removeDeliveredNotifications(withIdentifiers: [ident])
                center.removePendingNotificationRequests(withIdentifiers: [ident])
            }
        case "notify.pending": pending(answer)
        case "notify.exact", "notify.requestExact":
            // iOS's calendar triggers are on time; there is nothing to ask.
            answer(["value": true])
        case "notify.badge":
            // A flag (-1) is 1: iOS shows only numbers.
            let n = args["count"] as? Int ?? 0
            center.setBadgeCount(n < 0 ? 1 : n) { err in
                DispatchQueue.main.async {
                    answer(err.map { ["error": "NotAllowedError", "message": $0.localizedDescription] } ?? ["value": NSNull()])
                }
            }
        case "notify.cancel":
            let tag = args["tag"] as? String ?? ""
            center.getPendingNotificationRequests { [weak self] reqs in
                let ids = reqs.map(\.identifier).filter { $0.hasPrefix("tern.") && (tag.isEmpty || $0 == Self.identifier(tag: tag)) }
                self?.center.removePendingNotificationRequests(withIdentifiers: ids)
                DispatchQueue.main.async { answer(["value": NSNull()]) }
            }
        case "push.subscribe": subscribe(args, answer: answer)
        case "push.get":
            answer(["value": subscription() ?? NSNull()])
        case "push.unsubscribe":
            let had = UserDefaults.standard.string(forKey: endpointKey) != nil
            UserDefaults.standard.removeObject(forKey: endpointKey)
            UserDefaults.standard.removeObject(forKey: keyKey)
            if had { UIApplication.shared.unregisterForRemoteNotifications() }
            answer(["value": had])
        default:
            answer(["error": "NotSupportedError", "message": "\(api) is not supported"])
        }
    }

    static func identifier(tag: String) -> String { "tern.tag." + tag }

    private func show(_ id: Int, _ args: [String: Any], answer: @escaping ([String: Any]) -> Void) {
        let c = UNMutableNotificationContent()
        c.title = args["title"] as? String ?? ""
        c.body = args["body"] as? String ?? ""
        let tag = args["tag"] as? String ?? ""
        if !tag.isEmpty { c.threadIdentifier = tag }
        if args["silent"] as? Bool != true { c.sound = .default }
        let localID = args["id"] as? Int ?? 0
        var tern: [String: Any] = ["id": localID, "tag": tag]
        if let url = args["url"] as? String, !url.isEmpty { tern["url"] = url }
        if let data = args["data"] as? String, !data.isEmpty { tern["dataJSON"] = data }
        c.userInfo = ["tern": tern]
        let ident = tag.isEmpty ? "tern.\(Foundation.UUID().uuidString)" : Self.identifier(tag: tag)
        var trigger: UNNotificationTrigger?
        if let at = args["at"] as? Double {
            let date = Foundation.Date(timeIntervalSince1970: at / 1000)
            if date.timeIntervalSinceNow > 1 {
                let parts = Calendar.current.dateComponents([.year, .month, .day, .hour, .minute, .second], from: date)
                trigger = UNCalendarNotificationTrigger(dateMatching: parts, repeats: false)
            }
        }
        if localID > 0 { identifiers[localID] = ident }
        let add = { [center] in
            center.add(UNNotificationRequest(identifier: ident, content: c, trigger: trigger)) { err in
                DispatchQueue.main.async {
                    if let err {
                        answer(["error": "TypeError", "message": err.localizedDescription])
                    } else {
                        answer(["value": NSNull()])
                    }
                }
            }
        }
        // The category and the image first, then the request.
        let group = DispatchGroup()
        if let actions = args["actions"] as? [[String: Any]], !actions.isEmpty {
            group.enter()
            TernCategories.register(actions) { category in
                DispatchQueue.main.async {
                    c.categoryIdentifier = category
                    group.leave()
                }
            }
        }
        if let image = args["image"] as? String, !image.isEmpty {
            group.enter()
            TernAttachments.load(image) { a in
                DispatchQueue.main.async {
                    if let a { c.attachments = [a] }
                    group.leave()
                }
            }
        }
        group.notify(queue: .main) { add() }
    }

    private func pending(_ answer: @escaping ([String: Any]) -> Void) {
        center.getPendingNotificationRequests { reqs in
            var out: [[String: Any]] = []
            for r in reqs where r.identifier.hasPrefix("tern.") {
                var at = 0.0
                if let t = r.trigger as? UNCalendarNotificationTrigger, let d = t.nextTriggerDate() { at = d.timeIntervalSince1970 * 1000 }
                let tern = r.content.userInfo["tern"] as? [String: Any]
                out.append(["tag": tern?["tag"] as? String ?? "", "title": r.content.title, "body": r.content.body, "at": at.rounded()])
            }
            DispatchQueue.main.async { answer(["value": out]) }
        }
    }

    // MARK: Push

    /// The APNs environment (tern.json's mobile.push), or nil without push.
    private var environment: String? {
        Foundation.Bundle.main.object(forInfoDictionaryKey: "TernPushEnvironment") as? String
    }

    private func endpoint(_ token: String) -> String {
        let host = environment == "production" ? "api.push.apple.com" : "api.sandbox.push.apple.com"
        return "https://\(host)/3/device/\(token)"
    }

    private func subscription() -> [String: Any]? {
        guard let e = UserDefaults.standard.string(forKey: endpointKey) else { return nil }
        var s: [String: Any] = ["endpoint": e, "expirationTime": NSNull(), "keys": [String: String]()]
        if let k = UserDefaults.standard.string(forKey: keyKey), !k.isEmpty { s["applicationServerKey"] = k }
        return s
    }

    private func subscribe(_ args: [String: Any], answer: @escaping ([String: Any]) -> Void) {
        guard environment != nil else {
            return answer(["error": "NotSupportedError", "message": "Push is off: set mobile.push in tern.json"])
        }
        let key = args["applicationServerKey"] as? String ?? ""
        refreshPermission { [weak self] state in
            guard let self else { return }
            guard state == "granted" else {
                return answer(["error": "NotAllowedError", "message": "Notifications are not allowed"])
            }
            UserDefaults.standard.set(key, forKey: self.keyKey)
            self.tokenWaiters.append(answer)
            if self.tokenWaiters.count == 1 {
                self.registration += 1
                let r = self.registration
                UIApplication.shared.registerForRemoteNotifications()
                // APNs may never answer (no network): give up after a while.
                DispatchQueue.main.asyncAfter(deadline: .now() + 30) { [weak self] in
                    guard let self, self.registration == r else { return }
                    self.finish(["error": "AbortError", "message": "APNs didn't answer"])
                }
            }
        }
    }

    private func finish(_ v: [String: Any]) {
        registration += 1
        let waiters = tokenWaiters
        tokenWaiters.removeAll()
        for w in waiters { w(v) }
    }

    /// registered is APNs' token (the app delegate's
    /// didRegisterForRemoteNotificationsWithDeviceToken).
    public func registered(_ deviceToken: Foundation.Data) {
        let token = deviceToken.map { String(format: "%02x", $0) }.joined()
        let old = subscription()
        let e = endpoint(token)
        let subscribed = old != nil || !tokenWaiters.isEmpty
        guard subscribed else { return }
        UserDefaults.standard.set(e, forKey: endpointKey)
        let now = subscription()!
        if let old, old["endpoint"] as? String != e {
            notify("pushsubscriptionchange", ["oldSubscription": old, "newSubscription": now])
        }
        finish(["value": now])
    }

    /// failed is the app delegate's didFailToRegisterForRemoteNotificationsWithError.
    public func failed(_ error: Swift.Error) {
        finish(["error": "AbortError", "message": error.localizedDescription])
    }

    /// received is a push that came while the app ran in the background
    /// (content-available): a push event, if the app runs.
    /// received gives the app a push that reached the app delegate: one
    /// with content-available, also when the app was suspended or not
    /// running (TernBackground starts it then). done runs once the app's
    /// push listeners are done, within iOS's 30 seconds.
    public func received(_ userInfo: [AnyHashable: Any], done: @escaping () -> Void = {}) {
        let aps = userInfo["aps"] as? [String: Any]
        // In the foreground, willPresent has told the app of an alert.
        if UIApplication.shared.applicationState == .active, aps?["alert"] != nil { return done() }
        TernBackground.shared.deliver("push", ["userInfo": plain(userInfo), "shown": aps?["alert"] != nil], done: done)
    }

    // MARK: The notification center

    public func userNotificationCenter(
        _ center: UNUserNotificationCenter, willPresent n: UNNotification,
        withCompletionHandler done: @escaping (UNNotificationPresentationOptions) -> Void
    ) {
        if n.request.trigger is UNPushNotificationTrigger {
            notify("push", ["userInfo": plain(n.request.content.userInfo), "shown": true])
        }
        // Shown in the foreground too, as a page's notifications are.
        done([.banner, .list, .sound])
    }

    public func userNotificationCenter(
        _ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
        withCompletionHandler done: @escaping () -> Void
    ) {
        let c = response.notification.request.content
        let action = response.actionIdentifier
        guard action != UNNotificationDismissActionIdentifier else { return done() }
        var body: [String: Any] = ["title": c.title, "body": c.body, "action": action, "userInfo": plain(c.userInfo)]
        if let t = response as? UNTextInputNotificationResponse { body["reply"] = t.userText }
        if action == UNNotificationDefaultActionIdentifier {
            notify("click", body)
            return done()
        }
        TernCategories.foreground(c.categoryIdentifier, action) { fg in
            if fg {
                self.notify("click", body)
                done()
            } else {
                // The app stays in the background: its listeners run there.
                TernBackground.shared.deliver("click", body, done: done)
            }
        }
    }

    func notify(_ kind: String, _ body: [String: Any]) {
        guard let data = try? JSONSerialization.data(withJSONObject: body), let json = String(data: data, encoding: .utf8) else { return }
        var err: NSError?
        TernnativeNotice(kind, json, &err)
        if let err { NSLog("tern: notification %@: %@", kind, err.localizedDescription) }
    }

    /// plain makes userInfo JSON: string keys, and what JSON can hold.
    private func plain(_ v: Any) -> Any {
        switch v {
        case let d as [AnyHashable: Any]:
            var out: [String: Any] = [:]
            for (k, x) in d { out[String(describing: k)] = plain(x) }
            return out
        case let a as [Any]: return a.map(plain)
        case is String, is NSNumber, is NSNull: return v
        case let d as Foundation.Date: return d.timeIntervalSince1970 * 1000
        default: return String(describing: v)
        }
    }
}

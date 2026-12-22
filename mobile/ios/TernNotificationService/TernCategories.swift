import CryptoKit
import Foundation
import UserNotifications

// Notification categories for actions (experimental), shared by the app
// and its notification service extension. iOS shows a notification's
// buttons from its category, which must be registered before the
// notification arrives: Tern names a category after its actions
// (tern.<hash>), registers it when the app shows or schedules such a
// notification, and the extension does for a push with tern.actions.
// setNotificationCategories replaces the whole set, so both add to what
// is registered.

enum TernCategories {
    /// The most categories Tern keeps registered: past it, one of them goes.
    static let limit = 64

    /// id is the category for actions: the same actions, the same id.
    static func id(_ actions: [[String: Any]]) -> String {
        let canon = actions.map { a -> String in
            let fields: [String] = [
                a["action"] as? String ?? "", a["title"] as? String ?? "", a["type"] as? String ?? "button",
                a["placeholder"] as? String ?? "", (a["foreground"] as? Bool ?? false) ? "1" : "0",
                (a["destructive"] as? Bool ?? false) ? "1" : "0",
            ]
            return fields.joined(separator: "\u{1f}")
        }.joined(separator: "\u{1e}")
        let sum = SHA256.hash(data: Foundation.Data(canon.utf8))
        return "tern." + sum.prefix(8).map { String(format: "%02x", $0) }.joined()
    }

    /// category makes a category of actions ({action, title, type,
    /// placeholder, foreground, destructive}).
    static func category(_ id: String, _ actions: [[String: Any]]) -> UNNotificationCategory {
        let list = actions.prefix(3).map { a -> UNNotificationAction in
            var opts: UNNotificationActionOptions = []
            if a["foreground"] as? Bool == true { opts.insert(.foreground) }
            if a["destructive"] as? Bool == true { opts.insert(.destructive) }
            let ident = a["action"] as? String ?? ""
            let title = a["title"] as? String ?? ""
            if a["type"] as? String == "text" {
                let placeholder = a["placeholder"] as? String ?? ""
                return UNTextInputNotificationAction(identifier: ident, title: title, options: opts, textInputButtonTitle: title, textInputPlaceholder: placeholder)
            }
            return UNNotificationAction(identifier: ident, title: title, options: opts)
        }
        return UNNotificationCategory(identifier: id, actions: Array(list), intentIdentifiers: [], options: [])
    }

    /// register adds the category for actions to the registered ones and
    /// calls done with its id once iOS has it.
    static func register(_ actions: [[String: Any]], done: @escaping (String) -> Void) {
        let ident = id(actions)
        let center = UNUserNotificationCenter.current()
        center.getNotificationCategories { have in
            if have.contains(where: { $0.identifier == ident }) {
                done(ident)
                return
            }
            var all = Array(have)
            let ours = all.filter { $0.identifier.hasPrefix("tern.") }
            if ours.count >= limit, let old = ours.first {
                all.removeAll { $0.identifier == old.identifier }
            }
            all.append(category(ident, actions))
            center.setNotificationCategories(Set(all))
            // setNotificationCategories is asynchronous: wait until iOS
            // lists the new one, or a notification may show without buttons.
            wait(ident, tries: 10, done: done)
        }
    }

    private static func wait(_ ident: String, tries: Int, done: @escaping (String) -> Void) {
        UNUserNotificationCenter.current().getNotificationCategories { have in
            if tries <= 0 || have.contains(where: { $0.identifier == ident }) {
                done(ident)
                return
            }
            DispatchQueue.global().asyncAfter(deadline: .now() + 0.05) { wait(ident, tries: tries - 1, done: done) }
        }
    }

    /// foreground reports whether action of category opens the app.
    static func foreground(_ category: String, _ action: String, done: @escaping (Bool) -> Void) {
        UNUserNotificationCenter.current().getNotificationCategories { have in
            let a = have.first { $0.identifier == category }?.actions.first { $0.identifier == action }
            let fg = a?.options.contains(.foreground) ?? true
            DispatchQueue.main.async { done(fg) }
        }
    }
}

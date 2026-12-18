import UserNotifications

// The app's notification service extension (experimental): iOS runs it
// for a push with mutable-content before it shows the notification, and
// gives it about 30 seconds. Tern's push payload (package push) has the
// notification's actions in tern.actions: they become a category
// (TernCategories.swift), so the push shows its buttons; tern.image is
// downloaded and attached (TernAttachments.swift). tern native
// build adds this target to apps with mobile.push.

final class NotificationService: UNNotificationServiceExtension {
    private var handler: ((UNNotificationContent) -> Void)?
    private var content: UNMutableNotificationContent?
    private let lock = NSLock()

    override func didReceive(_ request: UNNotificationRequest, withContentHandler handler: @escaping (UNNotificationContent) -> Void) {
        guard let c = request.content.mutableCopy() as? UNMutableNotificationContent else { return handler(request.content) }
        self.handler = handler
        content = c
        let tern = c.userInfo["tern"] as? [String: Any] ?? [:]
        let group = DispatchGroup()
        if let actions = tern["actions"] as? [[String: Any]], !actions.isEmpty {
            group.enter()
            TernCategories.register(actions) { [weak self] id in
                self?.update { $0.categoryIdentifier = id }
                group.leave()
            }
        }
        if let image = tern["image"] as? String, !image.isEmpty {
            group.enter()
            TernAttachments.load(image, timeout: 25) { [weak self] a in
                if let a { self?.update { $0.attachments = [a] } }
                group.leave()
            }
        }
        group.notify(queue: .main) { [weak self] in self?.finish() }
    }

    override func serviceExtensionTimeWillExpire() {
        // Out of time: show what there is.
        finish()
    }

    private func update(_ change: (UNMutableNotificationContent) -> Void) {
        lock.lock()
        defer { lock.unlock() }
        if let c = content { change(c) }
    }

    private func finish() {
        lock.lock()
        let h = handler, c = content
        handler = nil
        lock.unlock()
        if let h, let c { h(c) }
    }
}

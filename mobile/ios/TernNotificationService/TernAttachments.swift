import Foundation
import UniformTypeIdentifiers
import UserNotifications

// A notification's image (experimental): downloaded to a file and made a
// UNNotificationAttachment, which iOS shows as a thumbnail and, expanded,
// large. The app (new Notification's image, notifications.schedule) and
// the notification service extension (a push's tern.image) share this.
// A path is the app's server's (TernServer in the Info.plist); data: URLs
// work too. Failing, the notification shows without the image.

enum TernAttachments {
    /// What iOS takes as an image attachment: 10 MB.
    static let limit = 10 << 20

    /// url is the image's URL made absolute against the app's server.
    static func url(_ s: String) -> Foundation.URL? {
        if s.isEmpty { return nil }
        if let u = Foundation.URL(string: s), u.scheme != nil { return u }
        guard let server = Foundation.Bundle.main.object(forInfoDictionaryKey: "TernServer") as? String,
              let base = Foundation.URL(string: server)
        else { return nil }
        return Foundation.URL(string: s, relativeTo: base)?.absoluteURL
    }

    /// load downloads the image and calls done with its attachment, or nil,
    /// on some queue, within timeout seconds.
    static func load(_ s: String, timeout: TimeInterval = 20, done: @escaping (UNNotificationAttachment?) -> Void) {
        guard let u = url(s) else { return done(nil) }
        if u.scheme == "data" {
            guard let d = try? Foundation.Data(contentsOf: u) else { return done(nil) }
            let type = s.dropFirst(5).split(separator: ";").first.map(String.init) ?? ""
            return done(attachment(d, mime: type, name: ""))
        }
        var req = URLRequest(url: u, timeoutInterval: timeout)
        req.setValue("image/*", forHTTPHeaderField: "Accept")
        URLSession.shared.dataTask(with: req) { data, resp, _ in
            guard let data, let h = resp as? HTTPURLResponse, (200..<300).contains(h.statusCode), data.count <= limit else {
                return done(nil)
            }
            done(attachment(data, mime: h.mimeType ?? "", name: u.lastPathComponent))
        }.resume()
    }

    /// attachment writes data to a file of its own (iOS moves it into its
    /// store) with the extension that says what it is.
    private static func attachment(_ data: Foundation.Data, mime: String, name: String) -> UNNotificationAttachment? {
        var ext = UTType(mimeType: mime)?.preferredFilenameExtension ?? ""
        if ext.isEmpty { ext = (name as NSString).pathExtension }
        if ext.isEmpty { ext = "jpg" }
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent("tern-attachments", isDirectory: true)
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        let file = dir.appendingPathComponent(Foundation.UUID().uuidString).appendingPathExtension(ext)
        do {
            try data.write(to: file)
            return try UNNotificationAttachment(identifier: "image", url: file)
        } catch {
            try? FileManager.default.removeItem(at: file)
            return nil
        }
    }
}

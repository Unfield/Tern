import Foundation
import CoreLocation
import Network
import Photos
import PhotosUI
import QuickLook
import Ternnative
import UIKit
import UniformTypeIdentifiers

// The web's device APIs on iOS (experimental; ADR 0035, milestone 2). The
// app calls the standard API (navigator.geolocation, navigator.clipboard,
// navigator.share, <input type="file">); Go sends a device patch with the
// request's id, the API and its arguments, and this answers through
// TernnativeAnswer with JSON: {"value": …} or {"error": name, "message":
// …, "code": n}. Go delivers the answer at the next Tick. See
// mobile/device.go for the protocol.
//
//   geo.get, geo.watch, geo.stop   Core Location, When In Use; the prompt
//                                  comes at the first request
//   clip.write, clip.read          UIPasteboard; a read of what another
//                                  app copied shows a Paste button
//                                  (UIPasteControl), as Safari does
//   share                          UIActivityViewController
//   file.pick                      a menu for a field that takes images,
//                                  videos or any file, as Safari's: the
//                                  photo picker (PHPickerViewController,
//                                  no permission), the camera
//                                  (UIImagePickerController) where there
//                                  is one, the document picker; capture
//                                  opens the camera, other types the
//                                  document picker
//
// Picked files are copied into Caches/tern-files, which the app may read
// and upload; each launch empties it. The host also tells Go the phone's
// languages, reduced motion and network (NWPathMonitor).

/// The file input's view: its file name, or Choose File, as a tinted
/// button; a tap is a click, which opens the picker.
public final class TernFileButton: UIControl, TernView {
    public var key = ""
    public var node = 0
    let label = UILabel()
    override init(frame: CGRect) {
        super.init(frame: frame)
        isAccessibilityElement = true
        accessibilityTraits = .button
        label.textColor = tintColor
        label.lineBreakMode = .byTruncatingMiddle
        // Tern measures the text with its own metrics: shrink a little
        // rather than cut off a text a point wider in UIKit.
        label.adjustsFontSizeToFitWidth = true
        label.minimumScaleFactor = 0.9
        addSubview(label)
    }
    required init?(coder: NSCoder) { fatalError() }
    public override func tintColorDidChange() {
        super.tintColorDidChange()
        label.textColor = tintColor
    }
    public override func layoutSubviews() {
        super.layoutSubviews()
        label.frame = bounds
    }
    /// The alpha the CSS gives it (opacity); a press dims it from there.
    /// At opacity 0 (an input over a drop zone or a paperclip) the view
    /// stays at full alpha and draws nothing instead: VoiceOver skips
    /// views with an alpha near 0, and in a browser such an input is still
    /// read and reached.
    var base: CGFloat = 1 { didSet { fade() } }
    public override var isHighlighted: Bool {
        didSet { fade() }
    }
    /// Whether it draws nothing (opacity 0).
    var clear: Bool { base < 0.01 }
    private func fade() {
        label.isHidden = clear
        alpha = clear ? 1 : isHighlighted ? base * 0.5 : base
    }
    // A file input styled opacity: 0 over a drop zone still opens the picker.
    public override func hitTest(_ point: CGPoint, with event: UIEvent?) -> UIView? {
        super.hitTest(point, with: event) ?? transparentHit(self, point, event)
    }
    public override var isEnabled: Bool {
        didSet { label.textColor = isEnabled ? tintColor : .secondaryLabel }
    }
}

public final class TernDevice: NSObject, CLLocationManagerDelegate, PHPickerViewControllerDelegate,
    UIImagePickerControllerDelegate, UINavigationControllerDelegate, UIDocumentPickerDelegate
{
    weak var host: TernHostController?
    /// Bumped by a reload: answers to the old app's requests are dropped.
    private var generation = 0
    private let network = NWPathMonitor()
    private var online = true

    init(host: TernHostController) {
        self.host = host
    }

    /// Passkeys (navigator.credentials, TernPasskeys.swift).
    private lazy var passkeys = TernPasskeys(host: host) { [weak self] id, v in self?.answer(id, v) }

    // MARK: Start, reset

    /// start tells Go what navigator and matchMedia report, before Start,
    /// and watches the network.
    func start() {
        TernnativeSetLanguages(Foundation.Locale.preferredLanguages.joined(separator: ","))
        // Intl's default locale: the region format the user chose. Locale.current
        // takes its language from the app's localizations, so an app with only
        // English would format as en_DE; AppleLocale is the setting itself.
        TernnativeSetLocale(UserDefaults.standard.string(forKey: "AppleLocale") ?? Foundation.Locale.current.identifier)
        TernnativeSetPasskeys(true)
        let (platform, model, system, version) = TernDevice.device()
        let info = Foundation.Bundle.main.infoDictionary
        TernnativeSetDevice(platform, model, system, version,
                            info?["CFBundleShortVersionString"] as? String ?? "", info?["CFBundleVersion"] as? String ?? "")
        network.pathUpdateHandler = { [weak self] path in
            let on = path.status == .satisfied
            DispatchQueue.main.async {
                guard let self, self.online != on else { return }
                self.online = on
                TernnativeSetOnline(on)
            }
        }
        network.start(queue: DispatchQueue(label: "land.tern.network"))
        // The files the last launch picked.
        try? FileManager.default.removeItem(at: filesDir)
    }

    /// device is deviceInfo()'s platform, model (the machine identifier,
    /// which Go names), system and version. The Simulator's model is the
    /// device it simulates.
    static func device() -> (String, String, String, String) {
        var u = utsname()
        uname(&u)
        var machine = withUnsafeBytes(of: &u.machine) { String(decoding: $0.prefix { $0 != 0 }, as: UTF8.self) }
        if let sim = ProcessInfo.processInfo.environment["SIMULATOR_MODEL_IDENTIFIER"] { machine = sim }
        #if targetEnvironment(macCatalyst)
        var size = 0
        sysctlbyname("hw.model", nil, &size, nil, 0)
        var buf = [CChar](repeating: 0, count: max(size, 1))
        sysctlbyname("hw.model", &buf, &size, nil, 0)
        let v = ProcessInfo.processInfo.operatingSystemVersion
        let mac = String(cString: buf)
        return ("mac", mac.isEmpty ? "Mac" : mac, "macOS", v.patchVersion > 0 ? "\(v.majorVersion).\(v.minorVersion).\(v.patchVersion)" : "\(v.majorVersion).\(v.minorVersion)")
        #else
        return ("ios", machine, UIDevice.current.systemName, UIDevice.current.systemVersion)
        #endif
    }

    /// reset ends the requests of an app a reload replaced.
    func reset() {
        generation += 1
        gets.removeAll()
        watches.removeAll()
        updateLocation()
        pendingShare = nil
        pendingPick = nil
        pasteButton?.finish(nil)
        passkeys.reset()
    }

    /// handle does what a device patch asks.
    func handle(_ id: Int, _ api: String, _ arg: String) {
        let args = (try? JSONSerialization.jsonObject(with: Foundation.Data(arg.utf8))) as? [String: Any] ?? [:]
        if host?.verbose == true { host?.log("device \(api) #\(id) \(arg)") }
        switch api {
        case "geo.get": locate(id, high: args["high"] as? Bool ?? false, maxAge: args["maxAge"] as? Double ?? 0, watch: false)
        case "geo.watch": locate(id, high: args["high"] as? Bool ?? false, maxAge: 0, watch: true)
        case "geo.stop":
            gets.removeValue(forKey: id)
            watches.removeValue(forKey: id)
            updateLocation()
        case "clip.write":
            UIPasteboard.general.string = args["text"] as? String ?? ""
            written = UIPasteboard.general.changeCount
            answer(id, ["value": NSNull()])
        case "clip.read": paste(id)
        case "share": share(id, args)
        case "file.open": openFile(id, args)
        case "file.photos": saveToPhotos(id, args)
        case "passkey.create", "passkey.get": passkeys.handle(id, api, args)
        case "locale.set": setLanguage(id, args["locale"] as? String ?? "")
        case "file.pick":
            pick(id, accept: args["accept"] as? String ?? "", multiple: args["multiple"] as? Bool ?? false,
                 capture: args["capture"] as? String, labels: args["labels"] as? [String: String] ?? [:],
                 anchor: (args["anchor"] as? [Any] ?? []).compactMap { ($0 as? NSNumber)?.intValue })
        default:
            if api.hasPrefix("notify.") || api.hasPrefix("push.") {
                // Notifications and push (TernNotifications.swift).
                let g = generation
                TernNotifications.shared.handle(id, api, args) { [weak self] v in self?.answer(id, v, generation: g) }
                return
            }
            fail(id, "NotSupportedError", "\(api) is not supported")
        }
    }

    // MARK: Language

    /// setLanguage makes the system's own views follow the app's language
    /// (setLocale; Go keeps it for navigator and Intl): AppleLanguages in
    /// the app's defaults is what Settings' per-app language sets, and iOS
    /// reads it when the app launches, so the photo library, the camera
    /// and the document picker speak it from the next launch. "" goes back
    /// to the phone's languages.
    private func setLanguage(_ id: Int, _ tag: String) {
        let d = UserDefaults.standard
        if tag.isEmpty {
            d.removeObject(forKey: "AppleLanguages")
        } else {
            let phone = d.persistentDomain(forName: UserDefaults.globalDomain)?["AppleLanguages"] as? [String] ?? Foundation.Locale.preferredLanguages
            d.set([tag] + phone.filter { $0.caseInsensitiveCompare(tag) != .orderedSame }, forKey: "AppleLanguages")
        }
        answer(id, ["value": NSNull()])
    }

    // MARK: Answers

    private func answer(_ id: Int, _ value: [String: Any], generation g: Int? = nil) {
        guard g == nil || g == generation else { return }
        guard let data = try? JSONSerialization.data(withJSONObject: value), let json = String(data: data, encoding: .utf8) else { return }
        TernnativeAnswer(id, json)
    }

    private func fail(_ id: Int, _ name: String, _ message: String, code: Int? = nil) {
        var v: [String: Any] = ["error": name, "message": message]
        if let code { v["code"] = code }
        answer(id, v)
    }

    // MARK: Geolocation

    private lazy var location: CLLocationManager = {
        let m = CLLocationManager()
        m.delegate = self
        return m
    }()
    /// Requests for one position, and watches, by id: whether each wants
    /// high accuracy.
    private var gets: [Int: Bool] = [:]
    private var watches: [Int: Bool] = [:]

    private func locate(_ id: Int, high: Bool, maxAge: Double, watch: Bool) {
        guard Foundation.Bundle.main.object(forInfoDictionaryKey: "NSLocationWhenInUseUsageDescription") != nil else {
            // tern.json's mobile.permissions.location is false.
            return fail(id, "GeolocationPositionError", "The app doesn't use the location (tern.json: mobile.permissions.location)", code: 1)
        }
        if !watch, maxAge > 0, let last = location.location, -last.timestamp.timeIntervalSinceNow * 1000 <= maxAge {
            return answer(id, ["value": position(last)])
        }
        if watch { watches[id] = high } else { gets[id] = high }
        switch location.authorizationStatus {
        case .notDetermined:
            location.requestWhenInUseAuthorization()
        case .denied, .restricted:
            denied()
        default:
            updateLocation()
        }
    }

    private func updateLocation() {
        if gets.isEmpty && watches.isEmpty {
            location.stopUpdatingLocation()
            return
        }
        let s = location.authorizationStatus
        guard s == .authorizedWhenInUse || s == .authorizedAlways else { return }
        let high = gets.values.contains(true) || watches.values.contains(true)
        location.desiredAccuracy = high ? kCLLocationAccuracyBest : kCLLocationAccuracyHundredMeters
        location.startUpdatingLocation()
    }

    private func denied() {
        let all = Array(gets.keys) + Array(watches.keys)
        gets.removeAll()
        watches.removeAll()
        for id in all { fail(id, "GeolocationPositionError", "User denied Geolocation", code: 1) }
        updateLocation()
    }

    private func position(_ l: CLLocation) -> [String: Any] {
        let c = l.coordinate
        func opt(_ v: Double, _ ok: Bool) -> Any { ok ? v : NSNull() }
        return [
            "coords": [
                "latitude": c.latitude, "longitude": c.longitude, "accuracy": l.horizontalAccuracy,
                "altitude": opt(l.altitude, l.verticalAccuracy > 0), "altitudeAccuracy": opt(l.verticalAccuracy, l.verticalAccuracy > 0),
                "heading": opt(l.course, l.course >= 0 && l.speed > 0), "speed": opt(l.speed, l.speed >= 0),
            ],
            "timestamp": (l.timestamp.timeIntervalSince1970 * 1000).rounded(),
        ]
    }

    public func locationManagerDidChangeAuthorization(_ m: CLLocationManager) {
        switch m.authorizationStatus {
        case .denied, .restricted: denied()
        case .authorizedWhenInUse, .authorizedAlways: updateLocation()
        default: break
        }
    }

    public func locationManager(_ m: CLLocationManager, didUpdateLocations locs: [CLLocation]) {
        guard let l = locs.last else { return }
        let p = position(l)
        let once = Array(gets.keys)
        gets.removeAll()
        for id in once { answer(id, ["value": p]) }
        for id in watches.keys { answer(id, ["value": p]) }
        updateLocation()
    }

    public func locationManager(_ m: CLLocationManager, didFailWithError error: Swift.Error) {
        let code = (error as? CLError)?.code
        if code == .locationUnknown { return }  // it keeps trying
        if code == .denied { return denied() }
        let once = Array(gets.keys)
        gets.removeAll()
        for id in once { fail(id, "GeolocationPositionError", error.localizedDescription, code: 2) }
        for id in watches.keys { fail(id, "GeolocationPositionError", error.localizedDescription, code: 2) }
        updateLocation()
    }

    // MARK: Clipboard

    /// The pasteboard's change count after the app's last writeText: what
    /// the app copied itself it reads without asking.
    private var written = -1
    private var pasteButton: TernPasteButton?

    /// paste answers navigator.clipboard.readText(). What another app
    /// copied, iOS lets an app read only after asking the user (Allow
    /// Paste), and refuses when it can't ask (PBErrorDomain 13, as in
    /// the Simulator); a tap on the system's paste button (UIPasteControl)
    /// is the user's permission and needs no asking. So, as Safari does,
    /// the host shows a Paste button by the element that was tapped: a tap
    /// on it pastes, a tap elsewhere rejects with NotAllowedError.
    private func paste(_ id: Int) {
        let pb = UIPasteboard.general
        guard pb.hasStrings else { return answer(id, ["value": ""]) }
        if pb.changeCount == written, let s = pb.string {
            return answer(id, ["value": s])
        }
        pasteButton?.finish(nil)
        guard let host, let window = host.view.window else {
            return fail(id, "NotAllowedError", "The user didn't allow the paste")
        }
        let g = generation
        let button = TernPasteButton(in: window, near: host.lastTapped()) { [weak self] text in
            guard let self else { return }
            self.pasteButton = nil
            if let text {
                self.answer(id, ["value": text], generation: g)
            } else {
                self.fail(id, "NotAllowedError", "The user didn't allow the paste")
            }
        }
        pasteButton = button
    }

    // MARK: Sharing

    private var pendingShare: Int?

    /// The share sheet's subject is the title; the text and URL are the items.
    private final class Subject: NSObject, UIActivityItemSource {
        let title: String
        let item: Any
        init(_ title: String, _ item: Any) {
            self.title = title
            self.item = item
        }
        func activityViewControllerPlaceholderItem(_: UIActivityViewController) -> Any { item }
        func activityViewController(_: UIActivityViewController, itemForActivityType _: UIActivity.ActivityType?) -> Any? { item }
        func activityViewController(_: UIActivityViewController, subjectForActivityType _: UIActivity.ActivityType?) -> String { title }
    }

    private func share(_ id: Int, _ args: [String: Any]) {
        let title = args["title"] as? String ?? ""
        let text = args["text"] as? String ?? ""
        var items: [Any] = []
        if !text.isEmpty { items.append(text) } else if !title.isEmpty { items.append(title) }
        if let s = args["url"] as? String, !s.isEmpty, let u = Foundation.URL(string: s) { items.append(u) }
        // Files: Go wrote each under its own name (navigator.share's files).
        for f in args["files"] as? [[String: Any]] ?? [] {
            if let path = f["path"] as? String, !path.isEmpty { items.append(Foundation.URL(fileURLWithPath: path)) }
        }
        guard let top = presenter(), !items.isEmpty else { return fail(id, "AbortError", "Nothing to share") }
        if !title.isEmpty { items[0] = Subject(title, items[0]) }
        let vc = UIActivityViewController(activityItems: items, applicationActivities: nil)
        // A popover on a Mac and an iPad: next to the element tapped (the
        // share button), else the screen's middle.
        if let pop = vc.popoverPresentationController {
            if let v = host?.lastTapped() {
                pop.sourceView = v
                pop.sourceRect = v.bounds
            } else {
                pop.sourceView = top.view
                pop.sourceRect = CGRect(x: top.view.bounds.midX, y: top.view.bounds.midY, width: 0, height: 0)
            }
        }
        let g = generation
        pendingShare = id
        vc.completionWithItemsHandler = { [weak self] _, completed, _, error in
            guard let self, self.pendingShare == id else { return }
            self.pendingShare = nil
            if completed {
                self.answer(id, ["value": NSNull()], generation: g)
            } else if let error {
                self.answer(id, ["error": "DataError", "message": error.localizedDescription], generation: g)
            } else {
                self.answer(id, ["error": "AbortError", "message": "Share canceled"], generation: g)
            }
        }
        top.present(vc, animated: true)
    }

    // MARK: Opening a file

    /// Quick Look's data source: the one file, until the preview closes.
    private final class Preview: NSObject, QLPreviewControllerDataSource, QLPreviewControllerDelegate {
        let url: Foundation.URL
        let done: () -> Void
        init(_ url: Foundation.URL, done: @escaping () -> Void) {
            self.url = url
            self.done = done
        }
        func numberOfPreviewItems(in _: QLPreviewController) -> Int { 1 }
        func previewController(_: QLPreviewController, previewItemAt _: Int) -> QLPreviewItem { url as NSURL }
        func previewControllerDidDismiss(_: QLPreviewController) { done() }
    }

    private var preview: Preview?

    /// openFile shows a file Go wrote to disk in Quick Look, whose share
    /// button saves, prints or sends it; a type Quick Look can't show goes
    /// to the share sheet. It answers when the user closes it.
    private func openFile(_ id: Int, _ args: [String: Any]) {
        guard let path = args["path"] as? String, !path.isEmpty, FileManager.default.fileExists(atPath: path) else {
            return fail(id, "NotFoundError", "No such file")
        }
        guard let top = presenter() else { return fail(id, "InvalidStateError", "Nothing to show it on") }
        let url = Foundation.URL(fileURLWithPath: path)
        let g = generation
        #if targetEnvironment(macCatalyst)
        // Mac Catalyst has no canPreview: Quick Look shows what it can.
        let previews = true
        #else
        let previews = QLPreviewController.canPreview(url as NSURL)
        #endif
        if previews {
            let p = Preview(url) { [weak self] in
                self?.preview = nil
                self?.answer(id, ["value": NSNull()], generation: g)
            }
            preview = p
            let vc = QLPreviewController()
            vc.dataSource = p
            vc.delegate = p
            top.present(vc, animated: true)
            return
        }
        let vc = UIActivityViewController(activityItems: [url], applicationActivities: nil)
        if let pop = vc.popoverPresentationController {
            if let v = host?.lastTapped() {
                pop.sourceView = v
                pop.sourceRect = v.bounds
            } else {
                pop.sourceView = top.view
                pop.sourceRect = CGRect(x: top.view.bounds.midX, y: top.view.bounds.midY, width: 0, height: 0)
            }
        }
        vc.completionWithItemsHandler = { [weak self] _, _, _, _ in self?.answer(id, ["value": NSNull()], generation: g) }
        top.present(vc, animated: true)
    }

    /// saveToPhotos adds an image or a video file to the photo library,
    /// asking to add to it the first time (NSPhotoLibraryAddUsageDescription:
    /// tern.json's mobile.permissions names "photos").
    private func saveToPhotos(_ id: Int, _ args: [String: Any]) {
        guard let path = args["path"] as? String, !path.isEmpty, FileManager.default.fileExists(atPath: path) else {
            return fail(id, "NotFoundError", "No such file")
        }
        let type = args["type"] as? String ?? ""
        guard type.hasPrefix("image/") || type.hasPrefix("video/") else {
            return fail(id, "NotSupportedError", "Only images and videos go to Photos")
        }
        guard Foundation.Bundle.main.object(forInfoDictionaryKey: "NSPhotoLibraryAddUsageDescription") != nil else {
            return fail(id, "NotAllowedError", "The app doesn't ask to add to Photos: name \"photos\" in tern.json's mobile.permissions")
        }
        let url = Foundation.URL(fileURLWithPath: path)
        let g = generation
        PHPhotoLibrary.requestAuthorization(for: .addOnly) { [weak self] status in
            guard status == .authorized || status == .limited else {
                DispatchQueue.main.async { self?.fail(id, "NotAllowedError", "Adding to Photos isn't allowed") }
                return
            }
            PHPhotoLibrary.shared().performChanges({
                let r = PHAssetCreationRequest.forAsset()
                let o = PHAssetResourceCreationOptions()
                o.originalFilename = args["name"] as? String
                // The type, which Photos otherwise takes from the file's
                // extension: a file without one is refused (3302).
                if let ut = UTType(mimeType: type) { o.uniformTypeIdentifier = ut.identifier }
                r.addResource(with: type.hasPrefix("video/") ? .video : .photo, fileURL: url, options: o)
            }) { ok, error in
                DispatchQueue.main.async {
                    if ok {
                        self?.answer(id, ["value": NSNull()], generation: g)
                    } else {
                        self?.fail(id, "DataError", error?.localizedDescription ?? "Photos didn't take the file")
                    }
                }
            }
        }
    }

    private func presenter() -> UIViewController? {
        var vc: UIViewController? = host
        while let p = vc?.presentedViewController, !p.isBeingDismissed { vc = p }
        return vc
    }

    // MARK: Files

    private var pendingPick: Int?

    private var filesDir: Foundation.URL {
        TernMac.directory(.cachesDirectory)!.appendingPathComponent("tern-files")
    }

    /// The types accept allows: MIME types (image/png), wildcards
    /// (image/*) and extensions (.pdf).
    private func types(_ accept: String) -> [UTType] {
        var out: [UTType] = []
        for raw in accept.split(separator: ",") {
            let a = raw.trimmingCharacters(in: .whitespaces).lowercased()
            if a.isEmpty { continue }
            switch a {
            case "image/*": out.append(.image)
            case "video/*": out.append(.movie)
            case "audio/*": out.append(.audio)
            default:
                if a.hasPrefix(".") {
                    if let t = UTType(filenameExtension: String(a.dropFirst())) { out.append(t) }
                } else if let t = UTType(mimeType: a) {
                    out.append(t)
                }
            }
        }
        return out
    }

    private func pick(_ id: Int, accept: String, multiple: Bool, capture: String?, labels: [String: String], anchor: [Int] = []) {
        // The menu's texts come from Tern's i18n (tern.native.file.*); else UIKit's own.
        let label = { (key: String, english: String) -> String in
            labels[key] ?? Foundation.Bundle(for: UIApplication.self).localizedString(forKey: english, value: english, table: nil)
        }
        guard let top = presenter() else { return answer(id, ["value": []]) }
        let ts = types(accept)
        let images = ts.isEmpty || ts.contains { $0.conforms(to: .image) }
        let videos = ts.isEmpty || ts.contains { $0.conforms(to: .movie) }
        let mediaOnly = !ts.isEmpty && ts.allSatisfy { $0.conforms(to: .image) || $0.conforms(to: .movie) }
        let camera = cameraTypes(images: images, videos: videos)
        pendingPick = id
        // capture: straight to the camera, as in a browser.
        if capture != nil, mediaOnly, !camera.isEmpty {
            return presentCamera(top, types: camera, front: capture == "user")
        }
        // A field that takes any file, or images or videos: a menu, as
        // Safari shows. Only other types: the document picker.
        guard images || videos else {
            return presentDocuments(top, ts, multiple: multiple)
        }
        // A menu at the input (the paperclip), as Safari and Messages
        // show: Photo Library, Take Photo, Choose File with their symbols.
        if #available(iOS 17.4, *), let src = anchor.lazy.compactMap({ self.host?.shownView($0) }).first ?? host?.lastTapped(),
           src.window != nil, src.window == top.view.window
        {
            let gen = generation
            // In the presenting controller's view: a menu needs one.
            let b = MenuSource(frame: src.convert(src.bounds, to: top.view))
            var acts: [UIAction] = [UIAction(title: label("library", "Photo Library"), image: UIKit.UIImage(systemName: "photo.on.rectangle")) { [weak self, weak top, weak b] _ in
                b?.picked = true
                guard let self, let top else { return }
                self.presentPhotos(top, images: images, videos: videos, multiple: multiple)
            }]
            if !camera.isEmpty {
                let title = camera.contains(UTType.movie.identifier) ? label("cameraVideo", "Take Photo or Video") : label("camera", "Take Photo")
                acts.append(UIAction(title: title, image: UIKit.UIImage(systemName: "camera")) { [weak self, weak top, weak b] _ in
                    b?.picked = true
                    guard let self, let top else { return }
                    self.presentCamera(top, types: camera, front: capture == "user")
                })
            }
            acts.append(UIAction(title: label("files", "Choose File"), image: UIKit.UIImage(systemName: "folder")) { [weak self, weak top, weak b] _ in
                b?.picked = true
                guard let self, let top else { return }
                self.presentDocuments(top, ts, multiple: multiple)
            })
            b.menu = UIMenu(children: acts)
            b.showsMenuAsPrimaryAction = true
            // Closed without a choice: the field gets no files (cancel).
            b.closed = { [weak self] picked in
                guard let self, !picked else { return }
                self.finishPick([], generation: gen)
            }
            top.view.addSubview(b)
            b.performPrimaryAction()
            return
        }
        let sheet = UIAlertController(title: nil, message: nil, preferredStyle: .actionSheet)
        sheet.addAction(UIAlertAction(title: label("library", "Photo Library"), style: .default) { [weak self, weak top] _ in
            guard let self, let top else { return }
            self.presentPhotos(top, images: images, videos: videos, multiple: multiple)
        })
        if !camera.isEmpty {
            let title = camera.contains(UTType.movie.identifier) ? label("cameraVideo", "Take Photo or Video") : label("camera", "Take Photo")
            sheet.addAction(UIAlertAction(title: title, style: .default) { [weak self, weak top] _ in
                guard let self, let top else { return }
                self.presentCamera(top, types: camera, front: capture == "user")
            })
        }
        sheet.addAction(UIAlertAction(title: label("files", "Choose File"), style: .default) { [weak self, weak top] _ in
            guard let self, let top else { return }
            self.presentDocuments(top, ts, multiple: multiple)
        })
        sheet.addAction(UIAlertAction(title: label("cancel", "Cancel"), style: .cancel) { [weak self] _ in
            guard let self else { return }
            self.finishPick([], generation: self.generation)
        })
        // An action sheet from the input (or the label or button around
        // it): before iOS 26 an iPhone shows it at the bottom of the screen
        // whatever its source; iOS 26 shows it over its source, and in the
        // middle of the screen without one. An iPad and a Mac show a
        // popover, which needs a source. The input's node comes first: the
        // view tapped may be a large one behind it (an input with
        // opacity: 0 over a button takes no touches in UIKit).
        if let pop = sheet.popoverPresentationController {
            if let v = anchor.lazy.compactMap({ self.host?.shownView($0) }).first ?? host?.lastTapped() {
                pop.sourceView = v
                pop.sourceRect = v.bounds
            } else if top.traitCollection.horizontalSizeClass != .compact {
                pop.sourceView = top.view
                pop.sourceRect = CGRect(x: top.view.bounds.midX, y: top.view.bounds.maxY, width: 0, height: 0)
                pop.permittedArrowDirections = [.down]
            }
        }
        top.present(sheet, animated: true)
    }

    /// cameraTypes is what the camera may take for the field: photos, and
    /// videos when the app may record sound; none without a camera or
    /// without NSCameraUsageDescription (presenting it would crash).
    private func cameraTypes(images: Bool, videos: Bool) -> [String] {
        guard UIImagePickerController.isSourceTypeAvailable(.camera),
              Foundation.Bundle.main.object(forInfoDictionaryKey: "NSCameraUsageDescription") != nil
        else { return [] }
        let available = UIImagePickerController.availableMediaTypes(for: .camera) ?? []
        var out: [String] = []
        if images, available.contains(UTType.image.identifier) { out.append(UTType.image.identifier) }
        if videos, available.contains(UTType.movie.identifier),
           Foundation.Bundle.main.object(forInfoDictionaryKey: "NSMicrophoneUsageDescription") != nil
        {
            out.append(UTType.movie.identifier)
        }
        return out
    }

    private func presentCamera(_ top: UIViewController, types: [String], front: Bool) {
        let cam = UIImagePickerController()
        cam.sourceType = .camera
        cam.mediaTypes = types
        if front, UIImagePickerController.isCameraDeviceAvailable(.front) { cam.cameraDevice = .front }
        cam.delegate = self
        top.present(cam, animated: true)
    }

    private func presentPhotos(_ top: UIViewController, images: Bool, videos: Bool, multiple: Bool) {
        // The photo picker runs out of process: it needs no permission.
        var conf = PHPickerConfiguration()
        conf.filter = images && videos ? .any(of: [.images, .videos]) : videos ? .videos : .images
        conf.selectionLimit = multiple ? 0 : 1
        conf.preferredAssetRepresentationMode = .compatible
        let picker = PHPickerViewController(configuration: conf)
        picker.delegate = self
        top.present(picker, animated: true)
    }

    private func presentDocuments(_ top: UIViewController, _ ts: [UTType], multiple: Bool) {
        let doc = UIDocumentPickerViewController(forOpeningContentTypes: ts.isEmpty ? [.item] : ts, asCopy: true)
        doc.allowsMultipleSelection = multiple
        doc.delegate = self
        top.present(doc, animated: true)
    }

    /// keep copies a picked file into the app's files and describes it.
    private func keep(_ from: Foundation.URL, name: String) -> [String: Any]? {
        let dir = filesDir.appendingPathComponent(Foundation.UUID().uuidString)
        do {
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            let to = dir.appendingPathComponent(name.isEmpty ? from.lastPathComponent : name)
            try FileManager.default.copyItem(at: from, to: to)
            return describe(to)
        } catch {
            host?.log("file.pick: \(error.localizedDescription)")
            return nil
        }
    }

    private func describe(_ u: Foundation.URL) -> [String: Any] {
        let attrs = try? FileManager.default.attributesOfItem(atPath: u.path)
        let size = (attrs?[.size] as? NSNumber)?.intValue ?? 0
        let modified = (attrs?[.modificationDate] as? Foundation.Date) ?? Foundation.Date()
        let mime = UTType(filenameExtension: u.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
        return ["path": u.path, "name": u.lastPathComponent, "type": mime, "size": size,
                "lastModified": (modified.timeIntervalSince1970 * 1000).rounded()]
    }

    private func finishPick(_ files: [[String: Any]], generation g: Int) {
        guard let id = pendingPick else { return }
        pendingPick = nil
        answer(id, ["value": files], generation: g)
    }

    public func picker(_ picker: PHPickerViewController, didFinishPicking results: [PHPickerResult]) {
        picker.dismiss(animated: true)
        let g = generation
        if results.isEmpty { return finishPick([], generation: g) }
        var files = [[String: Any]?](repeating: nil, count: results.count)
        let lock = NSLock()
        let group = DispatchGroup()
        for (i, r) in results.enumerated() {
            let p = r.itemProvider
            // The photo's own JPEG, PNG or GIF; anything else (HEIC) as
            // JPEG, as Safari does; a video as a movie.
            let web: [UTType] = [.jpeg, .png, .gif, .webP]
            let own = p.registeredTypeIdentifiers.compactMap(UTType.init).first { t in web.contains(t) }
            let type: UTType = own ?? (p.hasItemConformingToTypeIdentifier(UTType.movie.identifier) ? .mpeg4Movie : .jpeg)
            let base = p.suggestedName ?? "IMG_\(i + 1)"
            let name = base + "." + (type.preferredFilenameExtension ?? "jpg")
            group.enter()
            p.loadFileRepresentation(forTypeIdentifier: type.identifier) { [weak self] url, err in
                defer { group.leave() }
                guard let self, let url else {
                    if let err { DispatchQueue.main.async { self?.host?.log("file.pick: \(err.localizedDescription)") } }
                    return
                }
                // The file is gone after this returns: copied here.
                let f = self.keep(url, name: name)
                lock.lock()
                files[i] = f
                lock.unlock()
            }
        }
        group.notify(queue: .main) { [weak self] in
            self?.finishPick(files.compactMap { $0 }, generation: g)
        }
    }

    public func imagePickerController(_ picker: UIImagePickerController, didFinishPickingMediaWithInfo info: [UIImagePickerController.InfoKey: Any]) {
        picker.dismiss(animated: true)
        let g = generation
        let stamp = Int(Foundation.Date().timeIntervalSince1970)
        if let movie = info[.mediaURL] as? Foundation.URL {
            return finishPick([keep(movie, name: "VID_\(stamp).mov")].compactMap { $0 }, generation: g)
        }
        guard let image = info[.originalImage] as? UIKit.UIImage else { return finishPick([], generation: g) }
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            guard let self else { return }
            let dir = self.filesDir.appendingPathComponent(Foundation.UUID().uuidString)
            let to = dir.appendingPathComponent("IMG_\(stamp).jpg")
            var files: [[String: Any]] = []
            if let data = image.jpegData(compressionQuality: 0.9),
               (try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)) != nil,
               (try? data.write(to: to)) != nil
            {
                files.append(self.describe(to))
            }
            DispatchQueue.main.async { self.finishPick(files, generation: g) }
        }
    }

    public func imagePickerControllerDidCancel(_ picker: UIImagePickerController) {
        picker.dismiss(animated: true)
        finishPick([], generation: generation)
    }

    public func documentPicker(_: UIDocumentPickerViewController, didPickDocumentsAt urls: [Foundation.URL]) {
        finishPick(urls.compactMap { keep($0, name: $0.lastPathComponent) }, generation: generation)
    }

    public func documentPickerWasCancelled(_: UIDocumentPickerViewController) {
        finishPick([], generation: generation)
    }
}

/// The system's paste button (UIPasteControl) in a callout above a view,
/// as Safari shows one for navigator.clipboard.readText(): a tap on it
/// reads the pasteboard without iOS's Allow Paste alert; a tap anywhere
/// else closes it. done gets the text, or nil.
final class TernPasteButton: UIView {
    private let done: (String?) -> Void
    private var finished = false
    private let control: UIPasteControl

    init(in window: UIWindow, near anchor: UIView?, done: @escaping (String?) -> Void) {
        self.done = done
        let config = UIPasteControl.Configuration()
        config.displayMode = .labelOnly
        config.cornerStyle = .capsule
        control = UIPasteControl(configuration: config)
        super.init(frame: window.bounds)
        autoresizingMask = [.flexibleWidth, .flexibleHeight]
        pasteConfiguration = UIPasteConfiguration(acceptableTypeIdentifiers: [UTType.plainText.identifier, UTType.utf8PlainText.identifier, UTType.text.identifier])
        control.target = self
        addSubview(control)
        let size = control.systemLayoutSizeFitting(UIView.layoutFittingCompressedSize)
        let w = max(size.width, 88), h = max(size.height, 44)
        let safe = window.bounds.inset(by: window.safeAreaInsets).insetBy(dx: 8, dy: 8)
        var frame: CGRect
        if let anchor, anchor.window === window {
            let r = anchor.convert(anchor.bounds, to: window)
            frame = CGRect(x: r.midX - w / 2, y: r.minY - h - 8, width: w, height: h)
            if frame.minY < safe.minY { frame.origin.y = r.maxY + 8 }
        } else {
            frame = CGRect(x: window.bounds.midX - w / 2, y: safe.maxY - h - 16, width: w, height: h)
        }
        frame.origin.x = min(max(frame.minX, safe.minX), safe.maxX - w)
        control.frame = frame
        accessibilityViewIsModal = true
        window.addSubview(self)
        UIAccessibility.post(notification: .layoutChanged, argument: control)
    }

    required init?(coder: NSCoder) { fatalError() }

    // A tap outside the button closes it.
    override func touchesEnded(_ touches: Set<UITouch>, with event: UIEvent?) {
        finish(nil)
    }

    override func accessibilityPerformEscape() -> Bool {
        finish(nil)
        return true
    }

    override func canPaste(_ itemProviders: [NSItemProvider]) -> Bool { true }

    override func paste(itemProviders: [NSItemProvider]) {
        guard let p = itemProviders.first(where: { $0.canLoadObject(ofClass: NSString.self) }) else { return finish("") }
        _ = p.loadObject(ofClass: NSString.self) { [weak self] s, _ in
            DispatchQueue.main.async { self?.finish((s as? String) ?? "") }
        }
    }

    func finish(_ text: String?) {
        guard !finished else { return }
        finished = true
        removeFromSuperview()
        done(text)
    }
}

/// MenuSource is a clear button over a file input that shows its source
/// menu (UIControl.performPrimaryAction), then goes; closed tells
/// whether an item was picked.
@available(iOS 17.4, *)
final class MenuSource: UIButton {
    var closed: ((Bool) -> Void)?
    override func contextMenuInteraction(_ interaction: UIContextMenuInteraction, willEndFor configuration: UIContextMenuConfiguration, animator: (any UIContextMenuInteractionAnimating)?) {
        super.contextMenuInteraction(interaction, willEndFor: configuration, animator: animator)
        // The next tap goes to the page again (the input), not this button.
        isUserInteractionEnabled = false
        // An item's action runs as the menu closes: after the closing
        // animation, picked or not is known.
        let done = { [weak self] in
            guard let self else { return }
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) {
                let picked = self.picked
                self.removeFromSuperview()
                self.closed?(picked)
                self.closed = nil
            }
        }
        if let animator { animator.addCompletion(done) } else { done() }
    }
    var picked = false
}

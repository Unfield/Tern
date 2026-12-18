import CoreLocation
import Network
import PhotosUI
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
//   clip.write, clip.read          UIPasteboard (iOS asks before a paste)
//   share                          UIActivityViewController
//   file.pick                      PHPickerViewController for images and
//                                  videos (no permission), the camera
//                                  (UIImagePickerController) for capture,
//                                  the document picker for other files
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
    var base: CGFloat = 1 { didSet { alpha = isHighlighted ? base * 0.5 : base } }
    public override var isHighlighted: Bool {
        didSet { alpha = isHighlighted ? base * 0.5 : base }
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
        TernnativeSetLanguages(Locale.preferredLanguages.joined(separator: ","))
        // Intl's default locale: the region format the user chose. Locale.current
        // takes its language from the app's localizations, so an app with only
        // English would format as en_DE; AppleLocale is the setting itself.
        TernnativeSetLocale(UserDefaults.standard.string(forKey: "AppleLocale") ?? Locale.current.identifier)
        TernnativeSetPasskeys(true)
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

    /// reset ends the requests of an app a reload replaced.
    func reset() {
        generation += 1
        gets.removeAll()
        watches.removeAll()
        updateLocation()
        pendingShare = nil
        pendingPick = nil
        passkeys.reset()
    }

    /// handle does what a device patch asks.
    func handle(_ id: Int, _ api: String, _ arg: String) {
        let args = (try? JSONSerialization.jsonObject(with: Data(arg.utf8))) as? [String: Any] ?? [:]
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
            answer(id, ["value": NSNull()])
        case "clip.read": paste(id)
        case "share": share(id, args)
        case "passkey.create", "passkey.get": passkeys.handle(id, api, args)
        case "file.pick":
            pick(id, accept: args["accept"] as? String ?? "", multiple: args["multiple"] as? Bool ?? false,
                 capture: args["capture"] as? String)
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
        guard Bundle.main.object(forInfoDictionaryKey: "NSLocationWhenInUseUsageDescription") != nil else {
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

    public func locationManager(_ m: CLLocationManager, didFailWithError error: Error) {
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

    private func paste(_ id: Int) {
        let pb = UIPasteboard.general
        guard pb.hasStrings else { return answer(id, ["value": ""]) }
        // From another app, iOS asks the user first (Allow Paste); the
        // read waits for the answer, and is nil if they don't allow it.
        if let s = pb.string {
            answer(id, ["value": s])
        } else {
            fail(id, "NotAllowedError", "The user didn't allow the paste")
        }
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
        if let s = args["url"] as? String, !s.isEmpty, let u = URL(string: s) { items.append(u) }
        // Files: Go wrote each under its own name (navigator.share's files).
        for f in args["files"] as? [[String: Any]] ?? [] {
            if let path = f["path"] as? String, !path.isEmpty { items.append(URL(fileURLWithPath: path)) }
        }
        guard let top = presenter(), !items.isEmpty else { return fail(id, "AbortError", "Nothing to share") }
        if !title.isEmpty { items[0] = Subject(title, items[0]) }
        let vc = UIActivityViewController(activityItems: items, applicationActivities: nil)
        vc.popoverPresentationController?.sourceView = top.view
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

    private func presenter() -> UIViewController? {
        var vc: UIViewController? = host
        while let p = vc?.presentedViewController, !p.isBeingDismissed { vc = p }
        return vc
    }

    // MARK: Files

    private var pendingPick: Int?

    private var filesDir: URL {
        FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask)[0].appendingPathComponent("tern-files")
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

    private func pick(_ id: Int, accept: String, multiple: Bool, capture: String?) {
        guard let top = presenter() else { return answer(id, ["value": []]) }
        let ts = types(accept)
        let media = !ts.isEmpty && ts.allSatisfy { $0.conforms(to: .image) || $0.conforms(to: .movie) }
        pendingPick = id
        if capture != nil, media, UIImagePickerController.isSourceTypeAvailable(.camera) {
            let cam = UIImagePickerController()
            cam.sourceType = .camera
            cam.mediaTypes = ts.contains { $0.conforms(to: .movie) } && !ts.contains { $0.conforms(to: .image) }
                ? [UTType.movie.identifier] : [UTType.image.identifier]
            cam.cameraDevice = capture == "user" ? .front : .rear
            cam.delegate = self
            top.present(cam, animated: true)
            return
        }
        if media {
            // The photo picker runs out of process: it needs no permission.
            var conf = PHPickerConfiguration()
            let images = ts.contains { $0.conforms(to: .image) }, videos = ts.contains { $0.conforms(to: .movie) }
            conf.filter = images && videos ? .any(of: [.images, .videos]) : videos ? .videos : .images
            conf.selectionLimit = multiple ? 0 : 1
            conf.preferredAssetRepresentationMode = .compatible
            let picker = PHPickerViewController(configuration: conf)
            picker.delegate = self
            top.present(picker, animated: true)
            return
        }
        let doc = UIDocumentPickerViewController(forOpeningContentTypes: ts.isEmpty ? [.item] : ts, asCopy: true)
        doc.allowsMultipleSelection = multiple
        doc.delegate = self
        top.present(doc, animated: true)
    }

    /// keep copies a picked file into the app's files and describes it.
    private func keep(_ from: URL, name: String) -> [String: Any]? {
        let dir = filesDir.appendingPathComponent(UUID().uuidString)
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

    private func describe(_ u: URL) -> [String: Any] {
        let attrs = try? FileManager.default.attributesOfItem(atPath: u.path)
        let size = (attrs?[.size] as? NSNumber)?.intValue ?? 0
        let modified = (attrs?[.modificationDate] as? Date) ?? Date()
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
        let stamp = Int(Date().timeIntervalSince1970)
        if let movie = info[.mediaURL] as? URL {
            return finishPick([keep(movie, name: "VID_\(stamp).mov")].compactMap { $0 }, generation: g)
        }
        guard let image = info[.originalImage] as? UIImage else { return finishPick([], generation: g) }
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            guard let self else { return }
            let dir = self.filesDir.appendingPathComponent(UUID().uuidString)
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

    public func documentPicker(_: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) {
        finishPick(urls.compactMap { keep($0, name: $0.lastPathComponent) }, generation: generation)
    }

    public func documentPickerWasCancelled(_: UIDocumentPickerViewController) {
        finishPick([], generation: generation)
    }
}

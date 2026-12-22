import Foundation
import AVFoundation
import UIKit

// The QR scanner's iOS glue (package qrscanner): a full-screen camera
// view with AVFoundation's metadata output reading QR codes, which works
// on every iOS version the host supports and needs no VisionKit. The first
// code read answers; the close button answers nil. Go checks the options
// and keeps the error names to its list.
final class QRScannerModule: TernModule {
    private var scanner: QRScannerController?

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        switch method {
        case "scan":
            let o = args.first as? [String: Any] ?? [:]
            DispatchQueue.main.async { self.scan(o, reply) }
        case "availability":
            if let reason = Self.unavailable() {
                reply.value(["available": false, "reason": reason])
            } else {
                reply.value(["available": true])
            }
        default: super.call(method, args, reply)
        }
    }

    /// Why scan can't open the scanner, or nil when it can.
    static func unavailable() -> String? {
        if Foundation.Bundle.main.object(forInfoDictionaryKey: "NSCameraUsageDescription") == nil { return "notAllowed" }
        if AVCaptureDevice.default(for: .video) == nil { return "noCamera" }
        switch AVCaptureDevice.authorizationStatus(for: .video) {
        case .denied, .restricted: return "notAllowed"
        default: return nil
        }
    }

    private func scan(_ o: [String: Any], _ reply: TernReply) {
        if scanner != nil { return reply.fail("InvalidStateError", "a QR scanner is already open") }
        // iOS ends an app that opens the camera without a usage
        // description (tern.json's mobile.permissions.camera: false).
        guard Foundation.Bundle.main.object(forInfoDictionaryKey: "NSCameraUsageDescription") != nil else {
            return reply.fail("NotAllowedError", "the app doesn't use the camera: tern.json's mobile.permissions.camera is false")
        }
        guard AVCaptureDevice.default(for: .video) != nil else {
            return reply.fail("NotFoundError", "this device has no camera")
        }
        switch AVCaptureDevice.authorizationStatus(for: .video) {
        case .authorized: present(o, reply)
        case .notDetermined:
            AVCaptureDevice.requestAccess(for: .video) { ok in
                DispatchQueue.main.async {
                    if ok { self.present(o, reply) } else { reply.fail("NotAllowedError", "the user didn't allow the camera") }
                }
            }
        default: reply.fail("NotAllowedError", "the camera is off for this app in Settings")
        }
    }

    private func present(_ o: [String: Any], _ reply: TernReply) {
        if scanner != nil { return reply.fail("InvalidStateError", "a QR scanner is already open") }
        guard var top: UIViewController = host else { return reply.fail("OperationError", "the app has no window") }
        while let p = top.presentedViewController, !p.isBeingDismissed { top = p }
        let vc = QRScannerController(
            prompt: o["prompt"] as? String ?? "Point the camera at a QR code.",
            cancel: o["cancel"] as? String ?? "Cancel"
        ) { [weak self] result in
            self?.scanner = nil
            switch result {
            case .success(let text): reply.value(text)
            case .failure(let e): reply.fail("OperationError", e.localizedDescription)
            }
        }
        scanner = vc
        top.present(vc, animated: true)
    }

    override func reset() {
        scanner?.finish(.success(nil))
        scanner = nil
    }
}

/// The scanner: the camera's picture, a viewfinder, a prompt and a close
/// button.
final class QRScannerController: UIViewController, AVCaptureMetadataOutputObjectsDelegate {
    private let session = AVCaptureSession()
    private let queue = DispatchQueue(label: "land.tern.qrscanner")
    private var preview: AVCaptureVideoPreviewLayer?
    private let prompt: String
    private let cancel: String
    private var done: ((Swift.Result<String?, Swift.Error>) -> Void)?

    init(prompt: String, cancel: String, done: @escaping (Swift.Result<String?, Swift.Error>) -> Void) {
        self.prompt = prompt
        self.cancel = cancel
        self.done = done
        super.init(nibName: nil, bundle: nil)
        modalPresentationStyle = .fullScreen
    }

    @available(*, unavailable)
    required init?(coder: NSCoder) { fatalError("init(coder:) is not used") }

    override var preferredStatusBarStyle: UIStatusBarStyle { .lightContent }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .black
        do {
            try configure()
        } catch {
            // Answered once the sheet is up, so that it can close.
            DispatchQueue.main.async { self.finish(.failure(error)) }
            return
        }
        let layer = AVCaptureVideoPreviewLayer(session: session)
        layer.videoGravity = .resizeAspectFill
        view.layer.addSublayer(layer)
        preview = layer
        addChrome()
        queue.async { [session] in session.startRunning() }
    }

    private func configure() throws {
        guard let camera = AVCaptureDevice.default(for: .video) else {
            throw NSError(domain: "tern.qrscanner", code: 1, userInfo: [NSLocalizedDescriptionKey: "this device has no camera"])
        }
        let input = try AVCaptureDeviceInput(device: camera)
        let output = AVCaptureMetadataOutput()
        guard session.canAddInput(input), session.canAddOutput(output) else {
            throw NSError(domain: "tern.qrscanner", code: 2, userInfo: [NSLocalizedDescriptionKey: "the camera can't read codes"])
        }
        session.addInput(input)
        session.addOutput(output)
        guard output.availableMetadataObjectTypes.contains(.qr) else {
            throw NSError(domain: "tern.qrscanner", code: 3, userInfo: [NSLocalizedDescriptionKey: "the camera can't read QR codes"])
        }
        output.metadataObjectTypes = [.qr]
        output.setMetadataObjectsDelegate(self, queue: .main)
    }

    private func addChrome() {
        let frame = UIView()
        frame.translatesAutoresizingMaskIntoConstraints = false
        frame.layer.borderColor = UIColor.white.withAlphaComponent(0.9).cgColor
        frame.layer.borderWidth = 3
        frame.layer.cornerRadius = 20
        frame.isAccessibilityElement = false
        view.addSubview(frame)

        let label = UILabel()
        label.translatesAutoresizingMaskIntoConstraints = false
        label.text = prompt
        label.textColor = .white
        label.font = .preferredFont(forTextStyle: .headline)
        label.adjustsFontForContentSizeCategory = true
        label.numberOfLines = 0
        label.textAlignment = .center
        label.layer.shadowColor = UIColor.black.cgColor
        label.layer.shadowOpacity = 0.6
        label.layer.shadowRadius = 4
        label.layer.shadowOffset = .zero
        view.addSubview(label)

        let close = UIButton(type: .system)
        close.translatesAutoresizingMaskIntoConstraints = false
        close.setImage(UIKit.UIImage(systemName: "xmark", withConfiguration: UIKit.UIImage.SymbolConfiguration(pointSize: 17, weight: .semibold)), for: .normal)
        close.tintColor = .white
        close.backgroundColor = UIColor.black.withAlphaComponent(0.45)
        close.layer.cornerRadius = 22
        close.accessibilityLabel = cancel
        close.addTarget(self, action: #selector(closeTapped), for: .touchUpInside)
        view.addSubview(close)

        let g = view.safeAreaLayoutGuide
        NSLayoutConstraint.activate([
            frame.centerXAnchor.constraint(equalTo: view.centerXAnchor),
            frame.centerYAnchor.constraint(equalTo: view.centerYAnchor),
            frame.widthAnchor.constraint(equalTo: view.widthAnchor, multiplier: 0.68),
            frame.heightAnchor.constraint(equalTo: frame.widthAnchor),
            label.topAnchor.constraint(equalTo: frame.bottomAnchor, constant: 28),
            label.leadingAnchor.constraint(equalTo: g.leadingAnchor, constant: 24),
            label.trailingAnchor.constraint(equalTo: g.trailingAnchor, constant: -24),
            close.topAnchor.constraint(equalTo: g.topAnchor, constant: 12),
            close.leadingAnchor.constraint(equalTo: g.leadingAnchor, constant: 16),
            close.widthAnchor.constraint(equalToConstant: 44),
            close.heightAnchor.constraint(equalToConstant: 44),
        ])
    }

    override func viewDidLayoutSubviews() {
        super.viewDidLayoutSubviews()
        preview?.frame = view.bounds
    }

    override func accessibilityPerformEscape() -> Bool {
        finish(.success(nil))
        return true
    }

    @objc private func closeTapped() { finish(.success(nil)) }

    func metadataOutput(_ output: AVCaptureMetadataOutput, didOutput objects: [AVMetadataObject], from connection: AVCaptureConnection) {
        for o in objects {
            if let code = o as? AVMetadataMachineReadableCodeObject, code.type == .qr, let text = code.stringValue {
                UINotificationFeedbackGenerator().notificationOccurred(.success)
                finish(.success(text))
                return
            }
        }
    }

    /// Answers once, stops the camera and closes.
    func finish(_ result: Swift.Result<String?, Swift.Error>) {
        guard let done else { return }
        self.done = nil
        queue.async { [session] in if session.isRunning { session.stopRunning() } }
        if presentingViewController != nil {
            dismiss(animated: true) { done(result) }
        } else {
            done(result)
        }
    }
}

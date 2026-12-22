import Foundation
import Ternnative
import UIKit
import WebKit

/// TernWebView is an <iframe>: a WKWebView Go lays out like any box
/// (mobile/frames.go, docs/native/web-views.md). It loads the frame's
/// src, or its srcdoc with the app's base URL; navigation stays in it,
/// target=_blank and window.open go to the system browser. The page's
/// window.parent.postMessage reaches the app as a message event, and the
/// app's contentWindow.postMessage reaches the page, through a small
/// script added at the document's start.
public final class TernWebView: UIView, TernView, WKNavigationDelegate, WKUIDelegate, WKScriptMessageHandler {
    public var key = ""
    public var node = 0
    /// The element gets load when the page has loaded.
    var loaded: (() -> Void)?
    /// A message the page posted to its parent: detail for the element's
    /// tern:message event, {data, origin, target}.
    var message: (([String: Any]) -> Void)?

    private var web: WKWebView?
    private var flags = -1
    private var src = ""
    private var doc: String?
    private var referrer = ""
    /// Posts that wait for the page to load, as (message, target).
    private var queued: [(String, String)] = []
    private var finished = false
    /// A lazy frame's load, waiting for the view to come on screen.
    private var pending = false

    // The flags Go sends (View.Web, mobile/frames.go).
    static let noScripts = 1, noPopups = 2, opaque = 4, lazy = 8, autoplay = 16, camera = 32, microphone = 64, fullscreen = 128

    /// Lazy frames waiting to come on screen.
    private static let lazyFrames = NSHashTable<TernWebView>.weakObjects()

    override init(frame: CGRect) {
        super.init(frame: frame)
        clipsToBounds = true
        // A container: VoiceOver reads the page, named by the title.
        accessibilityContainerType = .semanticGroup
    }
    required init?(coder: NSCoder) { fatalError() }

    deinit {
        web?.configuration.userContentController.removeScriptMessageHandler(forName: "ternFrame")
    }

    public override var isAccessibilityElement: Bool {
        get { false }
        set {}
    }

    /// set shows the view's spec: a new web view when the flags changed
    /// (a configuration is fixed once made), a new load when the page did.
    func set(src: String, doc: String?, flags: Int, referrer: String) {
        if flags != self.flags || web == nil {
            self.flags = flags
            make()
            self.src = ""
            self.doc = nil
        }
        setNeedsLayout()
        guard src != self.src || doc != self.doc else { return }
        self.src = src
        self.doc = doc
        self.referrer = referrer
        if flags & Self.lazy != 0 && !onScreen() {
            pending = true
            Self.lazyFrames.add(self)
            return
        }
        load()
    }

    private func make() {
        web?.removeFromSuperview()
        web?.configuration.userContentController.removeScriptMessageHandler(forName: "ternFrame")
        let c = WKWebViewConfiguration()
        c.allowsInlineMediaPlayback = true
        // allow="autoplay": media plays without a tap, as a call needs.
        c.mediaTypesRequiringUserActionForPlayback = flags & Self.autoplay != 0 ? [] : .all
        c.allowsPictureInPictureMediaPlayback = true
        c.defaultWebpagePreferences.allowsContentJavaScript = flags & Self.noScripts == 0
        c.preferences.javaScriptCanOpenWindowsAutomatically = flags & Self.noPopups == 0
        if #available(iOS 15.4, *) {
            c.preferences.isElementFullscreenEnabled = flags & Self.fullscreen != 0
        }
        // The frame's storage is the page's own, apart from the app.
        c.websiteDataStore = .default()
        let ucc = WKUserContentController()
        ucc.addUserScript(WKUserScript(source: Self.bridge, injectionTime: .atDocumentStart, forMainFrameOnly: true))
        ucc.add(WeakHandler(self), name: "ternFrame")
        c.userContentController = ucc
        let w = WKWebView(frame: bounds, configuration: c)
        w.navigationDelegate = self
        w.uiDelegate = self
        w.isOpaque = false
        w.backgroundColor = .clear
        w.scrollView.contentInsetAdjustmentBehavior = .never
        if #available(iOS 16.4, *) {
            // Safari's Web Inspector, in every build but a store build.
            w.isInspectable = TernnativeScripts()
        }
        addSubview(w)
        web = w
    }

    private func load() {
        pending = false
        Self.lazyFrames.remove(self)
        finished = false
        guard let web else { return }
        if let doc {
            web.loadHTMLString(doc, baseURL: Foundation.URL(string: src))
            return
        }
        guard let u = Foundation.URL(string: src), !src.isEmpty else {
            web.loadHTMLString("", baseURL: nil)
            return
        }
        var r = URLRequest(url: u)
        if !referrer.isEmpty { r.setValue(referrer, forHTTPHeaderField: "Referer") }
        web.load(r)
    }

    private func onScreen() -> Bool {
        guard let win = window else { return false }
        let r = convert(bounds, to: win)
        return r.intersects(win.bounds.insetBy(dx: -win.bounds.width / 2, dy: -win.bounds.height / 2))
    }

    public override func didMoveToWindow() {
        super.didMoveToWindow()
        if pending && onScreen() { load() }
    }

    public override func layoutSubviews() {
        super.layoutSubviews()
        // Inside the border, which the layer draws.
        web?.frame = bounds.insetBy(dx: layer.borderWidth, dy: layer.borderWidth)
        if pending && onScreen() { load() }
    }

    /// The page scrolled: lazy frames that came on screen load.
    static func reveal() {
        for f in lazyFrames.allObjects where f.pending && f.onScreen() { f.load() }
    }

    /// post delivers the app's message (JSON: {data, origin}) to the page
    /// if its origin is target ("*": any); the page's own script checks,
    /// so a navigation in between can't take it. Before the page loaded,
    /// it waits.
    func post(_ json: String, target: String) {
        guard finished, let web else {
            queued.append((json, target))
            return
        }
        let t = (try? JSONSerialization.data(withJSONObject: [target])).map { String(decoding: $0, as: UTF8.self) } ?? "[\"*\"]"
        web.evaluateJavaScript("window.__ternFrame && window.__ternFrame.deliver(\(json), \(t)[0])", completionHandler: nil)
    }

    // MARK: WKScriptMessageHandler

    public func userContentController(_ ucc: WKUserContentController, didReceive m: WKScriptMessage) {
        // Only the frame's own page: a frame inside it posts to it, not
        // to the app, as in a browser.
        guard m.frameInfo.isMainFrame, let body = m.body as? [String: Any], let json = body["json"] as? String,
              let target = body["target"] as? String else { return }
        let o = m.frameInfo.securityOrigin
        var origin = "null"
        if !o.protocol.isEmpty, !o.host.isEmpty {
            origin = "\(o.protocol)://\(o.host)" + (o.port != 0 ? ":\(o.port)" : "")
        }
        let wrapped = (try? JSONSerialization.jsonObject(with: Foundation.Data(json.utf8), options: [.fragmentsAllowed])) as? [String: Any]
        message?(["data": wrapped?["d"] ?? NSNull(), "origin": origin, "target": target])
    }

    // MARK: WKNavigationDelegate

    public func webView(_ w: WKWebView, didFinish nav: WKNavigation!) {
        finished = true
        let q = queued
        queued.removeAll()
        for (json, target) in q { post(json, target: target) }
        loaded?()
    }

    public func webView(_ w: WKWebView, didStartProvisionalNavigation nav: WKNavigation!) {
        finished = false
    }

    public func webView(_ w: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let u = action.request.url else { return decisionHandler(.cancel) }
        if action.targetFrame == nil {
            // target=_blank: the system browser, if popups are allowed.
            if flags & Self.noPopups == 0 { UIApplication.shared.open(u) }
            return decisionHandler(.cancel)
        }
        switch u.scheme?.lowercased() ?? "" {
        case "http", "https", "about", "data", "blob", "file":
            decisionHandler(.allow)
        default:
            // mailto:, tel:, an app's scheme: the system opens it.
            if action.navigationType == .linkActivated { UIApplication.shared.open(u) }
            decisionHandler(.cancel)
        }
    }

    public func webViewWebContentProcessDidTerminate(_ w: WKWebView) {
        // The page's process ended (memory): load it again.
        load()
    }

    // MARK: WKUIDelegate

    public func webView(_ w: WKWebView, createWebViewWith c: WKWebViewConfiguration, for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        // window.open: the system browser.
        if flags & Self.noPopups == 0, let u = action.request.url { UIApplication.shared.open(u) }
        return nil
    }

    @available(iOS 15.0, *)
    public func webView(_ w: WKWebView, requestMediaCapturePermissionFor origin: WKSecurityOrigin, initiatedByFrame frame: WKFrameInfo,
                        type: WKMediaCaptureType, decisionHandler: @escaping (WKPermissionDecision) -> Void) {
        // The camera and the microphone: what allow grants the frame and
        // the app declares (mobile.permissions, the Info.plist's usage
        // descriptions); iOS then asks the user as for the app.
        let info = Foundation.Bundle.main.infoDictionary ?? [:]
        let camera = flags & Self.camera != 0 && info["NSCameraUsageDescription"] != nil
        let mic = flags & Self.microphone != 0 && info["NSMicrophoneUsageDescription"] != nil
        let ok: Bool
        switch type {
        case .camera: ok = camera
        case .microphone: ok = mic
        case .cameraAndMicrophone: ok = camera && mic
        @unknown default: ok = false
        }
        decisionHandler(ok ? .prompt : .deny)
    }

    public func webView(_ w: WKWebView, runJavaScriptAlertPanelWithMessage message: String, initiatedByFrame frame: WKFrameInfo, completionHandler: @escaping () -> Void) {
        guard let vc = viewController() else { return completionHandler() }
        let a = UIAlertController(title: nil, message: message, preferredStyle: .alert)
        a.addAction(UIAlertAction(title: "OK", style: .default) { _ in completionHandler() })
        vc.present(a, animated: true)
    }

    public func webView(_ w: WKWebView, runJavaScriptConfirmPanelWithMessage message: String, initiatedByFrame frame: WKFrameInfo, completionHandler: @escaping (Bool) -> Void) {
        guard let vc = viewController() else { return completionHandler(false) }
        let a = UIAlertController(title: nil, message: message, preferredStyle: .alert)
        a.addAction(UIAlertAction(title: "Cancel", style: .cancel) { _ in completionHandler(false) })
        a.addAction(UIAlertAction(title: "OK", style: .default) { _ in completionHandler(true) })
        vc.present(a, animated: true)
    }

    private func viewController() -> UIViewController? {
        var r: UIResponder? = self
        while let n = r {
            if let vc = n as? UIViewController { return vc.presentedViewController == nil ? vc : nil }
            r = n.next
        }
        return nil
    }

    /// The script every page in the frame starts with: window.parent (and
    /// top) post to the app, and __ternFrame.deliver fires the app's
    /// messages as message events, if the page's origin is their target.
    static let bridge = """
    (function () {
      if (window.__ternFrame) return;
      var h = window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.ternFrame;
      if (!h) return;
      var parentWindow = {
        postMessage: function (data, target) {
          if (target && typeof target === 'object') target = target.targetOrigin;
          if (target === undefined) target = '/';
          target = String(target);
          if (target !== '*' && target !== '/') {
            try { target = new URL(target).origin; } catch (e) { throw new DOMException("Invalid target origin '" + target + "'", 'SyntaxError'); }
          }
          if (target === '/') target = location.origin;
          var json;
          try {
            json = JSON.stringify({ d: data }, function (k, v) {
              if (typeof v === 'function' || typeof v === 'symbol' || typeof v === 'bigint') throw new DOMException(typeof v + ' could not be cloned', 'DataCloneError');
              return v;
            });
          } catch (e) {
            if (e && e.name === 'DataCloneError') throw e;
            throw new DOMException(String(e && e.message || e), 'DataCloneError');
          }
          h.postMessage({ json: json, target: target });
        },
        get closed() { return false; }
      };
      try { Object.defineProperty(window, 'parent', { get: function () { return parentWindow; }, configurable: true }); } catch (e) {}
      try { Object.defineProperty(window, 'top', { get: function () { return parentWindow; }, configurable: true }); } catch (e) {}
      Object.defineProperty(window, '__ternFrame', { value: {
        deliver: function (m, target) {
          if (target !== '*' && target !== location.origin) return;
          // MessageEvent takes only a window or a port as its source:
          // the event gets window.parent's stand-in as its own property.
          var e = new MessageEvent('message', { data: m.data, origin: m.origin });
          Object.defineProperty(e, 'source', { value: parentWindow });
          window.dispatchEvent(e);
        }
      } });
    })();
    """
}

/// WeakHandler keeps the content controller from holding the web view.
private final class WeakHandler: NSObject, WKScriptMessageHandler {
    weak var target: WKScriptMessageHandler?
    init(_ t: WKScriptMessageHandler) { target = t }
    func userContentController(_ ucc: WKUserContentController, didReceive m: WKScriptMessage) {
        target?.userContentController(ucc, didReceive: m)
    }
}

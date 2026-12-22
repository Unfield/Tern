import AuthenticationServices
import Foundation
import UIKit

// The browser sign-in's iOS glue (package authsession):
// ASWebAuthenticationSession, which shows the page in a browser sheet
// that shares Safari's cookies (unless ephemeral) and ends when the page
// redirects to the callback scheme. iOS doesn't route that redirect to
// the app's links: the session hands it to this glue alone.
final class AuthSessionModule: TernModule, ASWebAuthenticationPresentationContextProviding {
    private var session: ASWebAuthenticationSession?

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        switch method {
        case "open":
            guard args.count >= 2, let raw = args[0] as? String, let url = Foundation.URL(string: raw),
                let scheme = args[1] as? String
            else { return reply.fail("TypeError", "openAuthSession needs a URL and a callback scheme") }
            let o = args.count > 2 ? args[2] as? [String: Any] ?? [:] : [:]
            DispatchQueue.main.async { self.open(url, scheme, o["ephemeral"] as? Bool ?? false, reply) }
        default: super.call(method, args, reply)
        }
    }

    private func open(_ url: Foundation.URL, _ scheme: String, _ ephemeral: Bool, _ reply: TernReply) {
        if session != nil { return reply.fail("InvalidStateError", "a sign-in is already open") }
        let s = ASWebAuthenticationSession(url: url, callbackURLScheme: scheme) { [weak self] callback, error in
            DispatchQueue.main.async { self?.session = nil }
            if let callback { return reply.value(callback.absoluteString) }
            if let e = error as? ASWebAuthenticationSessionError, e.code == .canceledLogin { return reply.value(nil) }
            reply.fail("OperationError", error?.localizedDescription ?? "the sign-in ended without a callback")
        }
        s.presentationContextProvider = self
        s.prefersEphemeralWebBrowserSession = ephemeral
        session = s
        if !s.start() {
            session = nil
            reply.fail("OperationError", "the sign-in could not start")
        }
    }

    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        host?.view.window ?? UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.keyWindow }.first ?? ASPresentationAnchor()
    }

    override func reset() {
        session?.cancel()
        session = nil
    }
}

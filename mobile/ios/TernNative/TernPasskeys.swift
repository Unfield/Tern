import Foundation
import AuthenticationServices
import UIKit

// Passkeys for navigator.credentials (webapis.ts): a passkey.create or
// passkey.get device request carries WebAuthn's options as JSON (binary
// fields in base64url); AuthenticationServices shows the system's passkey
// sheet for the relying party, and the answer is the credential as
// PublicKeyCredential.toJSON() writes it. The app must have the
// webcredentials: associated domain of the relying party (tern.json's
// mobile.links), and the domain must list the app in its
// apple-app-site-association (kit serves it); otherwise iOS refuses the
// request, which the app sees as a SecurityError.

final class TernPasskeys: NSObject, ASAuthorizationControllerDelegate, ASAuthorizationControllerPresentationContextProviding {
    private weak var host: TernHostController?
    private let answer: (Int, [String: Any]) -> Void
    /// The request being answered, and its controller.
    private var pending: Int?
    private var controller: ASAuthorizationController?

    init(host: TernHostController?, answer: @escaping (Int, [String: Any]) -> Void) {
        self.host = host
        self.answer = answer
    }

    func reset() {
        controller?.cancel()
        controller = nil
        pending = nil
    }

    func handle(_ id: Int, _ api: String, _ o: [String: Any]) {
        guard pending == nil else {
            return answer(id, ["error": "InvalidStateError", "message": "A passkey request is already in progress"])
        }
        let request: ASAuthorizationRequest
        switch api {
        case "passkey.create":
            guard let rp = o["rp"] as? [String: Any], let rpID = rp["id"] as? String, !rpID.isEmpty,
                  let user = o["user"] as? [String: Any], let userID = Self.data(user["id"]),
                  let challenge = Self.data(o["challenge"])
            else { return answer(id, ["error": "TypeError", "message": "passkey.create: missing rp.id, user.id or challenge"]) }
            if let params = o["pubKeyCredParams"] as? [[String: Any]], !params.isEmpty,
               !params.contains(where: { ($0["alg"] as? Int) == -7 }) {
                // Passkeys on iOS are ES256.
                return answer(id, ["error": "NotSupportedError", "message": "None of pubKeyCredParams is ES256 (-7)"])
            }
            let p = ASAuthorizationPlatformPublicKeyCredentialProvider(relyingPartyIdentifier: rpID)
            let name = (user["name"] as? String).flatMap { $0.isEmpty ? nil : $0 } ?? (user["displayName"] as? String ?? "")
            let r = p.createCredentialRegistrationRequest(challenge: challenge, name: name, userID: userID)
            if let sel = o["authenticatorSelection"] as? [String: Any], let uv = sel["userVerification"] as? String {
                r.userVerificationPreference = Self.verification(uv)
            }
            if let att = o["attestation"] as? String {
                r.attestationPreference = ASAuthorizationPublicKeyCredentialAttestationKind(rawValue: att)
            }
            if #available(iOS 17.4, *) {
                r.excludedCredentials = Self.descriptors(o["excludeCredentials"]).map {
                    ASAuthorizationPlatformPublicKeyCredentialDescriptor(credentialID: $0)
                }
            }
            request = r
        case "passkey.get":
            guard let rpID = o["rpId"] as? String, !rpID.isEmpty, let challenge = Self.data(o["challenge"]) else {
                return answer(id, ["error": "TypeError", "message": "passkey.get: missing rpId or challenge"])
            }
            let p = ASAuthorizationPlatformPublicKeyCredentialProvider(relyingPartyIdentifier: rpID)
            let r = p.createCredentialAssertionRequest(challenge: challenge)
            r.allowedCredentials = Self.descriptors(o["allowCredentials"]).map {
                ASAuthorizationPlatformPublicKeyCredentialDescriptor(credentialID: $0)
            }
            if let uv = o["userVerification"] as? String { r.userVerificationPreference = Self.verification(uv) }
            request = r
        default:
            return answer(id, ["error": "NotSupportedError", "message": "\(api) is not supported"])
        }
        let c = ASAuthorizationController(authorizationRequests: [request])
        c.delegate = self
        c.presentationContextProvider = self
        pending = id
        controller = c
        c.performRequests()
    }

    // MARK: ASAuthorizationControllerDelegate

    func authorizationController(controller c: ASAuthorizationController, didCompleteWithAuthorization auth: ASAuthorization) {
        guard c === controller, let id = pending else { return }
        pending = nil
        controller = nil
        switch auth.credential {
        case let r as ASAuthorizationPlatformPublicKeyCredentialRegistration:
            guard let att = r.rawAttestationObject else {
                return answer(id, ["error": "UnknownError", "message": "The passkey has no attestation object"])
            }
            let cid = Self.b64url(r.credentialID)
            answer(id, ["value": [
                "id": cid, "rawId": cid, "type": "public-key", "authenticatorAttachment": "platform",
                "response": [
                    "clientDataJSON": Self.b64url(r.rawClientDataJSON),
                    "attestationObject": Self.b64url(att),
                    "transports": ["internal", "hybrid"],
                ] as [String: Any],
                "clientExtensionResults": [String: Any](),
            ] as [String: Any]])
        case let a as ASAuthorizationPlatformPublicKeyCredentialAssertion:
            let cid = Self.b64url(a.credentialID)
            answer(id, ["value": [
                "id": cid, "rawId": cid, "type": "public-key", "authenticatorAttachment": "platform",
                "response": [
                    "clientDataJSON": Self.b64url(a.rawClientDataJSON),
                    "authenticatorData": Self.b64url(a.rawAuthenticatorData),
                    "signature": Self.b64url(a.signature),
                    "userHandle": Self.b64url(a.userID),
                ] as [String: Any],
                "clientExtensionResults": [String: Any](),
            ] as [String: Any]])
        default:
            answer(id, ["error": "NotSupportedError", "message": "Not a passkey"])
        }
    }

    func authorizationController(controller c: ASAuthorizationController, didCompleteWithError error: Swift.Error) {
        guard c === controller, let id = pending else { return }
        pending = nil
        controller = nil
        answer(id, Self.failure(error))
    }

    func presentationAnchor(for controller: ASAuthorizationController) -> ASPresentationAnchor {
        host?.view.window ?? ASPresentationAnchor()
    }

    // MARK: JSON

    /// failure is the DOMException a browser rejects with for err.
    static func failure(_ err: Swift.Error) -> [String: Any] {
        let e = err as NSError
        let message = e.localizedDescription
        guard e.domain == ASAuthorizationError.errorDomain, let code = ASAuthorizationError.Code(rawValue: e.code) else {
            return ["error": "UnknownError", "message": message]
        }
        switch code {
        case .canceled:
            return ["error": "NotAllowedError", "message": "The user cancelled the passkey request"]
        case .matchedExcludedCredential:
            return ["error": "InvalidStateError", "message": "A passkey for this account is already on this device"]
        case .notHandled, .notInteractive:
            return ["error": "NotAllowedError", "message": message]
        case .failed:
            // Among others: the app isn't associated with the relying
            // party's domain (webcredentials).
            if message.localizedCaseInsensitiveContains("associated") || message.localizedCaseInsensitiveContains("domain") {
                return ["error": "SecurityError", "message": message]
            }
            return ["error": "NotAllowedError", "message": message]
        default:
            return ["error": "UnknownError", "message": message]
        }
    }

    static func verification(_ v: String) -> ASAuthorizationPublicKeyCredentialUserVerificationPreference {
        ASAuthorizationPublicKeyCredentialUserVerificationPreference(rawValue: v)
    }

    /// descriptors are the credential IDs of allowCredentials or
    /// excludeCredentials.
    static func descriptors(_ v: Any?) -> [Foundation.Data] {
        (v as? [[String: Any]] ?? []).compactMap { data($0["id"]) }
    }

    static func data(_ v: Any?) -> Foundation.Data? {
        guard var s = v as? String else { return nil }
        s = s.replacingOccurrences(of: "-", with: "+").replacingOccurrences(of: "_", with: "/")
        s += String(repeating: "=", count: (4 - s.count % 4) % 4)
        return Foundation.Data(base64Encoded: s)
    }

    static func b64url(_ d: Foundation.Data) -> String {
        d.base64EncodedString().replacingOccurrences(of: "+", with: "-").replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}

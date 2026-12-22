import Foundation
import LocalAuthentication

// Biometrics' iOS glue (package biometrics): LocalAuthentication's
// policies, biometrics alone or with the device passcode as fallback. Go
// checks the options and keeps the error names to its list; this asks.
// Secure storage's items that need biometrics use the same mapping
// (TernBiometrics), the Keychain prompting by itself.
final class BiometricsModule: TernModule {
    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        switch method {
        case "availability": reply.value(TernBiometrics.availability())
        case "authenticate": authenticate(args.first as? [String: Any] ?? [:], reply)
        default: super.call(method, args, reply)
        }
    }

    private func authenticate(_ o: [String: Any], _ reply: TernReply) {
        let passcode = o["passcode"] as? Bool ?? false
        let ctx = LAContext()
        if let fail = TernBiometrics.check(ctx, passcode: passcode) { return reply.fail(fail.0, fail.1) }
        TernBiometrics.texts(ctx, o, passcode: passcode)
        let reason = o["reason"] as? String ?? ""
        ctx.evaluatePolicy(TernBiometrics.policy(passcode), localizedReason: reason) { ok, error in
            if ok { return reply.value(nil) }
            let (name, message) = TernBiometrics.name(error)
            reply.fail(name, message)
        }
    }
}

/// What biometrics and secure storage share: availability, the checks
/// before a prompt, and the names of LocalAuthentication's errors.
enum TernBiometrics {
    static func policy(_ passcode: Bool) -> LAPolicy {
        passcode ? .deviceOwnerAuthentication : .deviceOwnerAuthenticationWithBiometrics
    }

    static func kind(_ ctx: LAContext) -> String {
        switch ctx.biometryType {
        case .faceID: return "faceId"
        case .touchID: return "touchId"
        default:
            if #available(iOS 17.0, *), ctx.biometryType == .opticID { return "opticId" }
            return "none"
        }
    }

    /// Whether Face ID may be used: iOS ends an app that asks for it
    /// without NSFaceIDUsageDescription (tern.json's
    /// mobile.permissions.biometrics: false leaves it out).
    static func described(_ ctx: LAContext) -> Bool {
        ctx.biometryType != .faceID || Foundation.Bundle.main.object(forInfoDictionaryKey: "NSFaceIDUsageDescription") != nil
    }

    static func availability() -> [String: Any] {
        let ctx = LAContext()
        var error: NSError?
        let ok = ctx.canEvaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, error: &error)
        var passError: NSError?
        let passcode = LAContext().canEvaluatePolicy(.deviceOwnerAuthentication, error: &passError)
        var out: [String: Any] = ["kind": kind(ctx), "passcode": passcode]
        if ok && described(ctx) {
            out["available"] = true
            return out
        }
        out["available"] = false
        out["reason"] = !described(ctx) ? "notAllowed" : reason(error, ctx)
        return out
    }

    /// The reason availability gives for an error of canEvaluatePolicy.
    private static func reason(_ error: NSError?, _ ctx: LAContext) -> String {
        guard let error, error.domain == LAErrorDomain else { return "notSupported" }
        switch LAError.Code(rawValue: error.code) {
        case .biometryNotEnrolled, .passcodeNotSet: return "notEnrolled"
        case .biometryLockout: return "lockedOut"
        // Not available with hardware there: the user turned the app's
        // Face ID off in Settings.
        case .biometryNotAvailable: return ctx.biometryType == .none ? "notSupported" : "notAllowed"
        default: return "notSupported"
        }
    }

    /// check returns the error a prompt would end with now, or nil if it
    /// can ask.
    static func check(_ ctx: LAContext, passcode: Bool) -> (String, String)? {
        var error: NSError?
        let ok = ctx.canEvaluatePolicy(policy(passcode), error: &error)
        if !described(ctx) && (!passcode || ok) {
            return ("NotAllowedError", "Face ID needs a usage description: tern.json's mobile.permissions.biometrics is false")
        }
        if ok { return nil }
        return name(error)
    }

    /// texts sets the prompt's cancel label and, without the passcode,
    /// hides the fallback button.
    static func texts(_ ctx: LAContext, _ o: [String: Any], passcode: Bool) {
        if let cancel = o["cancel"] as? String, !cancel.isEmpty { ctx.localizedCancelTitle = cancel }
        if !passcode { ctx.localizedFallbackTitle = "" }
    }

    /// hasHardware reports whether the device has biometrics, enrolled or
    /// not (biometryType is set only after canEvaluatePolicy).
    static func hasHardware() -> Bool {
        let ctx = LAContext()
        var error: NSError?
        _ = ctx.canEvaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, error: &error)
        return ctx.biometryType != .none
    }

    /// name names a LocalAuthentication error as package biometrics does.
    static func name(_ error: Swift.Error?) -> (String, String) {
        guard let error = error as NSError? else { return ("OperationError", "authentication failed") }
        let message = error.localizedDescription
        guard error.domain == LAErrorDomain else { return ("OperationError", message) }
        switch LAError.Code(rawValue: error.code) {
        case .userCancel, .appCancel, .systemCancel, .userFallback, .notInteractive: return ("AbortError", message)
        case .biometryNotEnrolled, .passcodeNotSet: return ("NotEnrolledError", message)
        case .biometryLockout: return ("LockedOutError", message)
        case .authenticationFailed: return ("AuthenticationError", message)
        case .biometryNotAvailable:
            return (hasHardware() ? "NotAllowedError" : "NotSupportedError", message)
        default: return ("OperationError", message)
        }
    }
}

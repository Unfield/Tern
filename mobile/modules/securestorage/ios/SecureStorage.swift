import Foundation
import LocalAuthentication
import Security

// Secure storage's iOS glue (package securestorage): generic password
// items in the Keychain, one per key, under the service
// "<bundle id>.tern.secure", readable after the first unlock and never
// leaving the device (no iCloud Keychain, no backups to another phone).
// Go checks keys and values and emits the change events; this stores.
//
// An item set with biometrics has an access control: Face ID or Touch ID
// with the enrolled set of faces or fingers (.biometryCurrentSet), or with
// passcode any of them or the device passcode (.userPresence); its label
// says which, so get knows to prompt before it reads. A biometrics-only
// item keeps the enrolled set's state, so get can tell an item a new face
// or finger made unreadable: it removes it and returns null.
final class SecureStorageModule: TernModule {
    private lazy var service = (Foundation.Bundle.main.bundleIdentifier ?? "app") + ".tern.secure"
    private static let biometricsLabel = "tern.biometrics", passcodeLabel = "tern.biometrics.passcode"

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        let key = args.first as? String ?? ""
        switch method {
        case "get": get(key, args.count > 1 ? args[1] as? [String: Any] ?? [:] : [:], reply)
        case "set":
            set(key, args.count > 1 ? args[1] as? String ?? "" : "", args.count > 2 ? args[2] as? [String: Any] ?? [:] : [:], reply)
        case "remove": check(SecItemDelete(query(key) as CFDictionary), reply, missingOK: true)
        case "keys": keys(reply)
        case "clear":
            let q: [String: Any] = [kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: service]
            check(SecItemDelete(q as CFDictionary), reply, missingOK: true)
        default: super.call(method, args, reply)
        }
    }

    private func query(_ key: String) -> [String: Any] {
        [kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: service, kSecAttrAccount as String: key]
    }

    /// attributes returns key's item's attributes, which read without the
    /// user, or nil if there is none.
    private func attributes(_ key: String) -> (OSStatus, [String: Any]?) {
        var q = query(key)
        q[kSecReturnAttributes as String] = true
        q[kSecMatchLimit as String] = kSecMatchLimitOne
        let ctx = LAContext()
        ctx.interactionNotAllowed = true
        q[kSecUseAuthenticationContext as String] = ctx
        var out: CFTypeRef?
        let status = SecItemCopyMatching(q as CFDictionary, &out)
        return (status, out as? [String: Any])
    }

    private func get(_ key: String, _ o: [String: Any], _ reply: TernReply) {
        let (status, attrs) = attributes(key)
        if status == errSecItemNotFound { return reply.value(nil) }
        let label = attrs?[kSecAttrLabel as String] as? String
        if status == errSecSuccess, label == Self.biometricsLabel || label == Self.passcodeLabel {
            return getProtected(key, o, passcode: label == Self.passcodeLabel, state: attrs?[kSecAttrGeneric as String] as? Foundation.Data, reply)
        }
        var q = query(key)
        q[kSecReturnData as String] = true
        q[kSecMatchLimit as String] = kSecMatchLimitOne
        var out: CFTypeRef?
        let read = SecItemCopyMatching(q as CFDictionary, &out)
        if read == errSecItemNotFound { return reply.value(nil) }
        guard read == errSecSuccess, let data = out as? Foundation.Data else { return fail(read, reply) }
        reply.value(String(data: data, encoding: .utf8) ?? "")
    }

    /// getProtected reads an item that needs biometrics: the context
    /// asks for them first, then reads with what it evaluated, which the
    /// item's access control takes without asking again. (Asking first
    /// names the outcomes as authenticate does; the Simulator's Keychain
    /// doesn't enforce access controls by itself.)
    private func getProtected(_ key: String, _ o: [String: Any], passcode: Bool, state: Foundation.Data?, _ reply: TernReply) {
        let ctx = LAContext()
        if let f = TernBiometrics.check(ctx, passcode: passcode) { return reply.fail(f.0, f.1) }
        if !passcode, let state, let now = Self.domainState(ctx), state != now {
            // A face or finger was enrolled since: the item can't be read.
            SecItemDelete(query(key) as CFDictionary)
            return reply.value(nil)
        }
        TernBiometrics.texts(ctx, o, passcode: passcode)
        let reason = o["reason"] as? String ?? ""
        ctx.evaluatePolicy(TernBiometrics.policy(passcode), localizedReason: reason.isEmpty ? Self.defaultReason : reason) { ok, error in
            guard ok else {
                let (name, message) = TernBiometrics.name(error)
                return reply.fail(name, message)
            }
            var q = self.query(key)
            q[kSecReturnData as String] = true
            q[kSecMatchLimit as String] = kSecMatchLimitOne
            q[kSecUseAuthenticationContext as String] = ctx
            var out: CFTypeRef?
            let status = SecItemCopyMatching(q as CFDictionary, &out)
            switch status {
            case errSecSuccess:
                reply.value((out as? Foundation.Data).flatMap { String(data: $0, encoding: .utf8) } ?? "")
            case errSecItemNotFound:
                reply.value(nil)
            case errSecUserCanceled:
                reply.fail("AbortError", "The user canceled.")
            case errSecAuthFailed:
                reply.fail("AuthenticationError", SecCopyErrorMessageString(status, nil) as String? ?? "Authentication failed.")
            default:
                self.fail(status, reply)
            }
        }
    }

    private static var defaultReason: String {
        Foundation.Bundle.main.object(forInfoDictionaryKey: "NSFaceIDUsageDescription") as? String ?? "Confirm it's you."
    }

    /// domainState is the enrolled set's state after canEvaluatePolicy.
    private static func domainState(_ ctx: LAContext) -> Foundation.Data? {
        if #available(iOS 18.0, *) { return ctx.domainState.biometry.stateHash }
        return ctx.evaluatedPolicyDomainState
    }

    private func set(_ key: String, _ value: String, _ o: [String: Any], _ reply: TernReply) {
        let data = Foundation.Data(value.utf8)
        let biometrics = o["biometrics"] as? Bool ?? false
        let passcode = o["passcode"] as? Bool ?? false
        let (status, attrs) = attributes(key)
        let label = attrs?[kSecAttrLabel as String] as? String
        let wasProtected = status == errSecSuccess && (label == Self.biometricsLabel || label == Self.passcodeLabel)
        if !biometrics && !wasProtected {
            // An item without an access control is updated in place.
            let update: [String: Any] = [kSecValueData as String: data]
            var status = SecItemUpdate(query(key) as CFDictionary, update as CFDictionary)
            if status == errSecItemNotFound {
                var add = query(key)
                add[kSecValueData as String] = data
                add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
                status = SecItemAdd(add as CFDictionary, nil)
            }
            return check(status, reply, missingOK: false)
        }
        // An access control can't be changed, nor an item read to be
        // updated without the user: replace the item.
        var add = query(key)
        add[kSecValueData as String] = data
        if biometrics {
            let ctx = LAContext()
            if let f = TernBiometrics.check(ctx, passcode: passcode) { return reply.fail(f.0, f.1) }
            var error: Unmanaged<CFError>?
            guard let access = SecAccessControlCreateWithFlags(
                nil, kSecAttrAccessibleWhenUnlockedThisDeviceOnly, passcode ? .userPresence : .biometryCurrentSet, &error)
            else {
                return reply.fail("OperationError", error.map { ($0.takeRetainedValue() as Swift.Error).localizedDescription } ?? "no access control")
            }
            add[kSecAttrAccessControl as String] = access
            add[kSecAttrLabel as String] = passcode ? Self.passcodeLabel : Self.biometricsLabel
            if !passcode, let state = Self.domainState(ctx) { add[kSecAttrGeneric as String] = state }
        } else {
            add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        }
        SecItemDelete(query(key) as CFDictionary)
        check(SecItemAdd(add as CFDictionary, nil), reply, missingOK: false)
    }

    private func keys(_ reply: TernReply) {
        let q: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: service,
            kSecReturnAttributes as String: true, kSecMatchLimit as String: kSecMatchLimitAll,
        ]
        var out: CFTypeRef?
        let status = SecItemCopyMatching(q as CFDictionary, &out)
        if status == errSecItemNotFound { return reply.value([String]()) }
        guard status == errSecSuccess, let items = out as? [[String: Any]] else { return fail(status, reply) }
        reply.value(items.compactMap { $0[kSecAttrAccount as String] as? String })
    }

    private func check(_ status: OSStatus, _ reply: TernReply, missingOK: Bool) {
        if status == errSecSuccess || missingOK && status == errSecItemNotFound {
            reply.value(nil)
        } else {
            fail(status, reply)
        }
    }

    private func fail(_ status: OSStatus, _ reply: TernReply) {
        let message = SecCopyErrorMessageString(status, nil) as String? ?? "Keychain error \(status)"
        // Locked before the first unlock, or no entitlement: not allowed.
        let name = status == errSecInteractionNotAllowed || status == errSecMissingEntitlement ? "NotAllowedError" : "OperationError"
        reply.fail(name, message)
    }
}

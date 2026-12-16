import Foundation
import Security

// Secure storage's iOS glue (package securestorage): generic password
// items in the Keychain, one per key, under the service
// "<bundle id>.tern.secure", readable after the first unlock and never
// leaving the device (no iCloud Keychain, no backups to another phone).
// Go checks keys and values and emits the change events; this stores.
final class SecureStorageModule: TernModule {
    private lazy var service = (Bundle.main.bundleIdentifier ?? "app") + ".tern.secure"

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        let key = args.first as? String ?? ""
        switch method {
        case "get": get(key, reply)
        case "set": set(key, args.count > 1 ? args[1] as? String ?? "" : "", reply)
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

    private func get(_ key: String, _ reply: TernReply) {
        var q = query(key)
        q[kSecReturnData as String] = true
        q[kSecMatchLimit as String] = kSecMatchLimitOne
        var out: CFTypeRef?
        let status = SecItemCopyMatching(q as CFDictionary, &out)
        if status == errSecItemNotFound { return reply.value(nil) }
        guard status == errSecSuccess, let data = out as? Data else { return fail(status, reply) }
        reply.value(String(data: data, encoding: .utf8) ?? "")
    }

    private func set(_ key: String, _ value: String, _ reply: TernReply) {
        let data = Data(value.utf8)
        let update: [String: Any] = [kSecValueData as String: data]
        var status = SecItemUpdate(query(key) as CFDictionary, update as CFDictionary)
        if status == errSecItemNotFound {
            var add = query(key)
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
            status = SecItemAdd(add as CFDictionary, nil)
        }
        check(status, reply, missingOK: false)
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

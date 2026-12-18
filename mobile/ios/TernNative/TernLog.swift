import Foundation
import Ternnative
import os

/// TernLog sends the app's log to the system's (os_log): console.log,
/// console.warn and console.error from the app's JavaScript, and the
/// errors of its calls into Go with their stack, in every build. The
/// subsystem is the app's bundle identifier and the category "tern":
///
///     xcrun simctl spawn booted log stream --level debug \
///         --predicate 'subsystem == "land.tern.example" AND category == "tern"'
///
/// Errors are at the error level. Each line goes to standard output too,
/// which `xcrun simctl launch --console-pty` shows.
public final class TernLog: NSObject, TernnativeLoggerProtocol {
    public static let shared = TernLog()
    public let logger = Logger(subsystem: Bundle.main.bundleIdentifier ?? "land.tern.app", category: "tern")

    public func log(_ level: String?, msg: String?) {
        let m = msg ?? ""
        print("tern \(level ?? "info"): \(m)")
        switch level {
        case "error": logger.error("\(m, privacy: .public)")
        case "warn": logger.warning("\(m, privacy: .public)")
        case "debug": logger.debug("\(m, privacy: .public)")
        default: logger.info("\(m, privacy: .public)")
        }
    }

    /// A line of the host's own: errors, and timings when verbose.
    public func host(_ line: String) {
        print("tern: \(line)")
        logger.notice("\(line, privacy: .public)")
    }
}

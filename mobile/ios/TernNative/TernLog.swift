import Foundation
import Ternnative
import os

/// TernLog sends the app's log to the system's (os_log): console.log,
/// console.warn and console.error from the app's JavaScript, and the
/// errors of its calls into Go with their stack, in every build. The
/// subsystem is the app's bundle identifier and the category "tern":
///
///     xcrun simctl spawn booted log stream \
///         --predicate 'subsystem == "land.tern.example" AND category == "tern"'
///
/// console.log and console.info are at the default level, which log
/// stream and log show print without options and which the system keeps;
/// console.warn and console.error, and the errors, at the error level;
/// console.debug at the debug level, which only log stream --level debug
/// shows (the system doesn't keep it), as a browser hides it by default.
/// Each line goes to standard output too, which `xcrun simctl launch
/// --console-pty` shows.
public final class TernLog: NSObject, TernnativeLoggerProtocol {
    public static let shared = TernLog()
    public let logger = os.Logger(subsystem: Foundation.Bundle.main.bundleIdentifier ?? "land.tern.app", category: "tern")

    public func log(_ level: String?, msg: String?) {
        let m = msg ?? ""
        print("tern \(level ?? "info"): \(m)")
        switch level {
        case "error", "warn": logger.error("\(m, privacy: .public)")
        case "debug": logger.debug("\(m, privacy: .public)")
        // Not .info, which log stream and log show leave out unless asked,
        // and the system doesn't keep.
        default: logger.notice("\(m, privacy: .public)")
        }
    }

    /// A line of the host's own: errors, and timings when verbose.
    public func host(_ line: String) {
        print("tern: \(line)")
        logger.notice("\(line, privacy: .public)")
    }
}

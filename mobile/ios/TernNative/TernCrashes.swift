import Darwin
import Foundation
import MachO
import Ternnative
import UIKit

// Crash reports (docs/native/device-apis.md, Crash reports): a crash in the Swift host
// leaves a file in <Application Support>/tern/crashes, which Go turns into
// a report at the next start (package mobile's crash.go, which also
// describes the format). Go's own panics are written by the Go runtime.
//
// What is caught: an uncaught Objective-C exception (with its name,
// reason and stack), and the signals of a Swift runtime error (SIGTRAP on
// arm64, SIGILL on x86_64: a force unwrap of nil, an index out of range,
// fatalError) and of abort() (SIGABRT). SIGSEGV, SIGBUS and SIGFPE are
// the Go runtime's, which turns them into panics in Go code; a bad
// memory access in Swift is left to the system's crash log.
//
// A signal handler may only call async-signal-safe functions, so
// everything it writes is made at install: the path, each signal's
// header, and the buffer for the stack.

/// The crash file's path, as a C string.
private var crashPath: UnsafeMutablePointer<CChar>?
/// Each handled signal's header, by signal number.
private var crashHeaders = [UnsafeMutablePointer<CChar>?](repeating: nil, count: 32)
private var crashHeaderLengths = [Int](repeating: 0, count: 32)
private let crashFrames = UnsafeMutablePointer<UnsafeMutableRawPointer?>.allocate(capacity: 128)
/// Set once a report is written: abort() after an exception raises
/// SIGABRT, which then writes nothing.
private var crashWritten: sig_atomic_t = 0
/// The handlers before ours, by signal number (zeroed: the default).
private let previousActions: UnsafeMutablePointer<sigaction> = calloc(32, MemoryLayout<sigaction>.stride)!.assumingMemoryBound(to: sigaction.self)
private var previousExceptionHandler: (@convention(c) (NSException) -> Void)?

private let handledSignals: [(Int32, String)] = [(SIGABRT, "SIGABRT"), (SIGTRAP, "SIGTRAP"), (SIGILL, "SIGILL")]

private func ternSignalHandler(_ sig: Int32) {
    if crashWritten == 0, sig >= 0, sig < 32, let path = crashPath, let header = crashHeaders[Int(sig)] {
        crashWritten = 1
        let fd = open(path, O_WRONLY | O_CREAT | O_TRUNC, 0o600)
        if fd >= 0 {
            _ = write(fd, header, crashHeaderLengths[Int(sig)])
            let n = backtrace(crashFrames, 128)
            backtrace_symbols_fd(crashFrames, n, fd)
            close(fd)
        }
    }
    // The handler that was there before, which is the default: the crash
    // goes on as it would have.
    sigaction(sig, previousActions + Int(sig), nil)
    raise(sig)
}

private func ternExceptionHandler(_ e: NSException) {
    if crashWritten == 0, let path = crashPath {
        crashWritten = 1
        var text = TernCrashes.header(message: "\(e.name.rawValue): \(e.reason ?? "")", time: Foundation.Date())
        text += e.callStackSymbols.joined(separator: "\n") + "\n"
        try? text.write(toFile: String(cString: path), atomically: false, encoding: .utf8)
    }
    previousExceptionHandler?(e)
}

/// TernCrashes installs the Swift host's crash handlers.
public enum TernCrashes {
    private static var installed = false
    static var version = ""
    static var build = ""
    static var os = ""
    static var device = ""

    /// The crash directory: <Application Support>/tern/crashes.
    static var dir: Foundation.URL? {
        TernMac.directory(.applicationSupportDirectory)?
            .appendingPathComponent("tern").appendingPathComponent("crashes")
    }

    /// install sets the handlers up, once: as early as the app can.
    public static func install() {
        guard !installed, let dir else { return }
        installed = true
        version = Foundation.Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? ""
        build = Foundation.Bundle.main.object(forInfoDictionaryKey: "CFBundleVersion") as? String ?? ""
        os = TernMac.isMac ? "macOS \(TernMac.version)" : "iOS \(UIDevice.current.systemVersion)"
        device = model()
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        crashPath = strdup(dir.appendingPathComponent("swift.crash").path)
        for (sig, name) in handledSignals {
            let h = header(message: name, time: nil)
            crashHeaders[Int(sig)] = strdup(h)
            crashHeaderLengths[Int(sig)] = h.utf8.count
            var action = sigaction()
            action.__sigaction_u.__sa_handler = ternSignalHandler
            sigemptyset(&action.sa_mask)
            action.sa_flags = SA_ONSTACK
            sigaction(sig, &action, previousActions + Int(sig))
        }
        previousExceptionHandler = NSGetUncaughtExceptionHandler()
        NSSetUncaughtExceptionHandler(ternExceptionHandler)
    }

    /// start hands Go the app's version and the phone's system, and Go
    /// turns earlier runs' crash files into reports. After SetDataDir.
    static func start() {
        install()
        var err: NSError?
        TernnativeCrashReports(version, build, os, device, &err)
    }

    /// header is a crash file's header (crash.go), with the empty line;
    /// without a time, the file's is used.
    static func header(message: String, time: Foundation.Date?) -> String {
        var h = "tern-crash 1\nkind: swift\n"
        if let time {
            let f = ISO8601DateFormatter()
            h += "time: \(f.string(from: time))\n"
        }
        h += "app: \(Foundation.Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? Foundation.Bundle.main.object(forInfoDictionaryKey: "CFBundleName") as? String ?? "")\n"
        h += "version: \(version)\nbuild: \(build)\nos: \(os)\ndevice: \(device)\n"
        h += "message: \(message.replacingOccurrences(of: "\n", with: " "))\n\n"
        // The app's load address, for symbolicating the stack with its
        // dSYM (atos -l).
        if let base = _dyld_get_image_header(0) {
            h += "load address: \(String(format: "0x%lx", UInt(bitPattern: base)))\n"
        }
        return h
    }

    /// model is the device's model identifier, such as iPhone16,1 (the
    /// simulated one on the Simulator).
    static func model() -> String {
        if let sim = ProcessInfo.processInfo.environment["SIMULATOR_MODEL_IDENTIFIER"] { return sim }
        // On a Mac uname says only arm64 or x86_64; hw.model is the Mac's
        // model, such as Mac14,3.
        if TernMac.isMac, let m = TernMac.model { return m }
        var u = utsname()
        uname(&u)
        return withUnsafeBytes(of: &u.machine) { String(decoding: $0.prefix { $0 != 0 }, as: UTF8.self) }
    }
}

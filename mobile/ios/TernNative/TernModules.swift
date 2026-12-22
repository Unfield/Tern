import Foundation
import Ternnative
import UIKit

// Native modules' glue on iOS (experimental; ADR 0035, milestone 3). A
// module's logic is Go (package mobile/module); when it needs the
// platform, Go calls a method of its glue, a subclass of TernModule in the
// module's ios/ folder, which tern native compiles into the app and names
// in the Info.plist (TernModules: module name -> class). Go's call comes as
// a device patch ("module", a negative id, {"module", "method", "args"});
// the glue answers through its TernReply, on any thread. The glue may emit
// events, which go to the module's Go handler or to the app's listeners.

/// A native module's Swift glue. Subclass it, override call (and listen,
/// reset if it watches something), and name the class in the module's Go
/// manifest (module.IOS.Class).
open class TernModule: NSObject {
    /// The module's name, as JavaScript knows it.
    public internal(set) var name = ""
    /// The host, for a view controller to present from.
    public internal(set) weak var host: TernHostController?

    public required override init() {
        super.init()
    }

    /// Runs method with args (JSON values: String, NSNumber, [Any],
    /// [String: Any], NSNull) and answers through reply, once.
    open func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        reply.fail("NotSupportedError", "\(name).\(method) is not supported on iOS")
    }

    /// The app started (on) or stopped listening to event: the first
    /// listener came, or the last went.
    open func listen(_ event: String, _ on: Bool) {}

    /// The app was replaced (tern native dev reloaded it): stop what the
    /// old one listened to.
    open func reset() {}

    /// Sends event with value (a JSON value, or nil) to the module's Go
    /// handler or the app's listeners. Any thread.
    public func emit(_ event: String, _ value: Any? = nil) {
        let json = TernModules.json(value)
        let name = self.name
        DispatchQueue.main.async { TernnativeEmit(name, event, json) }
    }
}

/// The answer to one call of a module's glue.
public final class TernReply: NSObject {
    private let id: Int
    private let generation: Int
    private weak var modules: TernModules?
    private var done = false
    private let lock = NSLock()

    init(id: Int, generation: Int, modules: TernModules) {
        self.id = id
        self.generation = generation
        self.modules = modules
    }

    /// Answers with value: a JSON value (String, NSNumber, Bool, [Any],
    /// [String: Any]) or nil for null.
    public func value(_ value: Any? = nil) {
        send(["value": value ?? NSNull()])
    }

    /// Answers with an error: name is a DOMException's, such as
    /// NotAllowedError or NotFoundError.
    public func fail(_ name: String, _ message: String) {
        send(["error": name, "message": message])
    }

    private func send(_ answer: [String: Any]) {
        lock.lock()
        let first = !done
        done = true
        lock.unlock()
        guard first else { return }
        let json = TernModules.json(answer)
        let (id, g) = (id, generation)
        DispatchQueue.main.async { [weak modules] in
            guard let modules, modules.generation == g else { return }
            TernnativeAnswer(id, json)
        }
    }
}

/// The app's modules' glue, made when Go first calls one.
public final class TernModules {
    weak var host: TernHostController?
    /// Bumped by a reload: answers to the old app's calls are dropped.
    fileprivate(set) var generation = 0
    private var classes: [String: String] = [:]
    private var made: [String: TernModule] = [:]

    init(host: TernHostController) {
        self.host = host
        classes = Foundation.Bundle.main.object(forInfoDictionaryKey: "TernModules") as? [String: String] ?? [:]
    }

    /// The glue of module name, made on first use.
    public func module(_ name: String) -> TernModule? {
        if let m = made[name] { return m }
        guard let cls = classes[name] else { return nil }
        guard let type = NSClassFromString(cls) as? TernModule.Type else {
            host?.log("native module \(name): no class \(cls) that subclasses TernModule")
            return nil
        }
        let m = type.init()
        m.name = name
        m.host = host
        made[name] = m
        return m
    }

    /// handle does what a module patch asks: "module" calls the glue,
    /// "module.listen" tells it about listeners.
    func handle(_ id: Int, _ api: String, _ arg: String) {
        let o = (try? JSONSerialization.jsonObject(with: Foundation.Data(arg.utf8))) as? [String: Any] ?? [:]
        let name = o["module"] as? String ?? ""
        if api == "module.listen" {
            module(name)?.listen(o["event"] as? String ?? "", o["on"] as? Bool ?? false)
            return
        }
        let method = o["method"] as? String ?? ""
        if host?.verbose == true { host?.log("module \(name).\(method) #\(id)") }
        let reply = TernReply(id: id, generation: generation, modules: self)
        guard let m = module(name) else {
            reply.fail("NotSupportedError", "native module \(name) has no iOS glue")
            return
        }
        m.call(method, o["args"] as? [Any] ?? [], reply)
    }

    /// reset ends the calls and listeners of an app a reload replaced.
    func reset() {
        generation += 1
        for m in made.values { m.reset() }
    }

    static func json(_ value: Any?) -> String {
        guard let value, !(value is NSNull) else { return "null" }
        if JSONSerialization.isValidJSONObject(value),
            let d = try? JSONSerialization.data(withJSONObject: value), let s = String(data: d, encoding: .utf8)
        {
            return s
        }
        // A fragment: a string, a number, a bool.
        if let d = try? JSONSerialization.data(withJSONObject: value, options: .fragmentsAllowed),
            let s = String(data: d, encoding: .utf8)
        {
            return s
        }
        return "null"
    }
}

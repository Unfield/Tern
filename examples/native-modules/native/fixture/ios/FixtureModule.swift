import Foundation
import TernFixtureKit

// The fixture module's iOS glue (package fixture): fixtureSum is the
// Swift bindings' (binaries/ternfixture.swift, which imports the static
// TernFixtureFFI), ternfixturekit_version the dynamic framework's.
final class FixtureModule: TernModule {
    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        guard method == "probe" else { return super.call(method, args, reply) }
        let a = (args.first as? NSNumber)?.int32Value ?? 0
        let b = (args.dropFirst().first as? NSNumber)?.int32Value ?? 0
        let version = String(cString: ternfixturekit_version())
        // The framework is embedded: the app's Frameworks folder has it.
        let embedded = Foundation.Bundle.main.privateFrameworksURL
            .map { FileManager.default.fileExists(atPath: $0.appendingPathComponent("TernFixtureKit.framework").path) } ?? false
        reply.value(["sum": Int(fixtureSum(a, b)), "version": version, "extras": embedded ? "ok" : "not embedded"])
    }
}

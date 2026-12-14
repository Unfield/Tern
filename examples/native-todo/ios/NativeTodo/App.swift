import Ternnative
import UIKit

/// The app: one window with Tern Native's host (mobile/ios/TernNative at
/// the repository's root). See ../../SPIKE.md.
@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
    func application(
        _ application: UIApplication,
        didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
    ) -> Bool {
        Metrics.mark("didFinishLaunching")
        return true
    }
}

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        let window = UIWindow(windowScene: scene)
        let host = TernHostController()
        let todos = Metrics.argument("-todos").flatMap(Int.init) ?? (Metrics.bench ? 500 : 3)
        let rows = Metrics.argument("-rows").flatMap(Int.init) ?? 1000
        host.props = TernnativeProps(todos, rows, Metrics.argument("-tab") ?? "todos")
        host.log = { Metrics.log($0) }
        host.verbose = ProcessInfo.processInfo.arguments.contains("-verbose")
        host.onStart = { [weak host] in
            guard let host else { return }
            Metrics.log("mount: \(todos) todos, \(host.views.count) views; go \(TernnativeStats())")
            Metrics.mark("patches applied")
            Metrics.firstFrame {
                if Metrics.bench { Bench(host: host).run() }
                if ProcessInfo.processInfo.arguments.contains("-demo") { Demo(host: host).run() }
            }
        }
        Metrics.mark("start Go")
        window.rootViewController = host
        window.makeKeyAndVisible()
        self.window = window
    }
}

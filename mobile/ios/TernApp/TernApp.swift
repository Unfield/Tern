import Foundation
import Ternnative
import UIKit

// The app around Tern Native's host (experimental): one window that shows
// a TernHostController. tern native build and tern native dev compile it
// into every app, so an app needs no Swift of its own.
//
// An app that wants to set up the host itself (props from launch
// arguments, logging, measurements) adds Swift sources (tern.json:
// mobile.ios.sources) with a class named TernSetup that conforms to
// TernAppSetup; see examples/native-todo/ios.

/// A hook into the app's start. Name the class TernSetup.
@objc public protocol TernAppSetup {
    /// Called before the host is shown: set props, log, onStart.
    static func setUp(_ host: TernHostController)
}

@main
final class TernAppDelegate: UIResponder, UIApplicationDelegate, TernMenuTarget {
    func application(_ application: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        // The log's lines go to standard output a line at a time, also
        // into a pipe (tern native test on a Mac reads them).
        setvbuf(stdout, nil, _IOLBF, 0)
        // Started from a terminal by tern native dev or test: to the front.
        let args = UserDefaults.standard.volatileDomain(forName: UserDefaults.argumentDomain)
        if args["TernDevURL"] != nil || args["TernScript"] != nil { TernMac.activate() }
        // First: a crash from here on leaves a report (TernCrashes.swift).
        TernCrashes.install()
        // Before launch ends, so that a tap on a notification that
        // launched the app reaches it (TernNotifications.swift).
        TernNotifications.shared.install()
        return true
    }

    func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Foundation.Data) {
        TernNotifications.shared.registered(deviceToken)
    }

    func application(_ application: UIApplication, didFailToRegisterForRemoteNotificationsWithError error: Swift.Error) {
        TernNotifications.shared.failed(error)
    }

    func application(
        _ application: UIApplication, didReceiveRemoteNotification userInfo: [AnyHashable: Any],
        fetchCompletionHandler done: @escaping (UIBackgroundFetchResult) -> Void
    ) {
        // A push with content-available: the app's push listeners run, in
        // the background if need be, and iOS hears when they are done.
        TernNotifications.shared.received(userInfo) { done(.newData) }
    }

    /// The menu bar, on a Mac (TernMac.swift).
    override func buildMenu(with builder: UIMenuBuilder) {
        super.buildMenu(with: builder)
        TernMac.buildMenu(builder)
    }

    /// An item of the app's menus (data-native-menu): the responder chain
    /// ends here.
    @objc func ternMenuCommand(_ sender: UICommand) {
        TernMac.perform(sender)
    }
}

final class TernSceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        // On a Mac: the window's smallest size.
        TernMac.setUp(scene)
        let window = UIWindow(windowScene: scene)
        let host = TernHostController()
        if let name = Foundation.Bundle.main.object(forInfoDictionaryKey: "TernSetup") as? String,
            let setup = NSClassFromString(name) as? TernAppSetup.Type
        {
            setup.setUp(host)
        }
        window.rootViewController = host
        window.makeKeyAndVisible()
        self.window = window
        // A link that launched the app: its URL scheme, or a universal
        // link. The app opens it once it has started.
        for c in options.urlContexts { open(c.url) }
        for a in options.userActivities { continueActivity(a) }
    }

    /// A link with the app's URL scheme, while it runs.
    func scene(_ scene: UIScene, openURLContexts contexts: Set<UIOpenURLContext>) {
        for c in contexts { open(c.url) }
    }

    /// A universal link, while it runs.
    func scene(_ scene: UIScene, continue activity: NSUserActivity) {
        continueActivity(activity)
    }

    private func continueActivity(_ a: NSUserActivity) {
        if a.activityType == NSUserActivityTypeBrowsingWeb, let url = a.webpageURL { open(url) }
    }

    private func open(_ url: Foundation.URL) {
        var err: NSError?
        TernnativeOpenURL(url.absoluteString, &err)
        if let err { NSLog("tern: link %@: %@", url.absoluteString, err.localizedDescription) }
    }
}

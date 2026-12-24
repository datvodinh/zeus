import AppRules
import ClientKit
import DesignSystem
import Glance
import SwiftUI
import UserNotifications
#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

@MainActor
final class Push: NSObject, UNUserNotificationCenterDelegate {
    static let shared = Push()

    weak var model: AppModel?
    weak var nav: Nav?
    private var token: String?
    private var sentFor: ObjectIdentifier?

    override private init() {
        super.init()
        let c = UNUserNotificationCenter.current()
        c.delegate = self
        let allow = UNNotificationAction(identifier: "allow", title: "Allow", options: [.authenticationRequired])
        let deny = UNNotificationAction(identifier: "deny", title: "Don\u{2019}t Allow", options: [.authenticationRequired])
        c.setNotificationCategories([
            UNNotificationCategory(identifier: "approval", actions: [deny, allow], intentIdentifiers: []),
            UNNotificationCategory(identifier: "approval.open", actions: [], intentIdentifiers: [])
        ])
        GlanceAnswer.give = { [weak self] id, isQuestion, allows in await self?.answer(id, isQuestion: isQuestion, allows: allows) }
    }

    /// Asks once, then registers with APNs; the token goes to the broker for this signed-in session.
    func register(client: Client) async {
        sentFor = nil
        #if DEBUG
            guard TestLaunch.asksNotifications(ProcessInfo.processInfo.environment) else { return }
        #endif
        let granted = (try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .badge, .sound])) ?? false
        guard granted else { return }
        #if os(iOS)
            UIApplication.shared.registerForRemoteNotifications()
        #else
            NSApplication.shared.registerForRemoteNotifications()
        #endif
        await send()
    }

    func didRegister(_ data: Data) {
        token = data.map { String(format: "%02x", $0) }.joined()
        Task { await send() }
    }

    private func send() async {
        guard let token, let client = model?.client, sentFor != ObjectIdentifier(client) else { return }
        #if DEBUG
            let sandbox = true
        #else
            let sandbox = false
        #endif
        #if os(iOS)
            let platform = "ios"
        #else
            let platform = "macos"
        #endif
        let req = Protocol_V1_DeviceRegister.with {
            $0.token = token
            $0.platform = platform
            $0.topic = Bundle.main.bundleIdentifier ?? ""
            $0.sandbox = sandbox
        }
        if (try? await client.send(.deviceRegister(req))) != nil { sentFor = ObjectIdentifier(client) }
    }

    func setBadge(_ n: Int) {
        UNUserNotificationCenter.current().setBadgeCount(n) { _ in }
    }

    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification) async
        -> UNNotificationPresentationOptions
    {
        [.banner, .list, .sound, .badge]
    }

    nonisolated func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse) async {
        let info = response.notification.request.content.userInfo
        guard let id = info["approval"] as? String else { return }
        let action = response.actionIdentifier
        await MainActor.run { Self.shared.handle(id: id, action: action) }
    }

    private func handle(id: String, action: String) {
        if action == "allow" || action == "deny" {
            Task { await answer(id, isQuestion: false, allows: action == "allow") }
            return
        }
        nav?.select(.inboxItem(id))
    }

    private func answer(_ id: String, isQuestion: Bool, allows: Bool) async {
        guard let model else { return }
        if model.client == nil { await model.refresh() }
        guard let client = model.client else { return }
        let params: Params =
            isQuestion
            ? .questionAnswer(
                .with {
                    $0.id = id
                    $0.from = "inbox"
                    $0.answers = [.with { $0.chosen = [Int32(allows ? AnswerRules.yes : AnswerRules.no)] }]
                })
            : .approvalResolve(
                .with {
                    $0.id = id
                    $0.decision = allows ? "allow" : "deny"
                    $0.scope = "once"
                })
        let sent = (try? await client.send(params)) != nil
        #if os(iOS)
            await Activities.answered(id, sent: sent)
        #endif
    }
}

#if os(iOS)
    final class AppDelegate: NSObject, UIApplicationDelegate {
        func application(_ application: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
            _ = Push.shared
            return true
        }

        func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
            Push.shared.didRegister(deviceToken)
        }

        func application(_ application: UIApplication, didFailToRegisterForRemoteNotificationsWithError error: Error) {}

        /// Full screen holds the app on its side (`Rotation`).
        func application(_ application: UIApplication, supportedInterfaceOrientationsFor window: UIWindow?) -> UIInterfaceOrientationMask {
            Rotation.mask
        }
    }
#else
    final class AppDelegate: NSObject, NSApplicationDelegate {
        private var left = false

        func applicationDidFinishLaunching(_ notification: Notification) {
            _ = Push.shared
        }

        func application(_ application: NSApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
            Push.shared.didRegister(deviceToken)
        }

        func application(_ application: NSApplication, didFailToRegisterForRemoteNotificationsWithError error: Error) {}

        func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
            guard !left, Later.shared.anyWaits else { return .terminateNow }
            Task {
                await Later.shared.sendAll()
                leave(sender)
            }
            Task {
                try? await Task.sleep(for: .seconds(2))
                leave(sender)
            }
            return .terminateLater
        }

        private func leave(_ app: NSApplication) {
            guard !left else { return }
            left = true
            app.reply(toApplicationShouldTerminate: true)
        }
    }
#endif

/// Opens setup links, app links (/p/…, /t/…, /inbox/…) and the widgets' links.
@MainActor
enum Links {
    static func open(_ url: URL, model: AppModel, nav: Nav) {
        if url.scheme?.lowercased() == AppInfo.scheme {
            let parts = url.pathComponents.filter { $0 != "/" }
            switch url.host() {
            case "inbox": nav.select(.inbox)
            case "approval": if let id = parts.first { nav.select(.inboxItem(id)) }
            case "thread": if let id = parts.first { nav.open(.thread(id)) }
            default: break
            }
            return
        }
        guard url.scheme == "https" || url.scheme == "http", let host = url.host() else { return }
        if let frag = url.fragment(), frag.hasPrefix("setup=") {
            model.setupToken = String(frag.dropFirst(6))
            var c = URLComponents()
            c.scheme = url.scheme
            c.host = host
            c.port = url.port
            if let b = c.url, model.broker?.host() != host || model.broker?.port != url.port {
                Task { await model.use(broker: b) }
            } else {
                Task { await model.refresh() }
            }
            return
        }
        let p = url.pathComponents.filter { $0 != "/" }
        guard p.count >= 1 else { return }
        switch p[0] {
        case "p" where p.count >= 2:
            nav.select(.chat(p[1]))
            if p.count >= 3, let tab = OverviewTab(rawValue: p[2].capitalized) { nav.openOverview(p[1], tab) }
        case "t" where p.count >= 2: nav.open(.thread(p[1]))
        case "inbox": nav.select(p.count >= 2 ? .inboxItem(p[1]) : .inbox)
        default: break
        }
    }
}

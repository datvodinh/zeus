import ClientKit
import SwiftUI

@main
struct MainApp: App {
    @State private var model: AppModel
    @State private var nav = Nav()
    @Environment(\.scenePhase) private var phase
    #if os(iOS)
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var delegate
    #else
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var delegate
    #endif

    init() {
        TestHooks.apply()
        _model = State(initialValue: AppModel())
    }

    var body: some Scene {
        WindowGroup {
            Root()
                .environment(model)
                .environment(nav)
                .preferredColorScheme(.dark)
                .modifier(TextSized())
                .scrollEdgeEffectStyle(.soft, for: .all)
                #if os(macOS)
                .frame(minWidth: 960, minHeight: 600)
                #endif
                .task {
                    Push.shared.model = model
                    Push.shared.nav = nav
                    model.onSignOut = {
                        GlanceWriter.shared.stop()
                        LiveScreens.shared.detach()
                    }
                    #if DEBUG
                    if let s = ProcessInfo.processInfo.environment["E2E_SETUP"] { model.setupToken = s }
                    #endif
                    await model.refresh()
                }
                .onOpenURL { url in Links.open(url, model: model, nav: nav) }
                .onContinueUserActivity(NSUserActivityTypeBrowsingWeb) { a in
                    if let url = a.webpageURL { Links.open(url, model: model, nav: nav) }
                }
        }
        .onChange(of: phase) { _, p in
            switch p {
            case .active:
                model.client?.resume()
                Task { await model.refresh() }
            case .background:
                model.client?.pause()
            default:
                break
            }
        }
        .commands { AppCommands(nav: nav) }
        #if os(macOS)
        .windowToolbarStyle(.unified(showsTitle: false))
        .windowResizability(.contentMinSize)
        .defaultSize(width: 1440, height: 900)
        #endif
        #if os(macOS)
        MacScenes(model: model, nav: nav)
        Settings {
            SettingsScreen()
                .environment(model)
                .environment(nav)
                .preferredColorScheme(.dark)
                .frame(minWidth: 560, minHeight: 480)
        }
        #endif
    }
}

/// Launch values the end-to-end tests pass: which broker, and a signed-in session cookie. Debug builds only.
enum TestHooks {
    static func apply() {
        #if DEBUG
        let env = ProcessInfo.processInfo.environment
        guard let s = env["E2E_BROKER_URL"], let url = URL(string: s) else { return }
        if env["E2E_KEEP_CACHE"] != "1" { DiskCache.wipeAll() }
        for c in HTTPCookieStorage.shared.cookies ?? [] { HTTPCookieStorage.shared.deleteCookie(c) }
        UserDefaults.standard.removeObject(forKey: "followed")
        UserDefaults.standard.set(Int(env["E2E_TEXT_SIZE"] ?? "") ?? TextScale.defaultStep, forKey: TextScale.key)
        UserDefaults.standard.set(s, forKey: "broker")
        for kv in (env["E2E_COOKIE"] ?? "").components(separatedBy: "; ") where kv.contains("=") {
            let i = kv.firstIndex(of: "=")!
            let props: [HTTPCookiePropertyKey: Any] = [
                .name: String(kv[..<i]), .value: String(kv[kv.index(after: i)...]),
                .domain: url.host() ?? "127.0.0.1", .path: "/",
            ]
            if let c = HTTPCookie(properties: props) { HTTPCookieStorage.shared.setCookie(c) }
        }
        #endif
    }
}

struct AppCommands: Commands {
    let nav: Nav

    var body: some Commands {
        CommandGroup(after: .newItem) {
            Button("New Project") { nav.newProject = true }
                .keyboardShortcut("n")
            Button("New Message") { nav.focusComposer += 1 }
                .keyboardShortcut("n", modifiers: [.command, .shift])
            Button("Search") { nav.select(.search) }
                .keyboardShortcut("k")
        }
        CommandMenu("Go") {
            ForEach(Array(ProjectPage.allCases.enumerated()), id: \.offset) { i, page in
                Button(page.rawValue) { if let p = nav.lastProject { nav.select(page.route(p)) } }
                    .keyboardShortcut(KeyEquivalent(Character("\(i + 1)")))
            }
            Divider()
            Button("Inbox") { nav.select(.inbox) }
            Button("Machines") { nav.select(.machines) }
            Divider()
            Button("Threads") { if let p = nav.lastProject { nav.threads(p) } }.keyboardShortcut("i", modifiers: [.command, .option])
        }
    }
}

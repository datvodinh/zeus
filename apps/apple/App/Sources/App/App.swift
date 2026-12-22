import ClientKit
import DesignSystem
import SwiftUI
import Tokens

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
        #if os(iOS)
            _ = KeyboardWatch.shared
            // An iPad nearly always opens in a regular width, so its first frame is already at the desk's sizes.
            TextScale.shared.scale = Sizes.of(AppLayout.of(mac: false, phone: UIDevice.current.userInterfaceIdiom == .phone, compactWidth: false))
        #endif
        _model = State(initialValue: AppModel())
    }

    var body: some Scene {
        WindowGroup(id: "main") {
            Root()
                .environment(model)
                .environment(nav)
                .modifier(AppLook())
                .modifier(TextSized())
                .modifier(SizesFollowLayout())
                .scrollEdgeEffectStyle(.soft, for: .all)
                #if os(macOS)
                    .frame(minWidth: 960, minHeight: 600)
                #endif
                .task {
                    Push.shared.model = model
                    Push.shared.nav = nav
                    model.onSignOut = {
                        GlanceWriter.shared.stop()
                        #if os(iOS)
                            ScreenPictureStore.shared.deleteAll()
                        #endif
                    }
                    #if DEBUG
                        if let s = ProcessInfo.processInfo.environment["E2E_SETUP"] { model.setupToken = s }
                    #endif
                    await model.refresh()
                }
                // A signed-in session enrolls this device's key right away, so Face ID confirms later without a passkey.
                .task(id: model.authState?.signedIn == true && model.authState?.deviceKey != true) {
                    if model.authState?.signedIn == true, model.authState?.deviceKey != true { _ = try? await DeviceKey.enroll(model: model) }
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
        .commands { AppCommands(nav: nav, model: model) }
        #if os(macOS)
            .windowToolbarStyle(.unified(showsTitle: false))
            .windowResizability(.contentMinSize)
            .defaultSize(width: 1440, height: 900)
        #endif
        #if os(macOS)
            MacScenes(model: model, nav: nav)
        #endif
    }
}

/// Launch values the end-to-end tests pass: which broker and a signed-in session cookie, or `E2E_RESET=1` to clear
/// what a run left behind. Debug builds only.
enum TestHooks {
    static func apply() {
        #if DEBUG
            let env = ProcessInfo.processInfo.environment
            if env["E2E_RESET"] == "1" {
                // What a test run left in this app's own storage goes (the saved server, the session, the cache, every
                // saved setting), and the launch ends before a window opens. The app then starts like a fresh install.
                DiskCache.wipeAll()
                #if os(iOS)
                    ScreenPictureStore.wipeFiles()
                #endif
                for c in HTTPCookieStorage.shared.cookies ?? [] { HTTPCookieStorage.shared.deleteCookie(c) }
                if let id = Bundle.main.bundleIdentifier { UserDefaults.standard.removePersistentDomain(forName: id) }
                AppearanceStore.defaults.removeObject(forKey: AppearanceStore.modeKey)
                AppearanceStore.defaults.removeObject(forKey: AppearanceStore.accentKey)
                UserDefaults.standard.synchronize()
                exit(0)
            }
            guard let s = env["E2E_BROKER_URL"], let url = URL(string: s) else { return }
            if env["E2E_KEEP_CACHE"] != "1" {
                DiskCache.wipeAll()
                #if os(iOS)
                    ScreenPictureStore.wipeFiles()
                #endif
                UserDefaults.standard.removeObject(forKey: "gettingStarted")
            }
            for c in HTTPCookieStorage.shared.cookies ?? [] { HTTPCookieStorage.shared.deleteCookie(c) }
            UserDefaults.standard.removeObject(forKey: "followed")
            for key in Sizes.keys { UserDefaults.standard.set(Int(env["E2E_TEXT_SIZE"] ?? "") ?? TextScale.defaultStep, forKey: key) }
            // The look a test asks for, or dark with the default accent: the pictures the design review compares.
            // "keep" leaves what the last launch chose, for the test that the choice survives a restart.
            if let look = TestLaunch.look(env) { AppearanceStore.mode = AppearanceMode(rawValue: look.rawValue) ?? .dark }
            if env["E2E_ACCENT"] != "keep" { AppearanceStore.accent = AccentChoice(rawValue: env["E2E_ACCENT"] ?? "") ?? .standard }
            UserDefaults.standard.set(s, forKey: "broker")
            for kv in (env["E2E_COOKIE"] ?? "").components(separatedBy: "; ") {
                guard let i = kv.firstIndex(of: "=") else { continue }
                let props: [HTTPCookiePropertyKey: Any] = [
                    .name: String(kv[..<i]), .value: String(kv[kv.index(after: i)...]),
                    .domain: url.host() ?? "127.0.0.1", .path: "/"
                ]
                if let c = HTTPCookie(properties: props) { HTTPCookieStorage.shared.setCookie(c) }
            }
        #endif
    }
}

/// The menu bar (design system 06, The desk's keys): every key the window answers has its command here.
struct AppCommands: Commands {
    let nav: Nav
    let model: AppModel

    var body: some Commands {
        CommandGroup(after: .newItem) {
            Button("New Project") { nav.newProject = true }
                .keyboardShortcut("n")
            Button("New Thread") { if let p = open { nav.open(.newThread(p)) } }
                .keyboardShortcut("t")
            Button("New Message") { nav.focusComposer += 1 }
                .keyboardShortcut("n", modifiers: [.command, .shift])
            Button("Search") { nav.select(.search) }
                .keyboardShortcut("k")
        }
        #if os(macOS)
            SidebarCommands()
        #endif
        CommandGroup(before: .sidebar) {
            Button("Bigger") { TextScale.shared.step = Sizes.clamp(TextScale.shared.step + 1) }
                .keyboardShortcut("+")
            Button("Smaller") { TextScale.shared.step = Sizes.clamp(TextScale.shared.step - 1) }
                .keyboardShortcut("-")
            Button("Actual Size") { TextScale.shared.step = TextScale.defaultStep }
                .keyboardShortcut("0")
            Divider()
        }
        // Before the system's Find, so Command F finds in the chat even while a text field has the focus.
        CommandGroup(before: .textEditing) {
            Button("Find in Chat") { nav.findInChat() }
                .keyboardShortcut("f")
            Button("Find Next") { FindInChat.shared.finder.next() }
                .keyboardShortcut("g")
            Button("Find Previous") { FindInChat.shared.finder.previous() }
                .keyboardShortcut("g", modifiers: [.command, .shift])
        }
        CommandMenu("Go") {
            ForEach(GoPage.allCases, id: \.self) { page in
                Button(page.rawValue) { nav.go(page) }
                    .keyboardShortcut(KeyEquivalent(page.key))
            }
            Divider()
            Button("Inbox") { nav.select(.inbox) }.keyboardShortcut("i", modifiers: [.command, .shift])
            Button("Machines") { nav.select(.machines) }.keyboardShortcut("m", modifiers: [.command, .shift])
            Divider()
            Button("Threads") { if let p = nav.lastProject { nav.threads(p) } }.keyboardShortcut("i", modifiers: [.command, .option])
            Button("Back") { nav.back() }.keyboardShortcut("[")
            Divider()
            Button("Next Project") { step(1) }.keyboardShortcut(.downArrow, modifiers: [.command, .option])
            Button("Previous Project") { step(-1) }.keyboardShortcut(.upArrow, modifiers: [.command, .option])
        }
        CommandMenu("Project") {
            Button("Project Settings\u{2026}") { if let p = open { nav.projectSettings = p } }
                .keyboardShortcut("i")
            Divider()
            Button(current?.pinned == true ? "Unpin" : "Pin") { flag { await model.setFlags($0.id, pinned: !$0.pinned) } }
                .disabled(current == nil)
            Button(current?.muted == true ? "Unmute" : "Mute") { flag { await model.setFlags($0.id, muted: !$0.muted) } }
                .disabled(current == nil)
            Button("Archive") { flag { await model.setFlags($0.id, archived: true) } }
                .disabled(current == nil)
            Divider()
            Button("Reload") { Task { await model.refresh() } }
                .keyboardShortcut("r")
        }
        CommandMenu("Thread") {
            Button("Resolve") { if let id = thread { Task { await ThreadMore.act(id, "resolve", model: model) } } }
                .keyboardShortcut("r", modifiers: [.command, .shift])
            Button("Stop") { if let id = thread { Task { await ThreadMore.act(id, "stop", model: model, undo: false) } } }
            Button("Details") { if thread != nil { nav.inspector = true } }
            Button("New Thread from Here") { if let id = thread { nav.newThreadFrom = id } }
        }
    }

    /// The project whose chat is in the main column.
    private var open: String? { Desk.chat(tab: nav.tab, last: nav.lastProject, projects: model.projects.map(\.id)) }

    /// The open project as the sidebar draws it, for the commands that flip what its row's menu flips.
    private var current: Project? { model.projects.first { $0.id == open } }

    private func flag(_ change: @escaping (Project) async -> Void) {
        if let p = current { Task { await change(p) } }
    }

    /// The thread open in the pane.
    private var thread: String? {
        if case .thread(let id)? = nav.projectsPath.last { return id }
        return nil
    }

    private func step(_ by: Int) {
        if let p = Desk.neighbor(of: open, in: model.projects.map(\.id), by: by) { nav.select(.chat(p)) }
    }
}

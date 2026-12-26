import AppRules
import ClientKit
import DesignSystem
import SwiftUI

@main
struct MainApp: App {
    @State private var model: AppModel
    @State private var nav: Nav
    @State private var away = false
    @Environment(\.scenePhase) private var phase
    #if os(iOS)
        @UIApplicationDelegateAdaptor(AppDelegate.self) private var delegate
    #else
        @NSApplicationDelegateAdaptor(AppDelegate.self) private var delegate
    #endif

    init() {
        TestHooks.apply()
        #if os(macOS)
            MacScrollBars.stayAway()
            if !MacTrial.words.contains("pointer") { MacPointer.rests() }
            if !MacTrial.words.contains("rate") { MacPageRate.stays() }
            MacTrial.starts()
        #endif
        #if os(iOS)
            _ = KeyboardWatch.shared
            TextScale.shared.scale = Sizes.of(AppLayout.of(mac: false, phone: UIDevice.current.userInterfaceIdiom == .phone, compactWidth: false))
        #endif
        let model = AppModel()
        let nav = Nav()
        _model = State(initialValue: model)
        _nav = State(initialValue: nav)
        Push.shared.model = model
        Push.shared.nav = nav
    }

    var body: some Scene {
        WindowGroup(id: "main") {
            Root()
                .environment(model)
                .environment(nav)
                .modifier(AppBase())
                .modifier(SizesFollowLayout())
                .task { await start() }
                .task(id: enrolls) { if enrolls { _ = try? await DeviceKey.enroll(model: model) } }
                .onOpenURL { url in Links.open(url, model: model, nav: nav) }
                .onContinueUserActivity(NSUserActivityTypeBrowsingWeb) { a in
                    if let url = a.webpageURL { Links.open(url, model: model, nav: nav) }
                }
        }
        .onChange(of: phase) { _, now in turn(now) }
        .commands { AppCommands(nav: nav, model: model) }
        #if os(macOS)
            .windowToolbarStyle(.unified(showsTitle: false))
            .windowResizability(.contentMinSize)
            .defaultSize(size)
        #endif
        #if os(macOS)
            MacScenes(model: model, nav: nav)
        #endif
    }

    #if os(macOS)
        private var size: CGSize {
            #if DEBUG
                if let asked = TestLaunch.window(ProcessInfo.processInfo.environment) { return CGSize(width: asked.width, height: asked.height) }
            #endif
            return CGSize(width: 1440, height: 900)
        }
    #endif

    private var enrolls: Bool { model.authState?.signedIn == true && model.authState?.deviceKey != true }

    private func start() async {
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

    private func turn(_ now: ScenePhase) {
        switch now {
        case .active:
            away = false
            model.client?.resume()
            Task { await model.refresh() }
        case .background:
            away = true
            Task {
                await Later.shared.sendAll()
                if away { model.client?.pause() }
            }
        default: break
        }
    }
}

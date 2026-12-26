#if os(macOS)
    import AppRules
    import ClientKit
    import DesignSystem
    import SwiftUI

    struct MacScenes: Scene {
        static let main = "main"
        static let page = "page"
        static let pip = "pip"
        static let about = "about"
        static let menuBarWindow = "menubar-window"
        let model: AppModel
        let nav: Nav
        @AppStorage("menuBar") private var menuBar = true

        @MainActor
        static func front(_ openWindow: OpenWindowAction) {
            let isMain: (NSWindow) -> Bool = { $0.identifier?.rawValue.hasPrefix(main) == true }
            if NSApp.isActive, let window = NSApp.mainWindow, isMain(window) { return }
            NSApp.activate(ignoringOtherApps: true)
            if let window = NSApp.windows.first(where: isMain) { window.makeKeyAndOrderFront(nil) } else { openWindow(id: main) }
        }

        var body: some Scene {
            let shown = menuBar && !without("menubar")
            MenuBarExtra(isInserted: Binding(get: { shown }, set: { if !without("menubar") { menuBar = $0 } })) {
                MacSceneHost(model: model, nav: nav) { MacMenuBar() }
            } label: {
                MacMenuBarLabel(model: model)
            }
            .menuBarExtraStyle(.window)
            Settings {
                MacSceneHost(model: model, nav: nav) { MacSettings() }
            }
            WindowGroup(id: Self.page, for: FullPage.self) { $page in
                MacSceneHost(model: model, nav: nav) { if let page = Binding($page) { MacPage(page: page) } }
            }
            .windowToolbarStyle(.unified(showsTitle: false))
            .windowResizability(.contentMinSize)
            .defaultWindowPlacement { content, _ in WindowPlacement(size: content.sizeThatFits(.unspecified)) }
            .restorationBehavior(.disabled)
            .commandsRemoved()
            WindowGroup(id: Self.pip, for: String.self) { $thread in
                MacSceneHost(model: model, nav: nav) { MacPip(id: thread ?? "") }
            }
            .windowStyle(.plain)
            .windowLevel(.floating)
            .windowResizability(.contentSize)
            .windowBackgroundDragBehavior(.enabled)
            .defaultWindowPlacement { content, context in
                let size = content.sizeThatFits(.unspecified)
                let area = context.defaultDisplay.visibleRect
                return WindowPlacement(CGPoint(x: area.maxX - size.width - 25, y: area.minY + 25), size: size)
            }
            .restorationBehavior(.disabled)
            .commandsRemoved()
            Window(Text(verbatim: "About \(AppInfo.product)"), id: Self.about) {
                MacAbout().modifier(AppBase())
            }
            .windowStyle(.hiddenTitleBar)
            .windowResizability(.contentSize)
            .defaultLaunchBehavior(.suppressed)
            .restorationBehavior(.disabled)
            .commandsRemoved()
            #if DEBUG
                Window("Menu Bar", id: Self.menuBarWindow) {
                    MacSceneHost(model: model, nav: nav) { MacMenuBar() }
                }
                .windowResizability(.contentSize)
                .defaultLaunchBehavior(.suppressed)
                .restorationBehavior(.disabled)
                .commandsRemoved()
            #endif
        }
    }

    private struct MacSceneHost<Content: View>: View {
        let model: AppModel
        let nav: Nav
        @ViewBuilder let content: Content

        var body: some View {
            Group {
                if let client = model.client { content.modifier(TellsConnection()).environment(client) }
            }
            .environment(model)
            .environment(nav)
            .modifier(AppBase())
        }
    }
#endif

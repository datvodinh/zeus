#if os(macOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    /// The Mac's other scenes: Mochi in the menu bar, the Settings window, a thread's screen at full size, the same
    /// screen as a small tile that floats over every app, and a change's diff; in Debug builds also the menu bar's
    /// content in a plain window, for the pictures.
    struct MacScenes: Scene {
        static let main = "main"
        static let screen = "screen"
        static let pip = "pip"
        static let diff = "diff"
        static let menuBarWindow = "menubar-window"
        let model: AppModel
        let nav: Nav
        @AppStorage("menuBar") private var menuBar = true

        /// Brings the app's window forward, opening one when none is left.
        @MainActor
        static func front(_ openWindow: OpenWindowAction) {
            NSApp.activate(ignoringOtherApps: true)
            if let window = NSApp.windows.first(where: { $0.identifier?.rawValue.hasPrefix(main) == true }) {
                window.makeKeyAndOrderFront(nil)
            } else {
                openWindow(id: main)
            }
        }

        var body: some Scene {
            MenuBarExtra(isInserted: $menuBar) {
                MacSceneHost(model: model, nav: nav) { MacMenuBar() }
            } label: {
                MacMenuBarLabel(model: model)
            }
            .menuBarExtraStyle(.window)
            Settings {
                MacSceneHost(model: model, nav: nav) {
                    SettingsScreen().frame(width: 558).frame(minHeight: 480, idealHeight: 640)
                }
            }
            WindowGroup(id: Self.screen, for: String.self) { $thread in
                MacSceneHost(model: model, nav: nav) { MacScreenWindow(id: thread ?? "") }
            }
            .defaultSize(width: 843, height: 620)
            .windowToolbarStyle(.unified(showsTitle: true))
            .restorationBehavior(.disabled)
            .commandsRemoved()
            WindowGroup(id: Self.diff, for: MacDiff.self) { $diff in
                MacSceneHost(model: model, nav: nav) {
                    if let diff { MacDiffWindow(change: .of(diff.target), path: diff.path) }
                }
            }
            .defaultSize(width: 1196, height: 640)
            .windowStyle(.hiddenTitleBar)
            .restorationBehavior(.disabled)
            .commandsRemoved()
            WindowGroup(id: Self.pip, for: String.self) { $thread in
                MacSceneHost(model: model, nav: nav) { MacPipTile(id: thread ?? "") }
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
            #if DEBUG
                // The picture run cannot click the status item: the same content in a window of the app's own.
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

    /// Gives a window the app's model, navigation and client, and the app's look.
    private struct MacSceneHost<Content: View>: View {
        let model: AppModel
        let nav: Nav
        @ViewBuilder var content: Content

        var body: some View {
            Group {
                if let client = model.client { content.environment(client) }
            }
            .environment(model)
            .environment(nav)
            .modifier(AppLook())
            .modifier(TextSized())
        }
    }
#endif

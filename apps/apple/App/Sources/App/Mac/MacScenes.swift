#if os(macOS)
import ClientKit
import SwiftUI

/// The Mac's other windows (mac-spec, The live screen): a thread's screen at full size, and the same screen as a
/// small tile that floats over every app.
struct MacScenes: Scene {
    static let screen = "screen"
    static let pip = "pip"
    let model: AppModel
    let nav: Nav

    var body: some Scene {
        WindowGroup(id: Self.screen, for: String.self) { $thread in
            MacSceneHost(model: model, nav: nav) { MacScreenWindow(id: thread ?? "") }
        }
        .defaultSize(width: 843, height: 620)
        .windowToolbarStyle(.unified(showsTitle: true))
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
        .preferredColorScheme(.dark)
        .modifier(TextSized())
    }
}
#endif

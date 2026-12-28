import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The window. It reads nothing that changes with the project you are in: all of its columns would be built again for it.
struct DeskRoot: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var widths = DeskWidths()
    @State private var width: CGFloat = 1440

    var body: some View {
        columns
            .environment(\.deskWidths, widths)
            .background(Theme.bg.ignoresSafeArea())
            .modifier(UnderPalette())
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                width = $0
                nav.stands(in: $0)
            }
            .modifier(Remembers())
            .modifier(RootSheets())
            .modifier(DeskWindow())
            .region("mac-window")
            .task(id: "inbox") { await client.watching([Streams.inbox]) }
            .modifier(LoadsSchedules())
    }

    private var columns: some View {
        #if os(macOS)
            MacColumns(widths: widths).steady()
        #else
            PadColumns(widths: widths, width: width)
        #endif
    }
}

private struct UnderPalette: ViewModifier {
    @Environment(Nav.self) private var nav

    func body(content: Content) -> some View {
        content
            .overlay { if nav.searching { DeskPalette().transition(.opacity) } }
            .animation(.fade, value: nav.searching)
    }
}

/// Where you are, kept for the next start.
private struct Remembers: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @SceneStorage("pane") private var paneOpen = false
    @AppStorage("lastProject") private var lastProject = ""

    func body(content: Content) -> some View {
        content
            .onChange(of: nav.sideGives) { _, _ in nav.sideTurns() }
            .onAppear(perform: remember)
            .onChange(of: nav.chat(of: model.projects), initial: true) { _, now in
                if let now, nav.lastProject != now, !nav.archived { nav.land(on: now) }
            }
            .onChange(of: model.projectsLoaded && model.projects.isEmpty, initial: true) { _, none in if none { nav.lastProject = nil } }
            .onChange(of: nav.lastProject) { _, p in lastProject = p ?? "" }
            .onChange(of: nav.pane) { _, on in if nav.tab == .projects { paneOpen = on } }
            .onChange(of: nav.sideKept) { _, on in UserDefaults.standard.set(!on, forKey: "sideHidden") }
    }

    private func remember() {
        if paneOpen, !nav.went { nav.pane = true }
    }
}

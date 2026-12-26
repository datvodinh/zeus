import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The window. It reads nothing that changes with the project you are in: all of its columns would be built again for it.
struct DeskRoot: View {
    @Environment(Client.self) private var client
    @State private var width: CGFloat = 1440

    var body: some View {
        let _ = noted("desk")
        columns
            .background(Theme.bg.ignoresSafeArea())
            .modifier(UnderPalette())
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                width = $0
            }
            .modifier(Remembers(width: width))
            .modifier(RootSheets())
            .modifier(DeskWindow())
            .region("mac-window")
            .task(id: "inbox") { await client.watching([Streams.inbox]) }
            .modifier(LoadsSchedules())
    }

    private var columns: some View {
        #if os(macOS)
            MacColumns(width: width)
        #else
            PadColumns(width: width)
        #endif
    }
}

private struct UnderPalette: ViewModifier {
    @Environment(Nav.self) private var nav

    func body(content: Content) -> some View {
        content
            .environment(\.underSearch, Kit.pointer && nav.searching)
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
    @AppStorage("sideHidden") private var sideHidden = false
    let width: CGFloat

    func body(content: Content) -> some View {
        content
            .onChange(of: DeskColumns.of(mac: Kit.pointer).sidebarHidden(paneOpen: nav.paneShown, width: Double(width)), initial: true) { _, tight in
                withAnimation(.travel) { nav.tighten(tight) }
            }
            .onAppear(perform: remember)
            .onChange(of: nav.chat(of: model.projects)) { _, now in if let now, nav.lastProject != now, !nav.archived { nav.land(on: now) } }
            .onChange(of: model.projectsLoaded && model.projects.isEmpty, initial: true) { _, none in if none { nav.lastProject = nil } }
            .onChange(of: nav.lastProject) { _, p in lastProject = p ?? "" }
            .onChange(of: nav.pane) { _, on in if nav.tab == .projects { paneOpen = on } }
            .onChange(of: nav.sideKept) { _, on in sideHidden = !on }
    }

    private func remember() {
        if sideHidden { nav.showSide(false) }
        guard nav.lastProject == nil else { return }
        if !lastProject.isEmpty { nav.lastProject = lastProject }
        if paneOpen { nav.pane = true }
    }
}

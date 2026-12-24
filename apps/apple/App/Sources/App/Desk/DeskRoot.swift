import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DeskRoot: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @SceneStorage("pane") private var paneOpen = false
    @AppStorage("lastProject") private var lastProject = ""
    @AppStorage("sideHidden") private var sideHidden = false
    @State private var width: CGFloat = 1440

    var body: some View {
        let chat = Desk.chat(tab: nav.tab, last: nav.lastProject, projects: model.projects.map(\.id))
        columns(chat)
            .environment(\.underSearch, Kit.pointer && nav.searching)
            .background(Theme.bg.ignoresSafeArea())
            .overlay { if nav.searching { DeskPalette().transition(.opacity) } }
            .animation(.fade, value: nav.searching)
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                width = $0
            }
            .onChange(of: DeskColumns.of(mac: Kit.pointer).sidebarHidden(paneOpen: nav.paneShown, width: Double(width)), initial: true) { _, tight in
                withAnimation(.travel) { nav.tighten(tight) }
            }
            .onAppear(perform: remember)
            .onChange(of: chat) { _, now in if let now, nav.lastProject != now, !nav.archived { nav.land(on: now) } }
            .onChange(of: model.projectsLoaded && model.projects.isEmpty, initial: true) { _, none in if none { nav.lastProject = nil } }
            .onChange(of: nav.lastProject) { _, p in lastProject = p ?? "" }
            .onChange(of: nav.pane) { _, on in if nav.tab == .projects { paneOpen = on } }
            .onChange(of: nav.sideKept) { _, on in sideHidden = !on }
            .modifier(RootSheets())
            .modifier(DeskWindow())
            .region("mac-window")
            #if os(iOS)
                .overlay(alignment: .bottomLeading) { HitProbe().frame(width: 2, height: 2) }
            #endif
            .task(id: "inbox") { await client.watching([Streams.inbox]) }
    }

    private func columns(_ chat: String?) -> some View {
        #if os(macOS)
            MacColumns(chat: chat, width: width)
        #else
            PadColumns(chat: chat, width: width)
        #endif
    }

    private func remember() {
        if sideHidden { nav.showSide(false) }
        guard nav.lastProject == nil else { return }
        if !lastProject.isEmpty { nav.lastProject = lastProject }
        if paneOpen { nav.pane = true }
    }
}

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
    @State private var side = CGFloat(DeskColumns.of(mac: Kit.pointer).sidebar)

    var body: some View {
        let chat = Desk.chat(tab: nav.tab, last: nav.lastProject, projects: model.projects.map(\.id))
        let cols = DeskColumns.of(mac: Kit.pointer)
        NavigationSplitView(columnVisibility: Binding(get: { nav.sideShown ? .all : .detailOnly }, set: { nav.showSide($0 != .detailOnly) })) {
            DeskSidebar(project: nav.archived ? nil : chat)
                .steady()
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.width
                } action: {
                    side = $0
                }
                .modifier(SideWidth(on: nav.sideShown))
        } detail: {
            NavigationStack { DeskMain(chat: chat).steady().environment(\.barHost, .column) }
                .steady()
                .inspector(isPresented: Binding(get: { nav.paneShown }, set: { nav.pane = $0 })) {
                    PaneColumn(project: chat)
                        .steady()
                        .modifier(PaneWidth(most: cols.paneMax(width: Double(width), sidebar: nav.sideShown ? Double(side) : 0)))
                }
        }
        .navigationSplitViewStyle(.balanced)
        .background(Theme.bg.ignoresSafeArea())
        .overlay { if nav.searching { DeskPalette().transition(.opacity) } }
        .animation(.fade, value: nav.searching)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .onChange(of: cols.sidebarHidden(paneOpen: nav.paneShown, width: Double(width)), initial: true) { _, tight in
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
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
    }

    private func remember() {
        if sideHidden { nav.showSide(false) }
        guard nav.lastProject == nil else { return }
        if !lastProject.isEmpty { nav.lastProject = lastProject }
        if paneOpen { nav.pane = true }
    }
}

private struct SideWidth: ViewModifier {
    @AppStorage("sideWidth") private var wide = DeskColumns.of(mac: Kit.pointer).sidebar
    let on: Bool

    func body(content: Content) -> some View {
        let cols = DeskColumns.of(mac: Kit.pointer)
        #if os(macOS)
            let range = CGFloat(cols.sidebarMin)...CGFloat(cols.sidebarMax)
            return
                content
                .background(MacColumnPin(width: CGFloat(cols.sidebar(dragged: wide)), range: range, on: on, key: "side") { wide = Double($0) })
                .navigationSplitViewColumnWidth(min: range.lowerBound, ideal: CGFloat(cols.sidebar), max: range.upperBound)
                .toolbar(removing: .sidebarToggle)
        #else
            return content.navigationSplitViewColumnWidth(CGFloat(cols.sidebar)).toolbar(removing: .sidebarToggle)
        #endif
    }
}

private struct PaneWidth: ViewModifier {
    @Environment(Nav.self) private var nav
    @AppStorage("paneWidth") private var base = DeskColumns.of(mac: Kit.pointer).pane
    @AppStorage("paneWideWidth") private var wide = DeskColumns.of(mac: Kit.pointer).paneWide
    let most: Double

    func body(content: Content) -> some View {
        let cols = DeskColumns.of(mac: Kit.pointer)
        #if os(macOS)
            let range = CGFloat(cols.paneMin)...CGFloat(most)
            let width = min(max(CGFloat(nav.paneWide ? wide : base), range.lowerBound), range.upperBound)
            return
                content
                .background(
                    MacColumnPin(width: width, range: range, on: nav.paneShown, key: nav.paneWide ? "wide" : "base") { now in
                        if nav.paneWide { wide = Double(now) } else { base = Double(now) }
                    }
                )
                .inspectorColumnWidth(min: range.lowerBound, ideal: width, max: range.upperBound)
        #else
            return content.inspectorColumnWidth(CGFloat(nav.paneWide ? cols.paneWide : cols.pane))
        #endif
    }
}

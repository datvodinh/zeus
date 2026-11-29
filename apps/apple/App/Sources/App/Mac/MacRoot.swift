#if os(macOS)
import ClientKit
import SwiftUI

/// The Mac window (mac-spec v1.0, The window): the sidebar, the main column, and the pane as the trailing inspector.
/// It lays the iPhone's stacks side by side. The main column is the open project's chat, Inbox, Schedules or Machines
/// (`nav.tab`); what the iPhone pushes over the chat (the Overview, a thread, a folder) opens in the pane beside it
/// (`nav.projectsPath`). Under 1100 wide with the pane open, the sidebar hides and its button shows by the traffic
/// lights.
struct MacRoot: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openSettings) private var openSettings
    @Environment(\.openWindow) private var openWindow
    /// The window remembers whether its pane was open, and launch reopens the last project.
    @SceneStorage("pane") private var paneOpen = false
    @AppStorage("lastProject") private var lastProject = ""
    @State private var columns = NavigationSplitViewVisibility.all
    @State private var width: CGFloat = 1440

    /// The project in the main column: the last one opened, else the first.
    private var project: String? {
        if let p = nav.lastProject, model.project(p) != nil { return p }
        return model.projects.first?.id
    }

    var body: some View {
        let project = self.project
        let chat = nav.tab == .projects ? project : nil
        let pane = chat != nil && nav.pane
        NavigationSplitView(columnVisibility: $columns) {
            MacSidebar(project: chat)
                .background(MacSidebarPin(width: MacMetrics.sidebar, on: columns != .detailOnly && MacTrial.name.isEmpty))
                .navigationSplitViewColumnWidth(MacMetrics.sidebar)
                .toolbar(removing: .sidebarToggle)
        } detail: {
            NavigationStack(path: path) {
                page(project)
                    .navigationDestination(for: Route.self) { RouteView(route: $0) }
                    .toolbar {
                        if columns == .detailOnly {
                            ToolbarItem(placement: .navigation) {
                                Button { columns = .all } label: { Image(systemName: "sidebar.left") }
                                    .accessibilityLabel("Show Sidebar")
                                    .accessibilityIdentifier("show-sidebar")
                            }
                        }
                    }
            }
            .id(nav.tab)
            .modifier(MacPaneColumn(open: pane, project: chat))
        }
        .navigationSplitViewStyle(.balanced)
        .toolbar(removing: .title)
        .background(Theme.bg.ignoresSafeArea())
        .overlay { if nav.searching { MacPalette().transition(.opacity) } }
        .animation(.easeOut(duration: 0.15), value: nav.searching)
        .fileHost()
        .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
        .onChange(of: pane && width < MacMetrics.tight, initial: true) { _, tight in
            withAnimation(.snappy(duration: 0.3)) { columns = tight ? .detailOnly : .all }
        }
        .onChange(of: nav.account) { _, on in
            guard on else { return }
            nav.account = false
            openSettings()
        }
        .onChange(of: nav.pip) { _, id in
            guard let id else { return }
            nav.pip = nil
            openWindow(id: MacScenes.pip, value: id)
        }
        .onExitCommand { if pane, !nav.searching { nav.closePane() } }
        .onAppear {
            if nav.lastProject == nil, !lastProject.isEmpty { nav.lastProject = lastProject }
            if paneOpen { nav.pane = true }
        }
        .onChange(of: nav.lastProject) { _, p in lastProject = p ?? "" }
        .onChange(of: nav.pane) { _, on in paneOpen = on }
        .holdLayer("chat")
        .modifier(RootSheets())
        .region("mac-window")
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
    }

    /// The stack the main column pushes on. The project chat pushes nothing: its pages open in the pane.
    private var path: Binding<[Route]> {
        switch nav.tab {
        case .projects: .constant([])
        case .inbox: Binding(get: { nav.inboxPath }, set: { nav.inboxPath = $0 })
        case .schedules: Binding(get: { nav.schedulesPath }, set: { nav.schedulesPath = $0 })
        case .machines: Binding(get: { nav.machinesPath }, set: { nav.machinesPath = $0 })
        }
    }

    @ViewBuilder
    private func page(_ project: String?) -> some View {
        switch nav.tab {
        case .projects:
            if let project {
                ChatScreen(project: project).modifier(MacColumn()).id(project)
            } else if model.projectsLoaded {
                MacFirstRun()
            } else {
                Theme.bg.ignoresSafeArea()
            }
        case .inbox: InboxScreen().macPage("Inbox")
        case .schedules: SchedulesHome().macPage("Schedules")
        case .machines: MachinesScreen().macPage("Machines", limit: MacMetrics.wide)
        }
    }
}

/// Puts the pane on the main column's trailing edge, as the system's inspector.
private struct MacPaneColumn: ViewModifier {
    @Environment(Nav.self) private var nav
    let open: Bool
    let project: String?

    func body(content: Content) -> some View {
        if MacTrial.name == "bare" {
            content
        } else {
            content.inspector(isPresented: Binding(get: { open }, set: { if !$0 { nav.closePane() } })) {
                if let project {
                    MacPane(project: project).inspectorColumnWidth(MacMetrics.pane)
                }
            }
        }
    }
}

/// The pane beside the chat (mac-spec, The pane): the project's Overview at its root, threads and folders pushed on
/// it. It narrows the chat and never covers it.
struct MacPane: View {
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        @Bindable var nav = nav
        NavigationStack(path: $nav.projectsPath) {
            OverviewScreen(project: project)
                .fileHost()
                .navigationDestination(for: Route.self) { route in
                    // A thread draws its own back button beside its capsule (mac-spec, The pane).
                    if case .thread = route { RouteView(route: route).navigationBarBackButtonHidden() } else { RouteView(route: route) }
                }
        }
        .id(project)
        .safeAreaPadding(.bottom, MacMetrics.inputBottom)
        .region("pane")
    }
}
#endif

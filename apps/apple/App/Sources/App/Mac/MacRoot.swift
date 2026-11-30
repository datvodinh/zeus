#if os(macOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    /// The Mac window (mac-spec v1.0, The window): the sidebar, the main column, and the pane as the trailing inspector.
    /// It lays the iPhone's stacks side by side. The main column is the open project's chat, Inbox, Schedules or Machines
    /// (`nav.tab`); what the iPhone pushes over the chat (the Overview, a thread, a folder) opens in the pane beside it
    /// (`nav.projectsPath`). Under 1100 wide with the pane open, the sidebar hides and its button shows by the traffic
    /// lights. The toolbar draws no band of its own: the window is one gray from top to bottom.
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
                    .background(MacSidebarPin(width: MacMetrics.sidebar, on: columns != .detailOnly))
                    .navigationSplitViewColumnWidth(MacMetrics.sidebar)
                    .toolbar(removing: .sidebarToggle)
            } detail: {
                NavigationStack(path: path) {
                    page(project)
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                        .toolbar {
                            if columns == .detailOnly {
                                ToolbarItem(placement: .navigation) {
                                    Button {
                                        columns = .all
                                    } label: {
                                        Image(systemName: "sidebar.left")
                                    }
                                    .accessibilityLabel("Show Sidebar")
                                    .accessibilityIdentifier("show-sidebar")
                                }
                            }
                        }
                }
                .id(nav.tab)
                .inspector(isPresented: Binding(get: { pane }, set: { if !$0 { nav.closePane() } })) {
                    if let chat { MacPane(project: chat).inspectorColumnWidth(MacMetrics.pane) }
                }
            }
            .navigationSplitViewStyle(.balanced)
            .toolbar(removing: .title)
            .toolbarBackgroundVisibility(.hidden, for: .windowToolbar)
            .containerBackground(Theme.bg, for: .window)
            .background(Theme.bg.ignoresSafeArea())
            .overlay { if nav.searching { MacPalette().transition(.opacity) } }
            .animation(.easeOut(duration: 0.15), value: nav.searching)
            .fileHost()
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                width = $0
            }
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
            case .machines: MacMachines()
            }
        }
    }

    /// The pane beside the chat (mac-spec, The pane): the project's Overview at its root, and over it the page on top of
    /// `nav.projectsPath` (a thread, New thread, a folder). It narrows the chat and never covers it. The pages are laid
    /// out here, not in a navigation stack of the pane's own: a stack inside the inspector pushes over the whole main
    /// column on macOS 27, chat and all.
    struct MacPane: View {
        @Environment(Nav.self) private var nav
        let project: String

        var body: some View {
            let top = nav.projectsPath.last
            ZStack {
                OverviewScreen(project: project)
                    .fileHost()
                    .opacity(top == nil ? 1 : 0)
                    .allowsHitTesting(top == nil)
                    .accessibilityHidden(top != nil)
                if let top {
                    MacPanePage(route: top)
                        .id(top)
                        .transition(.move(edge: .trailing).combined(with: .opacity))
                }
            }
            .animation(.snappy(duration: 0.28), value: nav.projectsPath)
            .clipped()
            .id(project)
            .background(Theme.bg.ignoresSafeArea())
            // One step lighter than the window (mac-spec v1.1: #1C1C1F on #161618), surfaces and all.
            .overlay { Color.white.opacity(0.025).ignoresSafeArea().allowsHitTesting(false).accessibilityHidden(true) }
            .region("pane")
        }
    }

    /// A page over the pane's Overview. A thread and New thread draw their own back button beside their capsule; any
    /// other page gets a back row above it.
    private struct MacPanePage: View {
        @Environment(Nav.self) private var nav
        let route: Route

        var body: some View {
            VStack(spacing: 0) {
                if !ownsBack {
                    HStack {
                        BackCircle { nav.back() }
                        Spacer()
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.bottom, 6)
                }
                RouteView(route: route)
            }
            // A page's first row (back and capsule) is centered 78 from the window's top, like the Overview's tabs.
            .padding(.top, 6)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Theme.bg.ignoresSafeArea())
        }

        private var ownsBack: Bool {
            switch route {
            case .thread, .newThread: true
            default: false
            }
        }
    }
#endif

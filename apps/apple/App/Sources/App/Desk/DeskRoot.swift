import ClientKit
import DesignSystem
import SwiftUI

/// The desk, the Mac's window and the iPad's in a regular width (mac-spec v1.0, The window): the iPhone's stacks side
/// by side. The main column is `nav.tab` (a chat, Inbox, Schedules or Machines); what the iPhone pushes over the chat
/// opens in the pane beside it (`nav.projectsPath`). See apps.md, The Mac window.
struct DeskRoot: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    /// The window remembers whether its pane was open, and launch reopens the last project.
    @SceneStorage("pane") private var paneOpen = false
    @AppStorage("lastProject") private var lastProject = ""
    @State private var columns = NavigationSplitViewVisibility.all
    @State private var width: CGFloat = 1440

    var body: some View {
        let chat = Desk.chat(tab: nav.tab, last: nav.lastProject, projects: model.projects.map(\.id))
        let pane = Desk.paneShown(chat: chat, open: nav.pane)
        NavigationSplitView(columnVisibility: $columns) {
            DeskSidebar(project: chat)
                .modifier(SidebarPin(on: columns != .detailOnly))
                .navigationSplitViewColumnWidth(DeskMetrics.sidebar)
                .toolbar(removing: .sidebarToggle)
        } detail: {
            NavigationStack(path: path) {
                page(chat)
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
                if let chat {
                    // A range, not one width: that is what gives the pane's edge its drag.
                    let most = Desk.paneMax(width: Double(width), sidebar: columns == .detailOnly ? 0 : Double(DeskMetrics.sidebar))
                    DeskPaneColumn(project: chat).inspectorColumnWidth(min: Desk.paneMin, ideal: Desk.pane, max: most)
                }
            }
        }
        .navigationSplitViewStyle(.balanced)
        .accessibilityHidden(fillShown)
        .modifier(MacWindow(pane: pane))
        .background(Theme.bg.ignoresSafeArea())
        .overlay { filled }
        .environment(\.deskEscape, DeskEscape(next: { nav.escapes(paneShown: pane) }, run: { nav.escape(paneShown: pane) }))
        .overlay { if nav.searching { DeskPalette().transition(.opacity) } }
        .animation(.easeOut(duration: 0.15), value: nav.searching)
        .fileHost()
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .onChange(of: Desk.sidebarHidden(paneOpen: pane, width: Double(width)), initial: true) { _, hide in
            withAnimation(.snappy(duration: 0.3)) { columns = hide ? .detailOnly : .all }
        }
        .onAppear {
            // Only on launch: an iPad that comes back from its compact width carries its own pane (`Nav.lay`).
            guard nav.lastProject == nil else { return }
            if !lastProject.isEmpty { nav.lastProject = lastProject }
            if paneOpen { nav.pane = true }
        }
        .onChange(of: nav.lastProject) { _, p in lastProject = p ?? "" }
        .onChange(of: nav.pane) { _, on in paneOpen = on }
        .modifier(RootSheets())
        #if os(iOS)
            .modifier(DiagResponder())
            .onKeyPress(phases: .down) { p in
                DiagEscape.log("root keypress escape=\(p.key == .escape) first=\(DiagEscape.firstResponder)")
                return .ignored
            }
        #endif
        .region("mac-window")
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
    }

    /// The artifact on top of the pane, filling the window over the sidebar and the chat until Escape or its button
    /// gives it back to the pane.
    @ViewBuilder private var filled: some View {
        if fillShown, let f = nav.fill {
            ArtifactScreen(project: f.project, name: f.name, filled: f)
                .padding(.top, 6)
                .background(Theme.bg.ignoresSafeArea())
                .transition(.opacity)
                #if os(macOS)
                    // The window's own Escape is on what this covers, which a click in the page takes the focus from.
                    .onExitCommand { nav.escape(paneShown: true) }
                #else
                    .modifier(DiagFillKeys())
                #endif
        }
    }

    private var fillShown: Bool {
        guard let f = nav.fill else { return false }
        return nav.projectsPath.last == .artifact(f.project, f.name)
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
    private func page(_ chat: String?) -> some View {
        switch nav.tab {
        case .projects:
            if let chat {
                ChatScreen(project: chat).modifier(DeskColumn()).id(chat)
            } else if model.projectsLoaded {
                DeskFirstRun()
            } else {
                Theme.bg.ignoresSafeArea()
            }
        case .inbox: InboxScreen().deskPage("Inbox")
        case .schedules: SchedulesHome().deskPage("Schedules")
        case .machines: DeskMachines()
        }
    }
}

/// The pane beside the chat (mac-spec, The pane): the Overview, and over it the top of `nav.projectsPath`. The pages
/// are laid out here, not in a navigation stack of the pane's own: a stack inside the inspector pushes over the whole
/// main column on macOS 27, chat and all.
struct DeskPaneColumn: View {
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
                DeskPanePage(route: top)
                    .id(top)
                    .transition(.move(edge: .trailing).combined(with: .opacity))
            }
        }
        .animation(.snappy(duration: 0.28), value: nav.projectsPath)
        .clipped()
        .id(project)
        .background(Theme.bg.ignoresSafeArea())
        // One step lighter than the window (mac-spec v1.1: #1C1C1F on #161618), surfaces and all.
        .overlay { Theme.overlay(0.025).ignoresSafeArea().allowsHitTesting(false).accessibilityHidden(true) }
        .region("pane")
    }
}

/// A page over the pane's Overview. A thread, New thread and a change draw their own back button; any other page
/// gets a back row above it.
private struct DeskPanePage: View {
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
        case .thread, .change, .newThread, .artifact: true
        default: false
        }
    }
}

/// The Mac's window around the desk: no title and no toolbar band (one gray from top to bottom), the account opens the
/// Settings window and picture in picture a window of its own. The iPad keeps the system's bars and opens the account
/// and picture in picture over the app (`RootSheets`). On both, Escape closes the palette, the live frame, then the pane.
private struct MacWindow: ViewModifier {
    let pane: Bool
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openSettings) private var openSettings
        @Environment(\.openWindow) private var openWindow
    #endif

    func body(content: Content) -> some View {
        #if os(macOS)
            content
                .toolbar(removing: .title)
                .toolbarBackgroundVisibility(.hidden, for: .windowToolbar)
                .containerBackground(Theme.bg, for: .window)
                // Filling the window hides the toolbar line, whose buttons would sit over the artifact.
                .toolbar(nav.fill == nil ? .automatic : .hidden, for: .windowToolbar)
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
                .onExitCommand { nav.escape(paneShown: pane) }
                .task {
                    // The picture run may not open menus or send keys, so it asks for these windows at launch.
                    #if DEBUG
                        for window in TestLaunch.windows(ProcessInfo.processInfo.environment) {
                            switch window {
                            case .settings: openSettings()
                            case .menuBar: openWindow(id: MacScenes.menuBarWindow)
                            }
                        }
                    #endif
                }
        #else
            // The iPad has no exit command: Escape is a key command, off while it would close nothing so that the
            // key still reaches whatever has the focus.
            content.background {
                Button("Close") {
                    DiagEscape.log("root close step=\(nav.escapes(paneShown: pane)) first=\(DiagEscape.firstResponder)")
                    nav.escape(paneShown: pane)
                }
                .keyboardShortcut(.escape, modifiers: [])
                .disabled(nav.escapes(paneShown: pane) == .nothing)
                .frame(width: 0, height: 0)
                .opacity(0)
                .accessibilityHidden(true)
            }
        #endif
    }
}

/// Mac: holds the sidebar at its width (`MacSidebarPin`). The iPad's split view keeps the width it is given.
private struct SidebarPin: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        #if os(macOS)
            content.background(MacSidebarPin(width: DeskMetrics.sidebar, on: on))
        #else
            content
        #endif
    }
}

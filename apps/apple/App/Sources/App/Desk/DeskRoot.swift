import AppRules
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
    @State private var side = DeskMetrics.sidebar

    var body: some View {
        let chat = Desk.chat(tab: nav.tab, last: nav.lastProject, projects: model.projects.map(\.id))
        let pane = Desk.paneShown(chat: chat, open: nav.pane)
        let cols = DeskMetrics.columns
        NavigationSplitView(columnVisibility: $columns) {
            DeskSidebar(project: chat)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.width
                } action: {
                    side = $0
                }
                .modifier(SidebarWidth(on: columns != .detailOnly))
        } detail: {
            NavigationStack(path: path) {
                page(chat)
                    .navigationDestination(for: Route.self) { RouteView(route: $0) }
                    .toolbar {
                        // The Mac keeps the system's sidebar button, which also brings a hidden sidebar back.
                        if columns == .detailOnly, !DeskLook.pointer {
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
                    let most = cols.paneMax(width: Double(width), sidebar: columns == .detailOnly ? 0 : Double(side))
                    DeskPaneColumn(project: chat)
                        .inspectorColumnWidth(min: CGFloat(cols.paneMin), ideal: CGFloat(cols.pane), max: CGFloat(most))
                }
            }
        }
        .navigationSplitViewStyle(.balanced)
        .accessibilityHidden(fillShown)
        .modifier(MacWindow(pane: pane))
        .background(Theme.bg.ignoresSafeArea())
        .overlay { filled }
        .overlay { if nav.searching { DeskPalette().transition(.opacity) } }
        .animation(.fade, value: nav.searching)
        .fileHost()
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .onChange(of: cols.sidebarHidden(paneOpen: pane, width: Double(width)), initial: true) { _, hide in
            withAnimation(.settle) { columns = hide ? .detailOnly : .all }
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
        case .inbox:
            if DeskLook.pointer {
                DeskInbox()
            } else {
                InboxScreen().deskPage("Inbox")
            }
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
        .animation(.settle, value: nav.projectsPath)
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
                .frame(minWidth: 800, minHeight: 520)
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
                Button("Close") { nav.escape(paneShown: pane) }
                    .keyboardShortcut(.escape, modifiers: [])
                    .disabled(nav.escapes(paneShown: pane) == .nothing)
                    .frame(width: 0, height: 0)
                    .opacity(0)
                    .accessibilityHidden(true)
            }
        #endif
    }
}

/// The sidebar's width. The Mac's drags between 200 and 320 from 240 and keeps the system's sidebar button
/// (`MacSidebarPin` gives the split view the range). The iPad's is one width, hidden behind the app's own button.
private struct SidebarWidth: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        let cols = DeskMetrics.columns
        #if os(macOS)
            content
                .background(MacSidebarPin(width: CGFloat(cols.sidebar), range: CGFloat(cols.sidebarMin)...CGFloat(cols.sidebarMax), on: on))
                .navigationSplitViewColumnWidth(min: CGFloat(cols.sidebarMin), ideal: CGFloat(cols.sidebar), max: CGFloat(cols.sidebarMax))
        #else
            content.navigationSplitViewColumnWidth(CGFloat(cols.sidebar)).toolbar(removing: .sidebarToggle)
        #endif
    }
}

import ClientKit
import Components
import DesignSystem
import SwiftUI

struct Root: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        ZStack(alignment: .bottom) {
            Group {
                switch model.phase {
                case .loading:
                    ConnectingView()
                case .needBroker:
                    BrokerScreen()
                case .unreachable(_, let offline):
                    StateView(
                        scene: offline ? .offline : .error,
                        title: offline ? "You\u{2019}re offline" : "Can\u{2019}t reach server",
                        button: "Try Again", buttonID: "try-again", glass: true
                    ) {
                        await model.refresh()
                    }
                    .region("cold-offline")
                    .task(id: Connectivity.shared.pathOK) {
                        if Connectivity.shared.pathOK { await model.refresh() }
                    }
                case .signedOut(let st):
                    SignInScreen(state: st)
                case .needPasskey:
                    PasskeyStepScreen()
                case .signedIn:
                    if let client = model.client {
                        SignedIn().environment(client)
                    } else {
                        Dots().frame(maxWidth: .infinity, maxHeight: .infinity)
                    }
                }
            }
            .background(Theme.bg.ignoresSafeArea())
            ToastView()
        }
        .tint(Theme.text)
        .toggleStyle(.board)
        .foregroundStyle(Theme.text)
    }
}

struct SignedIn: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    #if os(iOS)
        @Environment(\.horizontalSizeClass) private var size
    #endif
    /// An iPhone is always the phone layout: a large one lying on its side (Full Screen) reports a regular width, and
    /// switching to the split layout there would rebuild the app under the screen being watched.
    private var compact: Bool {
        #if os(iOS)
            size == .compact || UIDevice.current.userInterfaceIdiom == .phone
        #else
            true
        #endif
    }

    /// A new workspace: not onboarded and no project yet.
    private var onboarding: Bool { model.settings.map { !$0.onboarded } ?? false && model.projects.isEmpty }

    var body: some View {
        @Bindable var nav = nav
        Group {
            #if os(macOS)
                if onboarding {
                    OnboardingFlow()
                } else {
                    MacRoot()
                }
            #else
                if onboarding {
                    OnboardingFlow()
                } else if compact {
                    PhoneRoot()
                } else {
                    SplitRoot()
                }
            #endif
        }
        .onAppear { nav.compact = compact }
        .onChange(of: compact) { _, c in nav.compact = c }
        .environment(\.online, client.connection == .open && model.debugState != "offline")
        .modifier(Haptics(tick: model.hapticTick))
        .onChange(of: client.connection) { _, c in
            if c == .signedOut { Task { await model.refresh() } }
        }
        .sheet(isPresented: $nav.newProject) {
            NewProjectSheet { id in
                nav.newProject = false
                nav.select(.chat(id))
            }
        }
        .task { await Push.shared.register(client: client) }
        .task(id: ObjectIdentifier(client)) { LiveScreens.shared.attach(client) }
        .task(id: ObjectIdentifier(client)) { await GlanceWriter.shared.start(model: model, client: client) }
    }
}

/// Plays the model's haptic ticks: iPhone only, one per user action.
struct Haptics: ViewModifier {
    let tick: AppModel.HapticTick?

    func body(content: Content) -> some View {
        #if os(iOS)
            content.sensoryFeedback(trigger: tick) { _, new in
                switch new?.kind {
                case .send, .turnDone: .impact(weight: .light)
                case .success: .success
                case .deny: .impact(weight: .medium)
                case .stop: .impact(flexibility: .rigid)
                case .warning: .warning
                case .error: .error
                case nil: nil
                }
            }
        #else
            content
        #endif
    }
}

/// iPhone: four tabs (Projects, Inbox, Schedules, Machines) in the floating glass tab bar. The account, a project's
/// panel, approvals and new schedules open as sheets over whatever you were on.
struct PhoneRoot: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    @Namespace private var zoom

    var body: some View {
        @Bindable var nav = nav
        let inbox = client.inbox()
        TabView(selection: $nav.tab) {
            Tab("Projects", systemImage: "square.grid.2x2", value: PhoneTab.projects) {
                NavigationStack(path: $nav.projectsPath) {
                    ProjectsScreen()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .projects)
                .environment(\.coverZoom, zoom)
            }
            Tab("Inbox", systemImage: "tray", value: PhoneTab.inbox) {
                NavigationStack(path: $nav.inboxPath) {
                    InboxScreen()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .inbox)
            }
            .badge(inbox.needsYou)
            Tab("Schedules", systemImage: "calendar", value: PhoneTab.schedules) {
                NavigationStack(path: $nav.schedulesPath) {
                    SchedulesHome()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .schedules)
            }
            Tab("Machines", systemImage: "desktopcomputer", value: PhoneTab.machines) {
                NavigationStack(path: $nav.machinesPath) {
                    MachinesScreen()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .machines)
            }
        }
        .tint(Theme.text)
        .modifier(WarmTabs())
        .modifier(RootSheets())
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
        #if DEBUG && os(iOS)
            .overlay(alignment: .topLeading) { if ChromeProbe.on { ChromeProbeMark() } }
            .onChange(of: nav.tab) { _, t in ChromeProbe.shared.mark("tab \(t)") }
            .onChange(of: nav.projectsPath) { _, p in ChromeProbe.shared.mark("projects \(Self.top(p))") }
            .onChange(of: nav.inboxPath) { _, p in ChromeProbe.shared.mark("inbox \(Self.top(p))") }
            .onChange(of: nav.schedulesPath) { _, p in ChromeProbe.shared.mark("schedules \(Self.top(p))") }
            .onChange(of: nav.machinesPath) { _, p in ChromeProbe.shared.mark("machines \(Self.top(p))") }
        #endif
    }

    #if DEBUG && os(iOS)
        private static func top(_ p: [Route]) -> String {
            "\(p.count) " + (p.last.map { String(String(describing: $0).prefix { $0 != "(" }) } ?? "root")
        }
    #endif
}

/// The sheets and the picture in picture that open over the phone's tabs and the Mac's window. The Mac's account is its
/// Settings window.
struct RootSheets: ViewModifier {
    @Environment(Nav.self) private var nav
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client

    func body(content: Content) -> some View {
        @Bindable var nav = nav
        content
            .sheet(isPresented: $nav.archived) { NavigationStack { ArchivedScreen() } }
            .onChange(of: model.deleted?.id) { _, id in
                guard let id else { return }
                nav.forget(id) { client.core.thread(id: $0).thread == nil }
            }
            #if os(iOS)
                .sheet(isPresented: $nav.account) { AccountSheet() }
            #endif
            .sheet(item: Binding(get: { nav.projectSettings.map(SheetKey.init) }, set: { nav.projectSettings = $0?.id })) { k in
                ProjectSettingsSheet(project: k.id)
            }
            .sheet(item: Binding(get: { nav.approval.map(SheetKey.init) }, set: { nav.approval = $0?.id })) { k in
                ApprovalSheet(id: k.id)
            }
            .sheet(item: Binding(get: { nav.newThreadFrom.map(SheetKey.init) }, set: { nav.newThreadFrom = $0?.id })) { k in
                NewThreadSheet(from: k.id)
            }
            .overlay { if let id = nav.pip, !nav.top(.thread(id)) { PipScreen(id: id) } }
            .sheet(isPresented: $nav.newSchedule) {
                NewScheduleSheet(project: nav.newScheduleProject) { s in
                    nav.newSchedule = false
                    nav.select(.schedule(s.project, s.id))
                }
            }
    }
}

/// An id that a sheet opens for.
struct SheetKey: Identifiable, Hashable {
    let id: String
}

/// iPad: the sidebar, then the section with its own stack.
struct SplitRoot: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        @Bindable var nav = nav
        NavigationSplitView {
            Sidebar()
                .navigationSplitViewColumnWidth(min: 200, ideal: 230, max: 300)
                .navBackground(Theme.bg)
        } detail: {
            NavigationStack(path: $nav.path) {
                Group {
                    if let s = nav.section {
                        RouteView(route: s)
                    } else if let p = model.projects.first {
                        ChatScreen(project: p.id)
                    } else {
                        EmptyState(title: "No projects yet")
                    }
                }
                .navigationDestination(for: Route.self) { RouteView(route: $0) }
                .navBackground(Theme.bg)
            }
            .id(nav.section)
        }
        .onAppear {
            if nav.section == nil, let p = model.projects.first { nav.select(.chat(p.id)) }
        }
        .onChange(of: model.projects.count) { _, _ in
            if nav.section == nil, let p = model.projects.first { nav.select(.chat(p.id)) }
        }
    }
}

/// The lean sidebar: actions, then projects with their own icon and color, then the account. Flat, no disclosure groups.
struct Sidebar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    private var openProject: String? {
        switch nav.section {
        case .chat(let p), .threads(let p), .schedules(let p), .library(.some(let p)): p
        default: nil
        }
    }

    var body: some View {
        let inbox = client.inbox()
        List {
            Section {
                action("New Project", "square.and.pencil", id: "new-project") { nav.newProject = true }
                action("Search", "magnifyingglass", route: .search)
                action("Inbox", "tray", route: .inbox, badge: inbox.needsYou)
                action("Machines", "desktopcomputer", route: .machines)
                action("Agents", "chevron.left.forwardslash.chevron.right", route: .agents)
                action("Credentials", "key", route: .credentials)
            }
            Section {
                ForEach(model.projects, id: \.id) { p in
                    ProjectRow(project: p, selected: openProject == p.id) { nav.select(.chat(p.id)) }
                }
                if !model.archived.isEmpty {
                    action("Archived", "archivebox", badge: model.archived.count, id: "side-archived") { nav.archived = true }
                }
            } header: {
                Text("Projects")
                    .font(.scaled(size: 12, weight: .medium))
                    .foregroundStyle(Theme.text3)
                    .textCase(nil)
            }
        }
        .listStyle(.sidebar)
        .scrollContentBackground(.hidden)
        .tint(Theme.text)
        .accessibilityIdentifier("sidebar")
        .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
        .safeAreaInset(edge: .bottom) { AccountFooter() }
        .ignoresSafeArea(.keyboard)
    }

    private func action(
        _ label: String, _ icon: String, route: Route? = nil, badge: Int = 0, id: String? = nil,
        perform: (() -> Void)? = nil
    ) -> some View {
        SidebarRow(selected: route != nil && nav.section == route) {
            if let perform { perform() } else if let route { nav.select(route) }
        } label: {
            Image(systemName: icon)
                .font(.scaled(size: Theme.mac ? 15 : 17))
                .foregroundStyle(Theme.text)
                .frame(width: 22)
            Text(label).font(Theme.F.body).foregroundStyle(Theme.text)
            Spacer(minLength: 4)
            if badge > 0 { Badge(count: badge, small: true).accessibilityIdentifier("inbox-badge") }
        }
        .accessibilityIdentifier(id ?? "side-\(label.lowercased())")
    }
}

/// One sidebar row: the white 13% fill when selected, never accent blue.
struct SidebarRow<Label: View>: View {
    let selected: Bool
    let action: () -> Void
    @ViewBuilder var label: Label

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) { label }
                .frame(minHeight: Theme.mac ? 24 : 32)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
        .listRowBackground(
            RoundedRectangle(cornerRadius: 10, style: .continuous)
                .fill(selected ? Theme.overlay(0.13) : Color.clear)
                .padding(.horizontal, 8)
        )
    }
}

/// A project in the sidebar: its icon in its color, the name, and a small spinner while any of its threads works.
struct ProjectRow: View {
    let project: Project
    let selected: Bool
    let action: () -> Void

    var body: some View {
        SidebarRow(selected: selected, action: action) {
            ProjectIcon(project: project, size: Theme.mac ? 15 : 17)
                .frame(width: 22)
            Text(project.name).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
            Spacer(minLength: 4)
            if project.activeThreads > 0 {
                Dots(size: 4, ink: Theme.text2).accessibilityIdentifier("project-working")
            }
        }
        .accessibilityIdentifier("project-row")
        .accessibilityLabel(project.name)
    }
}

/// A project's icon drawn in its palette color, with no tile behind it.
struct ProjectIcon: View {
    let project: Project
    var size: CGFloat = 17

    var body: some View {
        let icon = ProjectLook.icon(id: project.id, icon: project.icon)
        let color = ProjectLook.color(id: project.id, color: project.color)
        Image(systemName: ProjectLook.symbols[icon] ?? "folder")
            .font(.scaled(size: size))
            .foregroundStyle(Theme.icon(ProjectLook.colors[color]))
    }
}

/// The pinned account row: avatar, name, and a menu with Settings, Machines and Sign Out.
struct AccountFooter: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openSettings) private var openSettings
    #endif

    var body: some View {
        if let st = model.authState {
            Menu {
                Button("Settings") {
                    #if os(macOS)
                        openSettings()
                    #else
                        nav.select(.settings)
                    #endif
                }
                .accessibilityIdentifier("side-settings")
                Button("Machines") { nav.select(.machines) }
                Divider()
                Button("Sign Out") { Task { await model.signOut() } }
            } label: {
                HStack(spacing: 10) {
                    Text(Fmt.initials(st.name))
                        .font(.scaled(size: 10, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 24, height: 24)
                        .background(Circle().fill(Theme.bg4))
                    Text(st.name).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer()
                    Image(systemName: "chevron.up.chevron.down").font(.scaled(size: 11)).foregroundStyle(Theme.text3)
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 12)
                .contentShape(Rectangle())
            }
            .menuStyle(.button)
            .buttonStyle(.plain)
            .menuIndicator(.hidden)
            .accessibilityIdentifier("account-menu")
        }
    }
}

/// Cold start with nothing cached: Mochi at work while the app reaches the broker.
private struct ConnectingView: View {
    var body: some View {
        VStack(spacing: 0) {
            Mochi(state: .working, size: CGFloat(200).grown)
            Text("Connecting to your machines")
                .font(.scaled(size: 24, weight: .semibold))
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .padding(.top, 18)
        }
        .padding(.horizontal, 32)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .region("connecting")
    }
}

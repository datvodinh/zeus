import ClientKit
import Components
import SwiftUI

struct Root: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        ZStack(alignment: .bottom) {
            Group {
                switch model.phase {
                case .loading:
                    ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
                case .needBroker:
                    BrokerScreen()
                case .unreachable(let cause, let offline):
                    StateView(scene: offline ? .offline : .server,
                              title: offline ? "You\u{2019}re offline" : "Can\u{2019}t reach server",
                              cause: offline ? nil : cause, button: "Try Again", buttonID: "try-again", glass: true) {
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
                        ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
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
    private var compact: Bool {
        #if os(iOS)
        size == .compact
        #else
        false
        #endif
    }

    var body: some View {
        @Bindable var nav = nav
        Group {
            if model.settings.map({ !$0.onboarded }) ?? false, model.projects.isEmpty {
                OnboardingFlow()
            } else if compact {
                PhoneRoot()
            } else {
                SplitRoot()
            }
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
            case .send?, .turnDone?: .impact(weight: .light)
            case .success?: .success
            case .deny?: .impact(weight: .medium)
            case .stop?: .impact(flexibility: .rigid)
            case .warning?: .warning
            case .error?: .error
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
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.coverZoom, zoom)
            }
            Tab("Inbox", systemImage: "tray", value: PhoneTab.inbox) {
                NavigationStack(path: $nav.inboxPath) {
                    InboxScreen()
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
            .badge(inbox.pending.count + inbox.logins.count)
            Tab("Schedules", systemImage: "calendar", value: PhoneTab.schedules) {
                NavigationStack(path: $nav.schedulesPath) {
                    SchedulesHome()
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
            Tab("Machines", systemImage: "display", value: PhoneTab.machines) {
                NavigationStack(path: $nav.machinesPath) {
                    MachinesHome()
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
        }
        .task {
            PhoneRoot.tabBarLook()
            try? await Task.sleep(for: .milliseconds(500))
            PhoneRoot.tabBarLook()
        }
        .onChange(of: inbox.pending.count + inbox.logins.count) { _, _ in
            Task { @MainActor in PhoneRoot.tabBarLook() }
        }
        .sheet(isPresented: $nav.account) { AccountSheet() }
        .sheet(item: Binding(get: { nav.panel.map(SheetKey.init) }, set: { nav.panel = $0?.id })) { k in
            ProjectPanel(project: k.id)
        }
        .sheet(item: Binding(get: { nav.approval.map(SheetKey.init) }, set: { nav.approval = $0?.id })) { k in
            ApprovalSheet(id: k.id)
        }
        .sheet(isPresented: $nav.newSchedule) {
            NewScheduleSheet(project: nav.newScheduleProject) { s in
                nav.newSchedule = false
                nav.select(.schedule(s.project, s.id))
            }
        }
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
    }

    /// The Inbox count is the only badge, white with black digits (11 bold); the selected tab sits on a 54 pt pill of
    /// white at 12%; labels are text when selected and text2 otherwise. SwiftUI owns the tab bar, so this is set on
    /// the bar itself once it exists and again whenever the count changes.
    static func tabBarLook() {
        #if os(iOS)
        guard let scene = UIApplication.shared.connectedScenes.compactMap({ $0 as? UIWindowScene }).first,
              let root = scene.keyWindow?.rootViewController, let tabs = tabController(root) else { return }
        let bar = tabs.tabBar
        let look = bar.standardAppearance.copy()
        let white = UIColor(Theme.needsYou)
        let digits: [NSAttributedString.Key: Any] = [.foregroundColor: UIColor(Theme.ink), .font: UIFont.systemFont(ofSize: 11, weight: .bold)]
        for item in [look.stackedLayoutAppearance, look.inlineLayoutAppearance, look.compactInlineLayoutAppearance] {
            item.normal.badgeBackgroundColor = white
            item.normal.badgeTextAttributes = digits
            item.normal.iconColor = UIColor(Theme.text2)
            item.normal.titleTextAttributes = [.foregroundColor: UIColor(Theme.text2)]
            item.selected.iconColor = UIColor(Theme.text)
            item.selected.titleTextAttributes = [.foregroundColor: UIColor(Theme.text)]
            item.selected.badgeBackgroundColor = white
            item.selected.badgeTextAttributes = digits
        }
        let side: CGFloat = 54
        let pill = UIGraphicsImageRenderer(size: CGSize(width: side, height: side)).image { _ in
            UIColor.white.withAlphaComponent(0.12).setFill()
            UIBezierPath(roundedRect: CGRect(x: 0, y: 0, width: side, height: side), cornerRadius: side / 2).fill()
        }
        look.selectionIndicatorImage = pill.resizableImage(withCapInsets: UIEdgeInsets(top: side / 2, left: side / 2, bottom: side / 2, right: side / 2))
        bar.standardAppearance = look
        bar.scrollEdgeAppearance = look
        for item in bar.items ?? [] {
            item.badgeColor = white
            item.setBadgeTextAttributes(digits, for: .normal)
            item.setBadgeTextAttributes(digits, for: .selected)
        }
        #endif
    }

    #if os(iOS)
    private static func tabController(_ vc: UIViewController) -> UITabBarController? {
        if let t = vc as? UITabBarController { return t }
        for child in vc.children { if let t = tabController(child) { return t } }
        return nil
    }
    #endif
}

/// An id that a sheet opens for.
struct SheetKey: Identifiable, Hashable {
    let id: String
}

/// Mac and iPad: the sidebar, then the section with its own stack.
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
                action("Inbox", "tray", route: .inbox, badge: inbox.pending.count + inbox.logins.count)
                action("Machines", "desktopcomputer", route: .machines)
                action("Agents", "chevron.left.forwardslash.chevron.right", route: .agents)
                action("Credentials", "key", route: .credentials)
            }
            Section {
                ForEach(model.projects, id: \.id) { p in
                    ProjectRow(project: p, selected: openProject == p.id) { nav.select(.chat(p.id)) }
                }
            } header: {
                Text("Projects")
                    .font(.system(size: 12, weight: .medium))
                    .foregroundStyle(Theme.text3)
                    .textCase(nil)
            }
        }
        .listStyle(.sidebar)
        .scrollContentBackground(.hidden)
        .tint(.white)
        .accessibilityIdentifier("sidebar")
        .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
        .safeAreaInset(edge: .bottom) { AccountFooter() }
        .ignoresSafeArea(.keyboard)
    }

    private func action(_ label: String, _ icon: String, route: Route? = nil, badge: Int = 0, id: String? = nil,
                        perform: (() -> Void)? = nil) -> some View {
        SidebarRow(selected: route != nil && nav.section == route) {
            if let perform { perform() } else if let route { nav.select(route) }
        } label: {
            Image(systemName: icon)
                .font(.system(size: Theme.mac ? 15 : 17))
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
                .fill(selected ? Color.white.opacity(0.13) : Color.clear)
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
                Spinner(size: 11, line: 1.5).accessibilityIdentifier("project-working")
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
            .font(.system(size: size))
            .foregroundStyle(Color(hex: ProjectLook.colors[color] ?? "#A1A1AA"))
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
                        .font(.system(size: 10, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 24, height: 24)
                        .background(Circle().fill(Theme.bg4))
                    Text(st.name).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer()
                    Image(systemName: "chevron.up.chevron.down").font(.system(size: 11)).foregroundStyle(Theme.text3)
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


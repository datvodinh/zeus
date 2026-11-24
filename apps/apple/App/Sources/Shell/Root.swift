import ClientKit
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
            .background(Theme.bg)
            ToastView()
        }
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
        .overlay(alignment: .top) {
            if client.connection == .offline {
                Text("Reconnecting…")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                    .padding(4)
                    .accessibilityIdentifier("offline")
            }
        }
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

/// iPhone: Projects, Inbox and Library tabs plus Search.
struct PhoneRoot: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client

    var body: some View {
        @Bindable var nav = nav
        let inbox = client.inbox()
        TabView(selection: $nav.tab) {
            Tab("Projects", systemImage: "bubble.left.and.bubble.right", value: PhoneTab.projects) {
                NavigationStack(path: $nav.projectsPath) {
                    ProjectsScreen()
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
            Tab("Inbox", systemImage: "tray", value: PhoneTab.inbox) {
                NavigationStack(path: $nav.inboxPath) {
                    InboxScreen()
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
            .badge(inbox.pending.count + inbox.logins.count)
            Tab("Library", systemImage: "doc.text", value: PhoneTab.library) {
                NavigationStack(path: $nav.libraryPath) {
                    LibraryScreen(project: nil)
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
            Tab(value: PhoneTab.search, role: .search) {
                NavigationStack(path: $nav.searchPath) {
                    SearchScreen()
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
        }
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
    }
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

struct Sidebar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var agents = 0
    @State private var credentials = 0

    private var openProject: String? {
        switch nav.section {
        case .chat(let p), .threads(let p), .schedules(let p), .library(.some(let p)): return p
        default: return nav.lastProject ?? model.projects.first?.id
        }
    }

    var body: some View {
        let inbox = client.inbox()
        let fleet = client.fleet()
        List {
            Section {
                ForEach(model.projects, id: \.id) { p in
                    DisclosureGroup(isExpanded: Binding(
                        get: { openProject == p.id },
                        set: { if $0 { nav.select(.chat(p.id)) } }
                    )) {
                        row("Chat", .chat(p.id), "bubble.left")
                        row("Threads", .threads(p.id), "square.grid.2x2")
                        row("Schedules", .schedules(p.id), "clock")
                        row("Library", .library(p.id), "doc.text")
                    } label: {
                        HStack {
                            Text(p.name).fontWeight(.semibold)
                            Spacer()
                            if p.openThreads > 0 {
                                Text("\(p.openThreads)").foregroundStyle(.secondary).monospacedDigit()
                            }
                        }
                        .contentShape(Rectangle())
                        .onTapGesture { nav.select(.chat(p.id)) }
                    }
                }
                Button("New Project") { nav.newProject = true }
                    .foregroundStyle(.secondary)
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("new-project")
            }
            Section {
                row("Inbox", .inbox, "tray", badge: inbox.pending.count + inbox.logins.count)
                    .accessibilityIdentifier("side-inbox")
            }
            Section {
                row("Machines", .machines, "desktopcomputer",
                    count: fleet.machines.filter { $0.status == "approved" }.count)
                row("Agents", .agents, "person.2", count: agents)
                row("Credentials", .credentials, "key", count: credentials)
                #if os(iOS)
                row("Settings", .settings, "gearshape")
                #endif
            }
        }
        .listStyle(.sidebar)
        .accessibilityIdentifier("sidebar")
        .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
        .task(id: nav.section) {
            if let a = try? await client.call(.agentList(.init()), { if case .agents(let x) = $0 { x } else { nil } }) {
                agents = a.agents.count
            }
            if let c = try? await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }) {
                credentials = c.credentials.count
            }
        }
        .safeAreaInset(edge: .bottom) {
            if let st = model.authState {
                HStack(spacing: 10) {
                    Text(Fmt.initials(st.name))
                        .font(.caption.weight(.semibold))
                        .frame(width: 26, height: 26)
                        .background(Circle().fill(Theme.fill))
                    Text(st.name)
                    Spacer()
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 10)
            }
        }
    }

    private func row(_ label: String, _ r: Route, _ icon: String, badge: Int = 0, count: Int? = nil) -> some View {
        Button {
            nav.select(r)
        } label: {
            HStack {
                Label(label, systemImage: icon)
                Spacer()
                if badge > 0 {
                    Text("\(badge)")
                        .font(.caption.weight(.semibold))
                        .padding(.horizontal, 6)
                        .background(Capsule().fill(Theme.danger))
                        .accessibilityIdentifier("inbox-badge")
                } else if let count {
                    Text("\(count)").foregroundStyle(.secondary).monospacedDigit()
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("side-\(label.lowercased())")
        .listRowBackground(nav.section == r ? Theme.fill : Color.clear)
    }
}

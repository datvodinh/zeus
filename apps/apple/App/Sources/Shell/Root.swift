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
    @State private var offline = false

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
            if offline {
                ActivityCapsule(text: "Reconnecting")
                    .padding(.top, 4)
                    .transition(.opacity)
                    .accessibilityIdentifier("offline")
            }
        }
        .animation(.easeOut(duration: 0.2), value: offline)
        .task(id: client.connection == .offline) {
            guard client.connection == .offline else { offline = false; return }
            try? await Task.sleep(for: .seconds(1))
            if !Task.isCancelled, client.connection == .offline { offline = true }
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
            Tab("Search", systemImage: "magnifyingglass", value: PhoneTab.search, role: .search) {
                NavigationStack(path: $nav.searchPath) {
                    SearchScreen(field: false)
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
            }
        }
        .searchable(text: $nav.query, prompt: "Projects and threads")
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
                .containerBackground(Theme.bg, for: .navigation)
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
                .containerBackground(Theme.bg, for: .navigation)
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
                        row("Chat", .chat(p.id))
                        row("Threads", .threads(p.id))
                        row("Schedules", .schedules(p.id))
                        row("Library", .library(p.id))
                    } label: {
                        HStack {
                            Text(p.name).font(Theme.F.headline)
                            Spacer()
                            if p.openThreads > 0 {
                                Text("\(p.openThreads)").font(Theme.F.caption).foregroundStyle(Theme.text2).monospacedDigit()
                            }
                        }
                        .contentShape(Rectangle())
                        .onTapGesture { nav.select(.chat(p.id)) }
                    }
                }
                Button("New Project") { nav.newProject = true }
                    .font(Theme.F.body)
                    .foregroundStyle(Theme.text2)
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("new-project")
            }
            Section {
                row("Inbox", .inbox, badge: inbox.pending.count + inbox.logins.count)
            }
            Section {
                row("Machines", .machines, count: fleet.machines.filter { $0.status == "approved" }.count)
                row("Agents", .agents, count: agents)
                row("Credentials", .credentials, count: credentials)
                #if os(iOS)
                row("Settings", .settings)
                #endif
            }
        }
        .listStyle(.sidebar)
        .scrollContentBackground(.hidden)
        .ignoresSafeArea(.keyboard)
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
                        .font(.system(size: 10, weight: .semibold))
                        .frame(width: 26, height: 26)
                        .background(Circle().fill(Theme.bg4))
                    Text(st.name).font(Theme.F.body)
                    Spacer()
                }
                .padding(.horizontal, 20)
                .padding(.vertical, 14)
            }
        }
    }

    private func row(_ label: String, _ r: Route, badge: Int = 0, count: Int? = nil) -> some View {
        Button {
            nav.select(r)
        } label: {
            HStack {
                Text(label).font(Theme.F.body)
                Spacer()
                if badge > 0 {
                    Badge(count: badge, small: true).accessibilityIdentifier("inbox-badge")
                } else if let count {
                    Text("\(count)").font(Theme.F.caption).foregroundStyle(Theme.text2).monospacedDigit()
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("side-\(label.lowercased())")
        .listRowBackground(
            RoundedRectangle(cornerRadius: 9, style: .continuous)
                .fill(nav.section == r ? Color.white.opacity(0.13) : Color.clear)
                .padding(.horizontal, 10)
        )
    }
}

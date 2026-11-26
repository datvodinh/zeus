import ClientKit
import CoreFFI
import SwiftUI

/// A project the search is narrowed to, shown as a token in the field.
struct SearchToken: Identifiable, Hashable {
    let id: String
}

/// iPhone home: the avatar (Account) and + in the bar, the one search, then the projects as covers in two columns,
/// sorted needs you, running, scheduled, done, idle.
struct ProjectsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var next: [String: Int64] = [:]

    var body: some View {
        @Bindable var nav = nav
        let failure = model.projectsError.map { cause in
            Connectivity.shared.pathOK
                ? LoadFailure(title: "Couldn\u{2019}t load Projects", cause: cause) { await model.retryProjects() }
                : LoadFailure(title: "You\u{2019}re offline", cause: "", retry: { await model.retryProjects() }, offline: true)
        }
        let pending = client.inbox().pending
        let covers = model.projects.map { p in
            (p, ProjectStatus.of(p, threads: client.threads(p.id), asks: pending.filter { $0.project == p.id }, next: next[p.id]))
        }
        .sorted { a, b in a.1.kind.rawValue != b.1.kind.rawValue ? a.1.kind.rawValue < b.1.kind.rawValue : a.0.name < b.0.name }
        Loading(ready: model.projectsLoaded, failed: model.projectsLoaded ? nil : failure) {
            if model.projects.isEmpty {
                FirstRun { nav.newProject = true }
            } else if !nav.query.trimmingCharacters(in: .whitespaces).isEmpty {
                SearchResults(query: nav.query, project: nav.searchProject)
            } else {
                ScrollView {
                    LazyVGrid(columns: Theme.coverColumns, alignment: .leading, spacing: 20) {
                        ForEach(covers, id: \.0.id) { p, st in
                            ProjectCover(project: p, status: st)
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 4)
                    .padding(.bottom, 120)
                    .animation(.snappy(duration: 0.3), value: covers.map(\.0.id))
                    .region("projects")
                }
                .refreshable {
                    await model.loadProjects()
                    await client.refresh(model.projects.map { Streams.chat($0.id) })
                    await loadNext()
                }
            }
        } skeleton: {
            SkeletonScreen {
                LazyVGrid(columns: Theme.coverColumns, alignment: .leading, spacing: 20) {
                    ForEach(0..<6, id: \.self) { i in
                        VStack(alignment: .leading, spacing: 0) {
                            SkeletonBlock(radius: Theme.R.card).frame(height: Theme.coverHeight)
                            SkeletonBar(size: .text, width: [96, 120, 84, 104, 112, 90][i]).padding(.top, 13)
                            SkeletonBar(size: .small, width: [72, 88, 64, 96, 80, 70][i]).padding(.top, 8)
                        }
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 4)
                Spacer(minLength: 0)
            }
        }
        .screen()
        .navigationTitle("Projects")
        .inlineTitle()
        .connectionUnderBar()
        .searchable(text: $nav.query, tokens: Binding(get: { nav.searchProject.map { [SearchToken(id: $0)] } ?? [] },
                                                      set: { nav.searchProject = $0.first?.id }),
                    isPresented: $nav.searching, prompt: "Search") { t in
            Text(model.project(t.id)?.name ?? "")
        }
        .onChange(of: nav.searching) { _, on in if !on { nav.searchProject = nil } }
        .fileHost()
        .toolbar {
            ToolbarItem(placement: .navigation) {
                Button { nav.account = true } label: {
                    Text(String((model.authState?.name ?? "").trimmingCharacters(in: .whitespaces).prefix(1)).uppercased())
                        .font(.scaled(size: 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                }
                .accessibilityLabel("Account")
                .accessibilityIdentifier("open-account")
            }
            ToolbarItem(placement: .primaryAction) {
                Button { nav.newProject = true } label: { Image(systemName: "plus") }
                    .accessibilityLabel("New Project")
                    .accessibilityIdentifier("new-project-phone")
            }
        }
        .task(id: model.projects.map(\.id)) {
            await loadNext()
            await client.watching(model.projects.map { Streams.chat($0.id) })
        }
    }

    /// The next run of each project's active schedules, for "Next run 08:00".
    private func loadNext() async {
        guard let all = await loadSchedules(client, "") else { return }
        var n: [String: Int64] = [:]
        for s in all where s.state == "active" && s.nextRunMs > 0 {
            n[s.project] = min(n[s.project] ?? .max, s.nextRunMs)
        }
        next = n
    }
}

/// First run: the Projects scene, one line, one tinted button.
struct FirstRun: View {
    let action: () -> Void

    var body: some View {
        StateView(scene: .projects, title: "Start your first project", button: "New Project",
                  buttonID: "new-project-zero") { action() }
            .region("first-run")
    }
}

/// A feed that keeps to the bottom while you're at the bottom.
struct FeedScroll<Content: View, Top: View>: View {
    let last: String
    /// A thread starts at the top when it is short (live screen, Plan, transcript) and fades out under the pinned
    /// live screen; chat sits at the bottom.
    var top = false
    var fade = false
    @ViewBuilder var content: Content
    @ViewBuilder var header: (ScrollViewProxy) -> Top
    @State private var nearBottom = true
    @State private var fresh = false

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: Theme.mac ? 10 : 12) {
                    content
                    Color.clear.frame(height: 1).id("bottom")
                }
                .padding(.horizontal, Theme.mac ? 28 : Theme.S.edge)
                .padding(.top, fade ? FeedScroll.fadeHeight : 8)
                .frame(maxWidth: Theme.mac ? 720 : .infinity)
                .frame(maxWidth: .infinity)
            }
            .screen()
            .modifier(TopFade(on: fade, height: FeedScroll.fadeHeight))
            .defaultScrollAnchor(.bottom, for: .initialOffset)
            .defaultScrollAnchor(.bottom, for: .sizeChanges)
            .defaultScrollAnchor(top ? .top : .bottom, for: .alignment)
            .scrollDismissesKeyboard(.interactively)
            .onScrollGeometryChange(for: Bool.self) { g in
                g.visibleRect.maxY >= g.contentSize.height - 80
            } action: { _, near in
                nearBottom = near
                if near { fresh = false }
            }
            .onChange(of: last) { _, _ in
                if nearBottom {
                    withAnimation(.easeOut(duration: 0.15)) { proxy.scrollTo("bottom", anchor: .bottom) }
                } else {
                    withAnimation(.easeOut(duration: 0.2)) { fresh = true }
                }
            }
            .overlay(alignment: .top) { header(proxy).padding(.top, 8) }
            .overlay(alignment: .bottom) {
                if fresh {
                    Button {
                        withAnimation(.spring(duration: 0.4)) { proxy.scrollTo("bottom", anchor: .bottom) }
                        fresh = false
                    } label: {
                        ActivityCapsule(text: "New activity", spinning: false, icon: "arrow.down")
                    }
                    .buttonStyle(.plain)
                    .padding(.bottom, 12)
                    .transition(.opacity.combined(with: .scale(scale: 0.95)))
                    .accessibilityIdentifier("new-activity")
                }
            }
        }
    }
}

extension FeedScroll {
    static var fadeHeight: CGFloat { 24 }
}

/// Content fading out over its top edge, for a feed pinned under something that isn't a bar.
private struct TopFade: ViewModifier {
    let on: Bool
    let height: CGFloat

    func body(content: Content) -> some View {
        if on {
            content.mask {
                VStack(spacing: 0) {
                    LinearGradient(colors: [.clear, .black], startPoint: .top, endPoint: .bottom).frame(height: height)
                    Color.black.ignoresSafeArea(edges: [.horizontal, .bottom])
                }
            }
        } else {
            content
        }
    }
}

extension FeedScroll where Top == EmptyView {
    init(last: String, @ViewBuilder content: () -> Content) {
        self.last = last
        self.content = content()
        header = { _ in EmptyView() }
    }
}

/// Project chat with the coordinator; the inspector shows threads that work or need you.
struct ChatScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        @Bindable var nav = nav
        let chat = client.chat(project)
        let name = model.project(project)?.name ?? ""
        let working = chat.threads.filter { $0.state == "working" }
        let needs = chat.threads.filter { ["needs_you", "paused", "failed"].contains($0.state) }
        let outbox = client.outbox.pending(project)
        VStack(spacing: 0) {
            Loading(ready: chat.loaded || !outbox.isEmpty, failed: client.loadFailure("this chat", loaded: chat.loaded, model: model)) {
                if chat.items.isEmpty, outbox.isEmpty {
                    Color.clear.frame(maxWidth: .infinity, maxHeight: .infinity)
                } else {
                    FeedScroll(last: "\(chat.items.count):\(chat.items.last?.hashValue ?? 0):\(chat.working):\(outbox.map { "\($0.id)\($0.state)" })") {
                        FeedView(items: chat.items, stream: Streams.chat(project), project: project, working: chat.working, workingSince: chat.workingSinceMs)
                        ForEach(outbox) { PendingBubble(item: $0, outbox: client.outbox) }
                    }
                    .region("chat-feed")
                }
            } skeleton: {
                ChatSkeleton()
            }
            .safeAreaBar(edge: .bottom) {
                Composer(project: nav.compact ? project : nil) { text in
                    client.outbox.send(project: project, text: text)
                    model.haptic(.send)
                    return true
                }
            }
        }
        .connectionUnderBar()
        .fileHost()
        .onChange(of: chat.working) { was, now in if was, !now { model.haptic(.turnDone) } }
        .background(Theme.bg.ignoresSafeArea())
        .projectTabs(project, .chat, title: name)
        .inlineTitle()
        .toolbar {
            if nav.compact {
                ToolbarItem(placement: .principal) {
                    Button { nav.openPanel(project, .settings) } label: {
                        Text(name).font(Theme.F.name).lineLimit(1).padding(.horizontal, 14).frame(height: 36)
                    }
                    .buttonStyle(.plain)
                    .glassEffect(.regular.interactive(), in: .capsule)
                    .accessibilityIdentifier("project-name-capsule")
                }
                ToolbarItem(placement: .primaryAction) {
                    let dot = !needs.filter({ $0.state == "needs_you" }).isEmpty || client.inbox().pending.contains { $0.project == project }
                    Button { nav.openPanel(project, nil) } label: {
                        Image(systemName: "sidebar.right")
                            .overlay(alignment: .topTrailing) {
                                if dot {
                                    Circle().fill(Theme.needsYou).frame(width: 9, height: 9)
                                        .offset(x: 5, y: -4)
                                        .accessibilityIdentifier("needs-you-dot")
                                }
                            }
                    }
                    .accessibilityLabel("Threads, Files and Settings")
                    .accessibilityIdentifier("open-threads")
                }
            }
        }
        .inspector(isPresented: Binding(get: { !nav.compact && nav.inspector }, set: { nav.inspector = $0 })) {
            ScrollView {
                VStack(alignment: .leading, spacing: 10) {
                    if !working.isEmpty {
                        Text("Working").font(Theme.F.header).foregroundStyle(Theme.text2).padding(.leading, 2)
                        grid(working)
                    }
                    if !needs.isEmpty {
                        Text("Needs you").font(Theme.F.header).foregroundStyle(Theme.text2).padding(.leading, 2).padding(.top, 10)
                        grid(needs)
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.macInspector.ignoresSafeArea())
            .navBackground(Theme.macInspector)
            .inspectorColumnWidth(min: 280, ideal: 320, max: 420)
            .region("chat-inspector")
        }
        .task(id: project) {
            nav.lastProject = project
            await client.watching([Streams.chat(project)])
        }
    }

    private func grid(_ ts: [ThreadVm]) -> some View {
        LazyVGrid(columns: [GridItem(.flexible(), spacing: 10), GridItem(.flexible())], spacing: 10) {
            ForEach(ts) { ThreadCard(thread: $0) }
        }
    }
}

enum ThreadFilter: String, CaseIterable {
    case all = "All", working = "Working", done = "Done"
}

/// A project's threads as cards (Mac and iPad), what needs you first, filtered from the toolbar menu.
struct ThreadsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var query = ""
    @State private var filter = ThreadFilter.all

    private static let order = ["needs_you": 0, "working": 1, "paused": 2, "review_ready": 3, "failed": 4, "done": 5]

    var body: some View {
        let list = client.threads(project)
            .filter { filter == .all ? true : filter == .working ? $0.state != "done" : $0.state == "done" }
            .filter { query.isEmpty || $0.title.localizedCaseInsensitiveContains(query) }
            .sorted {
                let a = Self.order[$0.state] ?? 9
                let b = Self.order[$1.state] ?? 9
                return a != b ? a < b : $0.updatedMs > $1.updatedMs
            }
        let chat = client.chat(project)
        let any = !client.threads(project).isEmpty
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            if !any {
                StateView(scene: .threads, title: "No threads yet")
            } else if list.isEmpty {
                StateView(scene: .search, title: query.isEmpty ? (filter == .working ? "Nothing working" : "Nothing done yet") : "No results for \u{201C}\(query)\u{201D}")
            } else {
                ScrollView {
                    LazyVGrid(columns: [GridItem(.adaptive(minimum: Theme.mac ? 220 : 150), spacing: Theme.mac ? 18 : 12)],
                              spacing: Theme.mac ? 18 : 12) {
                        ForEach(list) { ThreadCard(thread: $0) }
                    }
                    .padding(.horizontal, Theme.mac ? 24 : Theme.S.edge)
                    .padding(.vertical, 8)
                    .region("threads-grid")
                }
                .refreshable { await client.refresh([Streams.chat(project)]) }
            }
        } skeleton: {
            GridSkeleton(dot: true)
        }
        .screen()
        .projectTabs(project, .threads, title: "Threads")
        .connectionUnderBar()
        .searchable(text: $query)
        .toolbar {
            if nav.compact {
                ToolbarItem(placement: .primaryAction) {
                    Button("Schedules") { nav.open(.schedules(project)) }
                }
            } else if any {
                ToolbarItem(placement: .primaryAction) { FilterMenu(value: $filter, all: .all) }
            }
        }
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }
}

/// A message still on its way out: 50% while it waits for the connection ("Sends when online"); after three failed
/// tries it stays at full strength with a red "!" ("Not sent · Tap to retry", long press to delete).
struct PendingBubble: View {
    @Environment(Client.self) private var client
    let item: Outbox.Item
    let outbox: Outbox

    var body: some View {
        let failed = item.state == .failed
        let files = client.attachments.items(item.files)
        let uploading = files.contains { if case .uploading = $0.state { true } else { false } }
        let waiting = item.state == .queued && !uploading
        VStack(alignment: .trailing, spacing: 4) {
            if !files.isEmpty {
                SentFiles(project: item.project, files: files.map { FileRefVm(path: $0.path.isEmpty ? $0.name : $0.path, size: $0.size, mime: $0.mime) })
                    .opacity(failed ? 1 : 0.5)
            }
            HStack(alignment: .center, spacing: 8) {
                if !item.text.isEmpty { YouBubble(text: item.text) }
                if failed {
                    Image(systemName: "exclamationmark.circle.fill")
                        .font(.scaled(size: 16))
                        .foregroundStyle(Theme.danger)
                        .accessibilityHidden(true)
                }
            }
            .opacity(waiting ? 0.5 : 1)
            if failed || waiting || uploading {
                Text(failed ? "Not sent \u{00B7} Tap to retry" : uploading ? "Sending" : "Sends when online")
                    .font(.scaled(size: 13))
                    .foregroundStyle(failed ? Theme.danger : Theme.text3)
            }
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
        .contentShape(Rectangle())
        .onTapGesture { if failed { outbox.retry(item.id) } }
        .contextMenu {
            if failed {
                Button("Retry") { outbox.retry(item.id) }
                Button("Delete", role: .destructive) { outbox.delete(item.id) }
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(failed ? "failed-message" : waiting ? "queued-message" : "you-message")
        .accessibilityAddTraits(failed ? .isButton : [])
    }
}

/// The chat while its first page loads, anchored to the bottom like the feed: coordinator lines, your bubble, a
/// thread card.
struct ChatSkeleton: View {
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 22) {
                Spacer(minLength: 0)
                VStack(alignment: .leading, spacing: 8) {
                    SkeletonBar(size: .small, width: 84)
                    SkeletonBar(width: 260)
                    SkeletonBar(width: 220)
                }
                HStack {
                    Spacer(minLength: 60)
                    SkeletonBlock(radius: Theme.R.bubble).frame(width: 190, height: 38)
                }
                VStack(alignment: .leading, spacing: 8) {
                    SkeletonBar(size: .small, width: 84)
                    SkeletonBar(width: 280)
                    SkeletonBar(width: 240)
                    SkeletonBar(width: 150)
                }
                SkeletonBlock(radius: Theme.R.card).frame(height: 86)
                HStack {
                    Spacer(minLength: 60)
                    SkeletonBlock(radius: Theme.R.bubble).frame(width: 140, height: 38)
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 12)
        }
    }
}

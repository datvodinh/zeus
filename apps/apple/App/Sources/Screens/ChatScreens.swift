import ClientKit
import CoreFFI
import SwiftUI

/// A project the search is narrowed to, shown as a token in the field.
struct SearchToken: Identifiable, Hashable {
    let id: String
}

/// iPhone home: Projects as a chat list (design system 1). The avatar (Account) and + in the bar, the search, then one
/// row per project, pinned first, then by the latest message. Swipe or hold a row to pin, mute or archive it.
struct ProjectsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.coverZoom) private var zoom
    @State private var touching = false
    @State private var shown: [String] = []

    var body: some View {
        @Bindable var nav = nav
        let failure = model.projectsError.map { cause in
            Connectivity.shared.pathOK
                ? LoadFailure(title: "Couldn\u{2019}t load Projects", cause: cause) { await model.retryProjects() }
                : LoadFailure(title: "You\u{2019}re offline", cause: "", retry: { await model.retryProjects() }, offline: true)
        }
        let rows = ordered
        Loading(ready: model.projectsLoaded, failed: model.projectsLoaded ? nil : failure) {
            if !nav.query.trimmingCharacters(in: .whitespaces).isEmpty {
                SearchResults(query: nav.query, project: nav.searchProject)
            } else if model.projects.isEmpty {
                FirstRun { nav.newProject = true }
            } else {
                List {
                    ForEach(rows, id: \.id) { p in
                        row(p)
                    }
                }
                .listStyle(.plain)
                .scrollContentBackground(.hidden)
                .contentMargins(.bottom, 120, for: .scrollContent)
                .environment(\.defaultMinListRowHeight, 88)
                .simultaneousGesture(DragGesture(minimumDistance: 0).onChanged { _ in touching = true }.onEnded { _ in touching = false })
                .onScrollPhaseChange { _, phase in if phase == .idle { settle() } }
                .region("projects")
                .refreshable {
                    await model.loadProjects()
                    await client.refresh(model.projects.map { Streams.chat($0.id) })
                }
            }
        } skeleton: {
            SkeletonScreen {
                VStack(spacing: 0) {
                    ForEach(0..<7, id: \.self) { ProjectRowSkeleton(i: $0) }
                }
                .padding(.top, 4)
                Spacer(minLength: 0)
            }
        }
        .screen()
        .navigationTitle("Projects")
        .inlineTitle()
        .connectionCapsule()
        .searchable(text: $nav.query, tokens: Binding(get: { nav.searchProject.map { [SearchToken(id: $0)] } ?? [] },
                                                      set: { nav.searchProject = $0.first?.id }),
                    isPresented: $nav.searching, placement: Self.searchPlacement, prompt: "Search") { t in
            Text(model.project(t.id)?.name ?? "")
        }
        .onChange(of: nav.searching) { _, on in if !on { nav.searchProject = nil } }
        .onChange(of: model.projects.map(\.id)) { _, _ in if !touching { settle() } }
        .onAppear(perform: settle)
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
            await client.watching(model.projects.map { Streams.chat($0.id) })
        }
    }

    #if os(iOS)
    static let searchPlacement = SearchFieldPlacement.navigationBarDrawer(displayMode: .always)
    #else
    static let searchPlacement = SearchFieldPlacement.automatic
    #endif

    /// The broker's order, held while the list is touched or scrolling so a row never moves under a finger.
    private var ordered: [Project] {
        let byID = Dictionary(model.projects.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        let kept = shown.compactMap { byID[$0] }
        let fresh = model.projects.filter { !shown.contains($0.id) }
        return shown.isEmpty ? model.projects : fresh + kept
    }

    private func settle() {
        withAnimation(.snappy(duration: 0.3)) { shown = model.projects.map(\.id) }
    }

    private func row(_ p: Project) -> some View {
        Button { nav.open(.chat(p.id)) } label: {
            ProjectRowView(project: p)
        }
        .buttonStyle(.plain)
        .modifier(ZoomSource(id: p.id, ns: zoom))
        .listRowInsets(EdgeInsets())
        .listRowSeparator(.hidden)
        .listRowBackground(Color.clear)
        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
            Button { flag(p, archived: true) } label: { Label("Archive", systemImage: "archivebox") }
                .tint(Theme.bg4)
                .accessibilityIdentifier("archive-project")
            Button { flag(p, muted: !p.muted) } label: {
                Label(p.muted ? "Unmute" : "Mute", systemImage: p.muted ? "bell" : "bell.slash")
            }
            .tint(Theme.bg4)
            .accessibilityIdentifier("mute-project")
            Button { flag(p, pinned: !p.pinned) } label: {
                Label(p.pinned ? "Unpin" : "Pin", systemImage: p.pinned ? "pin.slash" : "pin")
            }
            .tint(Theme.bg4)
            .accessibilityIdentifier("pin-project")
        }
        .contextMenu {
            Button { flag(p, pinned: !p.pinned) } label: { Label(p.pinned ? "Unpin" : "Pin", systemImage: p.pinned ? "pin.slash" : "pin") }
            Button { flag(p, muted: !p.muted) } label: { Label(p.muted ? "Unmute" : "Mute", systemImage: p.muted ? "bell" : "bell.slash") }
            Button { flag(p, archived: true) } label: { Label("Archive", systemImage: "archivebox") }
        } preview: {
            ChatPreview(project: p)
        }
    }

    private func flag(_ p: Project, pinned: Bool? = nil, muted: Bool? = nil, archived: Bool? = nil) {
        Task { await model.setFlags(p.id, pinned: pinned, muted: muted, archived: archived) }
    }
}

/// The chat behind a held row: the last few posts, read only.
struct ChatPreview: View {
    @Environment(Client.self) private var client
    let project: Project

    var body: some View {
        let chat = client.chat(project.id)
        VStack(alignment: .leading, spacing: 14) {
            HStack(spacing: 9) {
                MochiAvatar(project: project, size: 30)
                Text(project.name).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
            }
            ForEach(Array(chat.items.suffix(6).enumerated()), id: \.offset) { _, it in
                if case .message(_, _, let author, _, let text, _, _, _, _, _, _, _) = it, !text.isEmpty {
                    if author == "human" {
                        YouBubble(text: text)
                    } else {
                        Text(Prose.plain(text)).font(.scaled(size: 17)).foregroundStyle(Theme.text).lineLimit(4)
                    }
                }
            }
        }
        .padding(16)
        .frame(width: 360, alignment: .topLeading)
        .background(Theme.bg)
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
    /// A question off screen: the white capsule above the composer scrolls to it.
    var jump: (id: String, title: String)?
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
                if let jump {
                    Button {
                        withAnimation(.spring(duration: 0.4)) { proxy.scrollTo(jump.id, anchor: .center) }
                    } label: {
                        HStack(spacing: 8) {
                            RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.ink).frame(width: 9, height: 9)
                            Text(jump.title).font(.scaled(size: 16, weight: .semibold)).lineLimit(1)
                            Image(systemName: "arrow.down").font(.scaled(size: 14, weight: .semibold))
                        }
                        .foregroundStyle(Theme.ink)
                        .padding(.horizontal, 16)
                        .frame(height: 40)
                        .background(Capsule().fill(Theme.needsYou))
                    }
                    .buttonStyle(.plain)
                    .padding(.bottom, 12)
                    .transition(.opacity.combined(with: .scale(scale: 0.95)))
                    .accessibilityIdentifier("jump-to-question")
                } else if fresh {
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

/// Content fading out under a bottom bar: the bar's height plus 56 (design system, scroll edge effect).
struct BottomFade: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        content.overlay {
            if on {
                GeometryReader { g in
                    let h = g.safeAreaInsets.bottom + 56
                    VStack(spacing: 0) {
                        Spacer(minLength: 0)
                        LinearGradient(stops: [.init(color: Theme.bg.opacity(0), location: 0), .init(color: Theme.bg, location: min(1, 56 / h))],
                                       startPoint: .top, endPoint: .bottom)
                            .frame(height: h)
                    }
                    .ignoresSafeArea(edges: .bottom)
                }
                .allowsHitTesting(false)
                .accessibilityHidden(true)
            }
        }
    }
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
    init(last: String, jump: (id: String, title: String)? = nil, @ViewBuilder content: () -> Content) {
        self.last = last
        self.jump = jump
        self.content = content()
        header = { _ in EmptyView() }
    }
}

/// Project chat with the coordinator (design system v1.8): the status line, then prose with inline thread tags,
/// threads' posts under their connectors, question panels and file chips, then the one-row composer.
struct ChatScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var seen: Set<String> = []

    var body: some View {
        @Bindable var nav = nav
        let chat = client.chat(project)
        let p = model.project(project)
        let name = p?.name ?? ""
        let working = chat.threads.filter { $0.state == "working" }
        let needs = chat.threads.filter { ["needs_you", "paused", "failed"].contains($0.state) }
        let open = chat.items.compactMap { if case .question(_, _, let q) = $0, q.state == "open" { q } else { nil } }
        let jump = open.first { !seen.contains($0.id) }
        let outbox = client.outbox.pending(project)
        VStack(spacing: 0) {
            Loading(ready: chat.loaded || !outbox.isEmpty, failed: client.loadFailure("this chat", loaded: chat.loaded, model: model)) {
                if chat.items.isEmpty, outbox.isEmpty {
                    Color.clear.frame(maxWidth: .infinity, maxHeight: .infinity)
                } else {
                    FeedScroll(last: "\(chat.items.count):\(chat.items.last?.hashValue ?? 0):\(chat.working):\(outbox.map { "\($0.id)\($0.state)" })",
                               jump: jump.map { q in (id: "q:\(q.id)", title: q.from == "coordinator" || q.threadTitle.isEmpty ? "A question" : "\(q.threadTitle) asks") }) {
                        FeedView(items: chat.items, stream: Streams.chat(project), project: project, working: chat.working, workingSince: chat.workingSinceMs)
                        ForEach(outbox) { PendingBubble(item: $0, outbox: client.outbox) }
                    }
                    .environment(\.questionSeen, { id, on in
                        if on { seen.insert(id) } else { seen.remove(id) }
                    })
                    .region("chat-feed")
                }
            } skeleton: {
                ChatSkeleton()
            }
            .safeAreaBar(edge: .top, spacing: 0) {
                if nav.compact {
                    ChatStatusLine(working: working.count, needs: max(open.count, chat.threads.filter { $0.state == "needs_you" }.count))
                        .background {
                            VStack(spacing: 0) {
                                Theme.bg
                                LinearGradient(colors: [Theme.bg, Theme.bg.opacity(0)], startPoint: .top, endPoint: .bottom)
                                    .frame(height: 16)
                            }
                            .padding(.bottom, -16)
                            .ignoresSafeArea(edges: .top)
                            .allowsHitTesting(false)
                        }
                }
            }
            .safeAreaBar(edge: .bottom) {
                Composer(project: nav.compact ? project : nil, stream: Streams.chat(project)) { text, reply in
                    client.outbox.send(project: project, text: text, replyTo: reply)
                    model.haptic(.send)
                    return true
                }
            }
        }
        .holdHost(layer: "chat", project: project)
        .connectionCapsule(!nav.compact)
        .fileHost()
        .onChange(of: chat.working) { was, now in if was, !now { model.haptic(.turnDone) } }
        .onChange(of: chat.items.count) { _, _ in model.markRead(project) }
        .background(Theme.bg.ignoresSafeArea())
        .projectTabs(project, .chat, title: name)
        .inlineTitle()
        .toolbar {
            if nav.compact {
                ToolbarItem(placement: .principal) {
                    Button { nav.projectSettings = project } label: {
                        HStack(spacing: 9) {
                            if let p { MochiAvatar(project: p, size: CGFloat(30).kit) }
                            Text(name).font(.scaled(size: 17, weight: .semibold)).lineLimit(1)
                        }
                        .padding(EdgeInsets(top: 0, leading: 7, bottom: 0, trailing: 16))
                        .frame(height: 40)
                    }
                    .buttonStyle(.plain)
                    .glassEffect(.regular.interactive(), in: .capsule)
                    .accessibilityIdentifier("project-name-capsule")
                }
                .sharedBackgroundVisibility(.hidden)
                ToolbarItem(placement: .primaryAction) {
                    let dot = !open.isEmpty || chat.threads.contains { $0.state == "needs_you" }
                    Button { nav.threads(project) } label: {
                        Image(systemName: "checklist")
                            .font(.system(size: CGFloat(20).kit, weight: .regular))
                            .imageScale(.medium)
                            .foregroundStyle(Theme.text)
                            .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                            .overlay(alignment: .topTrailing) {
                                if dot {
                                    Circle().fill(Theme.needsYou).frame(width: 9, height: 9)
                                        .offset(x: -9, y: 8)
                                        .accessibilityIdentifier("needs-you-dot")
                                }
                            }
                            .contentShape(Circle())
                    }
                    .buttonStyle(.plain)
                    .glassEffect(nav.pane ? .regular.tint(Color.white.opacity(0.2)).interactive() : .regular.interactive(), in: .circle)
                    #if os(iOS)
                    .sensoryFeedback(.impact(weight: .light), trigger: nav.top(.overview(project))) { _, now in now }
                    #endif
                    .accessibilityLabel(dot ? "Threads, one asks" : "Threads")
                    .accessibilityIdentifier("open-threads")
                }
                .sharedBackgroundVisibility(.hidden)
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
            model.markRead(project)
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
        .connectionCapsule()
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
/// tries it stays at full strength with "Not sent · Retry" under it (tap to retry, long press to delete).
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
            if !item.text.isEmpty { YouBubble(text: item.text).opacity(waiting ? 0.5 : 1) }
            if failed {
                HStack(spacing: 6) {
                    MarkGlyph(mark: .failed)
                    Text("Not sent").foregroundStyle(Theme.danger)
                    Text("\u{00B7}").foregroundStyle(Theme.text3)
                    Text("Retry").fontWeight(.semibold).foregroundStyle(Theme.text)
                }
                .font(.scaled(size: 16))
            } else if waiting || uploading {
                Text(uploading ? "Sending" : "Sends when online")
                    .font(.scaled(size: 16))
                    .foregroundStyle(Theme.text3)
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

/// Under the chat title (design system 22): "● 1 working · ■ 1 needs you", "Offline · ■ 1 needs you" while the
/// connection is down (component 39), or "✓ All quiet". The row is always kept, so the chat never moves when the first
/// thread starts. The content scrolls under it with the soft edge.
struct ChatStatusLine: View {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    let working: Int
    let needs: Int
    @State private var now = Date()

    var body: some View {
        let k = ConnectionCapsule.kind(client: client, model: model, now: now)
        let down = k == .offline || k == .unreachable
        HStack(spacing: 6) {
            if down {
                Image(systemName: "wifi.slash").font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                Text("Offline").foregroundStyle(Theme.text2)
                if needs > 0 { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            } else if working == 0, needs == 0 {
                Image(systemName: "checkmark").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text2)
                Text("All quiet").foregroundStyle(Theme.text2)
            }
            if working > 0, !down {
                Circle().fill(Theme.text).frame(width: 7, height: 7)
                Text("\(working) working").contentTransition(.numericText()).foregroundStyle(Theme.text2)
            }
            if working > 0, needs > 0, !down { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            if needs > 0 {
                RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.needsYou).frame(width: 9, height: 9)
                Text("\(needs) needs you").contentTransition(.numericText()).foregroundStyle(Theme.text)
            }
        }
        .font(.scaled(size: 16))
        .monospacedDigit()
        .frame(maxWidth: .infinity)
        .frame(height: CGFloat(24).kit)
        .animation(.snappy(duration: 0.2), value: working)
        .animation(.snappy(duration: 0.2), value: needs)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("chat-status")
        .task(id: client.downSince) {
            while !Task.isCancelled, client.downSince != nil {
                now = Date()
                try? await Task.sleep(for: .seconds(5))
            }
        }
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

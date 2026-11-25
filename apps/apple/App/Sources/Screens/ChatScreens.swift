import ClientKit
import CoreFFI
import SwiftUI

/// iPhone home: one card per project with a strip of its working threads.
struct ProjectsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        ScrollView {
            LazyVStack(spacing: Theme.S.cardGap) {
                ForEach(model.projects, id: \.id) { p in
                    card(p)
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 120)
            .region("projects")
        }
        .screen()
        .navigationTitle("Projects")
        .largeTitle()
        .toolbar {
            ToolbarItem(placement: .navigation) {
                Button { nav.open(.settings) } label: { Image(systemName: "person") }
                    .accessibilityLabel("Settings")
                    .accessibilityIdentifier("open-settings")
            }
            ToolbarItem(placement: .primaryAction) {
                Button { nav.newProject = true } label: { Image(systemName: "plus") }
                    .accessibilityLabel("New Project")
                    .accessibilityIdentifier("new-project-phone")
            }
        }
        .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.chat($0.id) }) }
    }

    private func card(_ p: Project) -> some View {
        let ts = client.threads(p.id)
        let live = ts.filter { $0.state == "working" }
        let needs = ts.filter { $0.state == "needs_you" }.count
        let doneToday = ts.filter { $0.state == "done" && Fmt.nowMs() - $0.updatedMs < 86_400_000 }.count
        var parts: [String] = []
        if !live.isEmpty { parts.append("\(live.count) working") }
        if needs > 0 { parts.append("\(needs) needs you") }
        let status = parts.isEmpty ? (doneToday > 0 ? "\(doneToday) done today" : "Idle") : parts.joined(separator: " · ")
        return Button {
            nav.open(.chat(p.id))
        } label: {
            VStack(alignment: .leading, spacing: 12) {
                HStack {
                    Text(p.name).font(.system(size: 20, weight: .semibold)).tracking(-0.4).lineLimit(1)
                    Spacer()
                    if needs > 0 { Badge(count: needs) }
                }
                HStack(spacing: 6) {
                    ForEach(0..<3, id: \.self) { i in
                        Group {
                            if i < live.count {
                                ThreadFace(thread: live[i])
                            } else {
                                Color.clear
                            }
                        }
                        .frame(maxWidth: .infinity)
                        .aspectRatio(16 / 10, contentMode: .fit)
                        .background(RoundedRectangle(cornerRadius: Theme.R.face, style: .continuous).fill(Theme.bg3))
                        .clipShape(RoundedRectangle(cornerRadius: Theme.R.face, style: .continuous))
                    }
                }
                Text(status).font(Theme.F.sub).foregroundStyle(Theme.text2)
            }
            .padding(16)
            .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(Theme.bg2))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("project-card")
    }
}

/// A feed that keeps to the bottom while you're at the bottom.
struct FeedScroll<Content: View, Top: View>: View {
    let last: String
    @ViewBuilder var content: Content
    @ViewBuilder var top: (ScrollViewProxy) -> Top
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
                .padding(.top, 8)
                .frame(maxWidth: Theme.mac ? 720 : .infinity)
                .frame(maxWidth: .infinity)
            }
            .screen()
            .defaultScrollAnchor(.bottom)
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
            .overlay(alignment: .top) { top(proxy).padding(.top, 8) }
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

extension FeedScroll where Top == EmptyView {
    init(last: String, @ViewBuilder content: () -> Content) {
        self.last = last
        self.content = content()
        top = { _ in EmptyView() }
    }
}

/// Project chat with the coordinator; the inspector shows threads that work or need you.
struct ChatScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        let chat = client.chat(project)
        let name = model.project(project)?.name ?? ""
        VStack(spacing: 0) {
            if chat.loaded, chat.items.isEmpty {
                Color.clear.frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                FeedScroll(last: "\(chat.items.count):\(chat.items.last?.hashValue ?? 0)") {
                    FeedView(items: chat.items, stream: Streams.chat(project), project: project)
                }
                .region("chat-feed")
            }
            Composer { text in
                await model.run(.chatSend(.with {
                    $0.project = project
                    $0.text = text
                })) != nil
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        .projectTabs(project, .chat, title: name)
        .inlineTitle()
        .toolbar {
            if nav.compact {
                ToolbarItemGroup(placement: .primaryAction) {
                    Button { nav.open(.threads(project)) } label: { Image(systemName: "square.grid.2x2") }
                        .accessibilityLabel("Threads")
                        .accessibilityIdentifier("open-threads")
                    Menu {
                        Button("Schedules") { nav.open(.schedules(project)) }
                        Button("Library") { nav.open(.library(project)) }
                    } label: { Image(systemName: "ellipsis") }
                        .accessibilityLabel("More")
                }
            } else {
                ToolbarItem(placement: .primaryAction) {
                    Button { nav.inspector.toggle() } label: { Image(systemName: "sidebar.trailing") }
                        .accessibilityLabel(nav.inspector ? "Hide Threads" : "Show Threads")
                        .accessibilityIdentifier("toggle-inspector")
                }
            }
        }
        .task(id: project) {
            nav.lastProject = project
            await client.watching([Streams.chat(project)])
        }
    }
}

/// Mac and iPad: the chat's working and needs-you threads beside it. `SplitRoot` hangs it on the detail stack, not on
/// the chat itself: an inspector on the stack's root view hides that view's title and toolbar on iPad.
struct ChatInspector: View {
    @Environment(Client.self) private var client
    let project: String

    var body: some View {
        let chat = client.chat(project)
        let working = chat.threads.filter { $0.state == "working" }
        let needs = chat.threads.filter { ["needs_you", "paused", "failed"].contains($0.state) }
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

    private func grid(_ ts: [ThreadVm]) -> some View {
        LazyVGrid(columns: [GridItem(.flexible(), spacing: 10), GridItem(.flexible())], spacing: 10) {
            ForEach(ts) { ThreadCard(thread: $0) }
        }
    }
}

enum ThreadFilter: String, CaseIterable, CustomStringConvertible {
    case all = "All", working = "Working", done = "Done"
    var description: String { rawValue }
}

/// A project's threads as cards, filtered All / Working / Done.
struct ThreadsScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var filter = ThreadFilter.all
    @State private var query = ""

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
        ScrollView {
            LazyVGrid(columns: [GridItem(.adaptive(minimum: Theme.mac ? 220 : 150), spacing: Theme.mac ? 18 : 12)],
                      spacing: Theme.mac ? 18 : 12) {
                ForEach(list) { ThreadCard(thread: $0) }
            }
            .padding(.horizontal, Theme.mac ? 24 : Theme.S.edge)
            .padding(.vertical, 8)
            .region("threads-grid")
        }
        .screen()
        .projectTabs(project, .threads, title: "Threads")
        .searchable(text: $query)
        .filterBar(ThreadFilter.allCases, $filter)
        .toolbar {
            if nav.compact {
                ToolbarItem(placement: .primaryAction) {
                    Button("Schedules") { nav.open(.schedules(project)) }
                }
            }
        }
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }
}

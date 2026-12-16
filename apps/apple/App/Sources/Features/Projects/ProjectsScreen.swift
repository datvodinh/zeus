import ClientKit
import CoreFFI
import DesignSystem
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
                    ArchivedRow()
                        .listRowInsets(EdgeInsets())
                        .listRowSeparator(.hidden)
                        .listRowBackground(Color.clear)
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
        .searchable(
            text: $nav.query,
            tokens: Binding(
                get: { nav.searchProject.map { [SearchToken(id: $0)] } ?? [] },
                set: { nav.searchProject = $0.first?.id }),
            isPresented: $nav.searching, placement: Self.searchPlacement, prompt: "Search"
        ) { t in
            Text(model.project(t.id)?.name ?? "")
        }
        .onChange(of: nav.searching) { _, on in if !on { nav.searchProject = nil } }
        .onChange(of: model.projects.map(\.id)) { _, _ in if !touching { settle() } }
        .onAppear(perform: settle)
        .fileHost()
        .toolbar {
            ToolbarItem(placement: .navigation) {
                Button {
                    nav.account = true
                } label: {
                    Text(String((model.authState?.name ?? "").trimmingCharacters(in: .whitespaces).prefix(1)).uppercased())
                        .font(.scaled(size: 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                }
                .accessibilityLabel("Account")
                .accessibilityIdentifier("open-account")
            }
            ToolbarItem(placement: .primaryAction) {
                Button {
                    nav.newProject = true
                } label: {
                    Image(systemName: "plus")
                }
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
        Button {
            nav.open(.chat(p.id))
        } label: {
            ProjectRowView(project: p)
        }
        .buttonStyle(.plain)
        .modifier(ZoomSource(id: p.id, ns: zoom))
        .listRowInsets(EdgeInsets())
        .listRowSeparator(.hidden)
        .listRowBackground(Color.clear)
        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
            Button {
                flag(p, archived: true)
            } label: {
                Label("Archive", systemImage: "archivebox")
            }
            .tint(Theme.bg4)
            .accessibilityIdentifier("archive-project")
            Button {
                flag(p, muted: !p.muted)
            } label: {
                Label(p.muted ? "Unmute" : "Mute", systemImage: p.muted ? "bell" : "bell.slash")
            }
            .tint(Theme.bg4)
            .accessibilityIdentifier("mute-project")
            Button {
                flag(p, pinned: !p.pinned)
            } label: {
                Label(p.pinned ? "Unpin" : "Pin", systemImage: p.pinned ? "pin.slash" : "pin")
            }
            .tint(Theme.bg4)
            .accessibilityIdentifier("pin-project")
        }
        .contextMenu {
            Button {
                flag(p, pinned: !p.pinned)
            } label: {
                Label(p.pinned ? "Unpin" : "Pin", systemImage: p.pinned ? "pin.slash" : "pin")
            }
            .accessibilityIdentifier("hold-pin-project")
            Button {
                flag(p, muted: !p.muted)
            } label: {
                Label(p.muted ? "Unmute" : "Mute", systemImage: p.muted ? "bell" : "bell.slash")
            }
            .accessibilityIdentifier("hold-mute-project")
            Button {
                flag(p, archived: true)
            } label: {
                Label("Archive", systemImage: "archivebox")
            }
            .accessibilityIdentifier("hold-archive-project")
        } preview: {
            // The preview is drawn outside this screen and does not get its environment: hand it what it reads.
            ChatPreview(project: p)
                .environment(client)
                .environment(model)
                .environment(nav)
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
                if case .message(_, _, let author, _, let text, _, _, _, _, _, _, _, _) = it, !text.isEmpty {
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
        .accessibilityIdentifier("project-preview")
    }
}

/// First run: the Projects scene, one line, one tinted button.
struct FirstRun: View {
    let action: () -> Void

    var body: some View {
        StateView(
            scene: .projects, title: "Start your first project", button: "New Project",
            buttonID: "new-project-zero"
        ) { action() }
        .region("first-run")
    }
}

import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct ProjectsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @AppStorage("gettingStarted") private var started = ""
    @State private var touching = false
    @State private var shown: [String] = []

    var body: some View {
        Loading(ready: model.projectsLoaded, failed: model.projectsFailure) {
            if model.projects.isEmpty { empty } else { rows }
        } skeleton: {
            ProjectBones()
        }
        .screen()
        .tabPage("Projects")
        .toolbar {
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
        .onChange(of: model.projects.map(\.id)) { _, _ in if !touching { settle() } }
        .onAppear(perform: settle)
        .task(id: model.projects.map(\.id)) { await client.watching(streams) }
    }

    private var streams: [String] { model.projects.map { Streams.chat($0.id) } }

    private var empty: some View {
        ZStack {
            if started.isEmpty {
                ScrollView {
                    VStack(spacing: 0) {
                        hello(.bare).padding(.top, 40).padding(.bottom, 48)
                        GettingStarted()
                        ArchivedEntry()
                    }
                    .frame(maxWidth: .infinity)
                }
                .transition(.opacity)
            } else {
                VStack(spacing: 0) {
                    hello(.rest)
                    ArchivedEntry()
                }
                .transition(.opacity)
            }
        }
        .animation(.settle, value: started.isEmpty)
        .region("first-run")
    }

    private func hello(_ place: NothingPlace) -> some View {
        Nothing("Start your first project", mood: .hello, item: "bulb", size: 220, place: place) {
            Button("New Project") { nav.newProject = true }
                .buttonStyle(.main)
                .accessibilityIdentifier("new-project-zero")
        }
    }

    private var rows: some View {
        List {
            GettingStarted().modifier(BareRow())
            ForEach(ordered, id: \.id) { row($0) }
            ArchivedEntry().modifier(BareRow())
        }
        .listStyle(.plain)
        .environment(\.defaultMinListRowHeight, 0)
        .contentMargins(.bottom, 40, for: .scrollContent)
        .simultaneousGesture(DragGesture(minimumDistance: 0).onChanged { _ in touching = true }.onEnded { _ in touching = false })
        .onScrollPhaseChange { _, phase in if phase == .idle { settle() } }
        .refreshable {
            await model.loadProjects()
            await client.refresh(streams)
        }
        .region("projects")
    }

    private var ordered: [Project] {
        guard !shown.isEmpty else { return model.projects }
        let byID = Dictionary(model.projects.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        return model.projects.filter { !shown.contains($0.id) } + shown.compactMap { byID[$0] }
    }

    private func settle() {
        withAnimation(.settle) { shown = model.projects.map(\.id) }
    }

    private func row(_ p: Project) -> some View {
        Button {
            nav.open(.chat(p.id), from: "project:\(p.id)")
        } label: {
            ProjectRow(project: p)
        }
        .buttonStyle(.row)
        .zooms(from: "project:\(p.id)")
        .accessibilityIdentifier("project-row")
        .modifier(BareRow())
        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
            Button("Archive") { model.archive(p) }.tint(Theme.bg4).accessibilityIdentifier("archive-project")
            Button(p.muted ? "Unmute" : "Mute") { Task { await model.setFlags(p.id, muted: !p.muted) } }
                .tint(Theme.bg4)
                .accessibilityIdentifier("mute-project")
            Button(p.pinned ? "Unpin" : "Pin") { Task { await model.setFlags(p.id, pinned: !p.pinned) } }
                .tint(Theme.bg4)
                .accessibilityIdentifier("pin-project")
        }
        .contextMenu {
            ProjectMenu(model: model, nav: nav, project: p)
        } preview: {
            ProjectPeek(project: p).environment(client).environment(model).environment(nav)
        }
    }
}

struct BareRow: ViewModifier {
    func body(content: Content) -> some View {
        content
            .listRowInsets(EdgeInsets())
            .listRowSeparator(.hidden)
            .listRowBackground(Color.clear)
    }
}

extension AppModel {
    var projectsFailure: LoadFailure? {
        guard !projectsLoaded, projectsError != nil else { return nil }
        let retry: @MainActor () async -> Void = { await self.retryProjects() }
        return Connectivity.shared.pathOK
            ? LoadFailure(title: "Couldn\u{2019}t load your projects", retry: retry, place: .rest)
            : LoadFailure(title: "You\u{2019}re offline", retry: retry, offline: true, place: .rest)
    }
}

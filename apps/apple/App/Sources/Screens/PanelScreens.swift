import ClientKit
import Components
import CoreFFI
import SwiftUI

/// iPhone: a project's panel, a sheet from the chat's top-right button. One list: live screens, the threads, then
/// Files (its own folders and viewer) and Settings, pushed inside the sheet.
struct ProjectPanel: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let project: String

    var body: some View {
        @Bindable var nav = nav
        NavigationStack(path: $nav.panelPath) {
            PanelThreads(project: project)
                .navigationTitle(model.project(project)?.name ?? "")
                .inlineTitle()
                .toolbar {
                    ToolbarItem(placement: .confirmationAction) {
                        Button { dismiss() } label: { Image(systemName: "xmark") }
                            .accessibilityLabel("Close")
                            .accessibilityIdentifier("panel-done")
                    }
                }
                .navigationDestination(for: PanelPage.self) { page in
                    switch page {
                    case .files:
                        FilesScreen(project: project) { nav.panelPath.append(.folder($0)) }
                    case .folder(let path):
                        FilesScreen(project: project, path: path) { nav.panelPath.append(.folder($0)) }
                    case .settings:
                        ProjectSettings(project: project).navigationTitle("Settings").inlineTitle()
                    }
                }
                .navigationDestination(for: Route.self) { RouteView(route: $0) }
        }
        .fileHost()
        .environment(\.inSheet, true)
        .environment(\.groupFill, Theme.bg3)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(Theme.R.sheet)
        .region("project-panel")
    }
}

/// The panel's list (design system, project panel): live screens as tiles, then every thread as a grouped row, then
/// Files and Settings.
struct PanelThreads: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    private static let order = ["needs_you": 0, "working": 1, "paused": 1, "failed": 1, "review_ready": 2, "done": 2]

    var body: some View {
        let chat = client.chat(project)
        let ts = client.threads(project).sorted {
            let a = Self.order[$0.state] ?? 3, b = Self.order[$1.state] ?? 3
            return a == b ? $0.updatedMs > $1.updatedMs : a < b
        }
        let live = ts.filter { $0.state != "done" && client.thread($0.id).screen?.live == true }
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            Page(spacing: 22) {
                if !live.isEmpty {
                    VStack(alignment: .leading, spacing: 0) {
                        Header(text: "Live")
                        LazyVGrid(columns: [GridItem(.flexible(), spacing: 12), GridItem(.flexible())], alignment: .leading, spacing: 20) {
                            ForEach(live, id: \.id) { t in LiveTile(thread: t) }
                        }
                    }
                    .region("panel-live")
                }
                if ts.isEmpty {
                    StateView(scene: .threads, title: "No threads yet").frame(height: 380)
                } else {
                    Group2(head: "Threads") {
                        ForEach(Array(ts.enumerated()), id: \.element.id) { i, t in
                            if i > 0 { Sep() }
                            ThreadRow(thread: t)
                        }
                    }
                }
                Group2 {
                    Cell("Files", sub: "", action: { nav.panelPath.append(.files) }) { FilesCount(project: project) }
                        .accessibilityIdentifier("panel-files")
                    Sep()
                    Cell("Settings", sub: settingsLine, action: { nav.panelPath.append(.settings) })
                        .accessibilityIdentifier("panel-settings")
                }
            }
            .region("threads-grid")
            .refreshable { await client.refresh([Streams.chat(project)]) }
        } skeleton: {
            CellsSkeleton(groups: [3, 2])
        }
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    private var settingsLine: String {
        guard let p = model.project(project) else { return "" }
        let env = Fmt.env(p.env.isEmpty ? "dev" : p.env)
        return p.instructions.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? env : "\(env) \u{00B7} Instructions set"
    }
}

/// A running screen in the panel: the picture at 16:10 (radius 14), the thread's name and its status under it.
struct LiveTile: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm

    var body: some View {
        Button { nav.open(.thread(thread.id)) } label: {
            VStack(alignment: .leading, spacing: 1) {
                ThreadFace(thread: thread, radius: 14)
                    .aspectRatio(16 / 10, contentMode: .fit)
                    .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                    .padding(.bottom, 7)
                Text(thread.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    .padding(.horizontal, 2)
                StatusLine(thread: thread).padding(.horizontal, 2)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("live-tile")
    }
}

/// A thread as a grouped row: its name, then its status. A thread that needs you says so in text color.
struct ThreadRow: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm

    var body: some View {
        let needs = thread.state == "needs_you"
        Button { nav.open(.thread(thread.id)) } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(thread.title).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                    StatusWords(thread.mark, needs ? "Needs you" : thread.stateLine, strong: needs)
                }
                Spacer(minLength: 6)
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
            }
            .padding(.horizontal, Theme.S.cell)
            .padding(.vertical, 10)
            .frame(minHeight: 60)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("thread-card")
    }
}

/// The panel's Settings: the project's name, instructions, environment and which threads can see each other.
struct ProjectSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @State private var name = ""
    @State private var instructions = ""
    @State private var env = "dev"
    @State private var visibility = "env"
    @State private var look = ""
    @State private var tone = "1"
    @State private var busy = false
    @State private var error = ""

    var body: some View {
        let p = model.project(project)
        let dirty = p.map { $0.name != name || $0.instructions != instructions || $0.env != env || $0.sessionVisibility != visibility
            || ProjectLook.avatar(id: $0.id, avatar: $0.avatar).look != look || ProjectLook.avatar(id: $0.id, avatar: $0.avatar).tone != tone } ?? false
        Page(spacing: 22) {
            Group2(head: "Name") {
                TextField("Name", text: $name)
                    .font(Theme.F.body)
                    .padding(.horizontal, Theme.S.cell)
                    .frame(minHeight: Theme.S.cellHeight)
                    .accessibilityIdentifier("project-name")
            }
            Group2(head: "Instructions") {
                TextField("How the coordinator should work here", text: $instructions, axis: .vertical)
                    .font(Theme.F.body)
                    .lineLimit(3...10)
                    .padding(.horizontal, Theme.S.cell)
                    .padding(.vertical, 14)
                    .accessibilityIdentifier("project-instructions")
            }
            Group2 {
                PickCell(label: "Environment", selection: $env, options: [("dev", "Dev"), ("staging", "Staging"), ("prod", "Production")],
                         id: "project-env")
                Sep()
                PickCell(label: "Threads See", selection: $visibility,
                         options: [("tree", "Own thread tree"), ("env", "Same environment"), ("project", "Whole project")])
                if let p, !p.repos.isEmpty {
                    Sep()
                    Cell("Repositories", value: p.repos.joined(separator: ", "))
                }
            }
            Group2(head: "Mascot") {
                MascotPicker(look: $look, tone: $tone)
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 4) }
            Button("Save") { Task { await save() } }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(!dirty || busy || name.trimmingCharacters(in: .whitespaces).isEmpty)
                .accessibilityIdentifier("project-save")
        }
        .region("project-settings")
        .onAppear(perform: fill)
        .onChange(of: p?.name) { _, _ in if !busy { fill() } }
    }

    private func fill() {
        guard let p = model.project(project) else { return }
        name = p.name
        instructions = p.instructions
        env = p.env.isEmpty ? "dev" : p.env
        visibility = p.sessionVisibility.isEmpty ? "env" : p.sessionVisibility
        let a = ProjectLook.avatar(id: p.id, avatar: p.avatar)
        look = a.look
        tone = a.tone
    }

    private func save() async {
        guard let p = model.project(project) else { return }
        busy = true
        error = ""
        defer { busy = false }
        do {
            _ = try await client.call(.projectUpdate(.with {
                $0.id = p.id
                $0.name = name.trimmingCharacters(in: .whitespaces)
                $0.instructions = instructions
                $0.repos = p.repos
                $0.machines = p.machines
                $0.env = env
                $0.sessionVisibility = visibility
                $0.icon = p.icon
                $0.color = p.color
                $0.avatar = "\(look)-\(tone)"
            }), { if case .project(let x) = $0 { x } else { nil } })
            await model.loadProjects()
            model.show("Saved")
        } catch {
            self.error = error.localizedDescription
        }
    }
}

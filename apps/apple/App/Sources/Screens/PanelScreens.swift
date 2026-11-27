import ClientKit
import Components
import CoreFFI
import SwiftUI

/// iPhone: a project's panel, a sheet from the chat's top-right button. One list: Files (its own folders and viewer)
/// and Settings, pushed inside the sheet, then the threads grouped Needs you, Working, Scheduled and Done.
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

/// The panel's list: Files and Settings rows, then what needs you as one white block, then Working, Scheduled and
/// Done as grouped rows, each with its live thumbnail.
struct PanelThreads: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    var body: some View {
        let chat = client.chat(project)
        let ts = client.threads(project).sorted { $0.updatedMs > $1.updatedMs }
        let needs = ts.filter { $0.state == "needs_you" }
        let working = ts.filter { $0.state == "working" || $0.state == "paused" || $0.state == "failed" }
        let scheduled = ts.filter { !$0.scheduleLabel.isEmpty && ($0.state == "done" || $0.state == "review_ready") }
        let done = ts.filter { $0.scheduleLabel.isEmpty && ($0.state == "done" || $0.state == "review_ready") }
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            Page(spacing: 22) {
                Group2 {
                    Cell("Files", sub: "", action: { nav.panelPath.append(.files) }) { FilesCount(project: project) }
                        .accessibilityIdentifier("panel-files")
                    Sep()
                    Cell("Settings", sub: settingsLine, action: { nav.panelPath.append(.settings) })
                        .accessibilityIdentifier("panel-settings")
                }
                if ts.isEmpty {
                    StateView(scene: .threads, title: "No threads yet").frame(height: 380)
                } else {
                    if !needs.isEmpty {
                        VStack(alignment: .leading, spacing: 0) {
                            Header(text: "Needs you")
                            VStack(spacing: 0) {
                                ForEach(Array(needs.enumerated()), id: \.element.id) { i, t in
                                    if i > 0 { Rectangle().fill(Theme.ink.opacity(0.1)).frame(height: 0.5).padding(.leading, 16) }
                                    ThreadRow(thread: t, ink: true)
                                }
                            }
                            .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.needsYou))
                        }
                    }
                    group("Working", working)
                    group("Scheduled", scheduled)
                    group("Done", done)
                }
            }
            .region("threads-grid")
            .refreshable { await client.refresh([Streams.chat(project)]) }
        } skeleton: {
            CellsSkeleton(groups: [2, 3])
        }
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    private var settingsLine: String {
        guard let p = model.project(project) else { return "" }
        let env = Fmt.env(p.env.isEmpty ? "dev" : p.env)
        return p.instructions.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? env : "\(env) \u{00B7} Instructions set"
    }

    @ViewBuilder
    private func group(_ head: String, _ list: [ThreadVm]) -> some View {
        if !list.isEmpty {
            Group2(head: head) {
                ForEach(Array(list.enumerated()), id: \.element.id) { i, t in
                    if i > 0 { Sep() }
                    ThreadRow(thread: t)
                }
            }
        }
    }
}

/// A thread as a row: a 64 × 40 thumbnail, then the name and its status. Inside the white block it reads in ink.
struct ThreadRow: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    let thread: ThreadVm
    var ink = false

    var body: some View {
        Button {
            if ink, let a = needsApproval { nav.open(.approval(a)) } else { nav.open(.thread(thread.id)) }
        } label: {
            HStack(spacing: 12) {
                CoverImage(thread: thread, seed: thread.id, radius: 10)
                    .frame(width: 64, height: 40)
                VStack(alignment: .leading, spacing: 2) {
                    Text(thread.title).font(Theme.F.name).foregroundStyle(ink ? Theme.ink : Theme.text).lineLimit(1)
                    StatusWords(thread.mark, thread.stateLine, ink: ink)
                }
                Spacer(minLength: 6)
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold))
                    .foregroundStyle(ink ? Theme.ink.opacity(0.3) : Theme.text3)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 10)
            .frame(minHeight: 60)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("thread-card")
    }

    private var needsApproval: String? {
        client.inbox().pending.first { $0.thread == thread.id }?.id ?? (thread.signIn.isEmpty ? nil : thread.signIn)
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

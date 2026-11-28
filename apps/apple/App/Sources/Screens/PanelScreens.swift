import ClientKit
import Components
import CoreFFI
import SwiftUI

/// iPhone: a project's panel (design system 43), a tall sheet from the chat's threads button with three native tabs:
/// Threads, Files and Schedules. Project settings push inside it from the chat's title capsule.
struct ProjectPanel: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let project: String
    @State private var tab = PanelTab.threads

    var body: some View {
        @Bindable var nav = nav
        NavigationStack(path: $nav.panelPath) {
            VStack(spacing: 0) {
                HStack(spacing: 10) {
                    Picker("Show", selection: $tab) {
                        ForEach(PanelTab.allCases, id: \.self) { Text($0.rawValue).tag($0) }
                    }
                    .pickerStyle(.segmented)
                    .accessibilityIdentifier("panel-tabs")
                    RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                        .accessibilityLabel("Close")
                        .accessibilityIdentifier("panel-done")
                }
                .padding(.horizontal, 16)
                .padding(.top, 6)
                ZStack {
                    PanelThreads(project: project).opacity(tab == .threads ? 1 : 0).allowsHitTesting(tab == .threads)
                    PanelFiles(project: project).opacity(tab == .files ? 1 : 0).allowsHitTesting(tab == .files)
                    PanelSchedules(project: project).opacity(tab == .schedules ? 1 : 0).allowsHitTesting(tab == .schedules)
                }
                .animation(.easeOut(duration: 0.2), value: tab)
            }
            #if os(iOS)
            .toolbar(.hidden, for: .navigationBar)
            #endif
            .navigationDestination(for: PanelPage.self) { page in
                switch page {
                case .files:
                    FilesScreen(project: project) { nav.panelPath.append(.folder($0)) }
                case .folder(let path):
                    FilesScreen(project: project, path: path) { nav.panelPath.append(.folder($0)) }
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

enum PanelTab: String, CaseIterable {
    case threads = "Threads", files = "Files", schedules = "Schedules"
}

/// A group of rows on a well (fill white 7%, radius 22).
struct Well<Content: View>: View {
    var padding = EdgeInsets()
    @ViewBuilder var content: Content

    var body: some View {
        VStack(spacing: 0) { content }
            .padding(padding)
            .frame(maxWidth: .infinity)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Color.white.opacity(0.07)))
    }
}

/// A 72 pt panel row: a 14 pt glyph column, the title and a subtitle, then what sits on the right.
struct PanelRow<Lead: View, Right: View>: View {
    let title: String
    var titleWeight = Font.Weight.regular
    var titleColor = Theme.text2
    let sub: String
    var subColor = Theme.text2
    var id = "panel-row"
    let action: () -> Void
    @ViewBuilder let lead: Lead
    @ViewBuilder let right: Right

    var body: some View {
        Button(action: action) {
            HStack(spacing: 12) {
                lead
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.scaled(size: 19, weight: titleWeight)).foregroundStyle(titleColor).lineLimit(1)
                    if !sub.isEmpty {
                        Theme.timed(sub, 16).font(.scaled(size: 16)).foregroundStyle(subColor).lineLimit(1)
                    }
                }
                Spacer(minLength: 6)
                right
            }
            .padding(.leading, 16)
            .padding(.trailing, 12)
            .frame(height: 72)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(id)
    }
}

/// Threads tab: each asking thread in its own group, then what works with its live thumbnail, then what is done.
struct PanelThreads: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var moreDone = false

    var body: some View {
        let chat = client.chat(project)
        let ts = client.threads(project).sorted { $0.updatedMs > $1.updatedMs }
        let questions = chat.items.compactMap { if case .question(_, _, let q) = $0, q.state == "open" { q } else { nil } }
        let asking = ts.filter { t in t.state == "needs_you" || questions.contains { $0.thread == t.id } }
        let done = ts.filter { ["done", "review_ready"].contains($0.state) && !asking.contains($0) }
        let working = ts.filter { !asking.contains($0) && !done.contains($0) }
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            if ts.isEmpty {
                StateView(scene: .threads, title: "No threads yet").frame(maxHeight: .infinity)
            } else {
                ScrollView {
                    VStack(spacing: 12) {
                        ForEach(asking) { t in
                            let q = questions.first { $0.thread == t.id }
                            Well {
                                PanelRow(title: t.title, titleWeight: .semibold, titleColor: Theme.text,
                                         sub: q?.items.first?.prompt ?? t.stateLine, subColor: Theme.text,
                                         id: "panel-asking", action: { nav.open(.thread(t.id)) }) {
                                    MarkGlyph(mark: .needsYou)
                                } right: {
                                    Text("now").font(.scaled(size: 15)).foregroundStyle(Theme.text3)
                                }
                            }
                        }
                        if !working.isEmpty {
                            Well {
                                ForEach(Array(working.enumerated()), id: \.element.id) { i, t in
                                    if i > 0 { Sep() }
                                    PanelRow(title: t.title, titleColor: Theme.text, sub: ThreadWords.sub(t), id: "panel-working",
                                             action: { nav.open(.thread(t.id)) }) {
                                        MarkGlyph(mark: t.state == "working" ? .running : t.mark)
                                    } right: {
                                        thumb(t)
                                    }
                                }
                            }
                        }
                        if !done.isEmpty {
                            Well {
                                let shown = moreDone || done.count <= 3 ? done : Array(done.prefix(3))
                                ForEach(Array(shown.enumerated()), id: \.element.id) { i, t in
                                    if i > 0 { Sep() }
                                    PanelRow(title: t.title, titleColor: Theme.text, sub: t.latest.isEmpty ? t.stateLine : t.latest,
                                             id: "panel-done-thread", action: { nav.open(.thread(t.id)) }) {
                                        MarkGlyph(mark: .done)
                                    } right: {
                                        Text(verbatim: Fmt.clock(t.updatedMs)).font(Theme.mono(14)).foregroundStyle(Theme.text3)
                                    }
                                }
                                if done.count > 3, !moreDone {
                                    Sep()
                                    Button { withAnimation(.easeOut(duration: 0.2)) { moreDone = true } } label: {
                                        Text("\(done.count - 3) more \u{203A}").font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                                            .frame(maxWidth: .infinity, alignment: .leading)
                                            .padding(.horizontal, 16)
                                            .frame(height: 56)
                                            .contentShape(Rectangle())
                                    }
                                    .buttonStyle(.plain)
                                    .accessibilityIdentifier("panel-more-done")
                                }
                            }
                        }
                    }
                    .padding(.horizontal, 16)
                    .padding(.top, 14)
                    .padding(.bottom, 24)
                }
                .refreshable { await client.refresh([Streams.chat(project)]) }
            }
        } skeleton: {
            CellsSkeleton(groups: [3, 2])
        }
        .region("threads-grid")
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    /// The thread's latest screen, 64 × 40, or a plain block before its first frame.
    @ViewBuilder
    private func thumb(_ t: ThreadVm) -> some View {
        if client.thread(t.id).screen != nil {
            ThreadFace(thread: t, radius: 10)
                .frame(width: 64, height: 40)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                .allowsHitTesting(false)
        } else {
            RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.bg3).frame(width: 64, height: 40)
        }
    }
}

/// Files tab: every file of the project, newest first, under a label per day, each with the thread it came from.
struct PanelFiles: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openFile) private var openFile
    let project: String
    @State private var files: [Protocol_V1_FileEntry] = []
    @State private var loaded = false

    var body: some View {
        Group {
            if loaded, files.isEmpty {
                StateView(scene: .files, title: "No files yet").frame(maxHeight: .infinity).region("files-empty")
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 12) {
                        if !files.isEmpty {
                            Well {
                                ForEach(Array(files.enumerated()), id: \.element.path) { i, f in
                                    if i > 0 { Sep() }
                                    PanelRow(title: f.name, titleColor: Theme.text, sub: f.by.threadTitle, id: "panel-file",
                                             action: { openFile?(FileOpen(project: project, path: f.path, entry: f)) }) {
                                        Image(systemName: FileWords.icon(f)).font(.scaled(size: 20)).foregroundStyle(Theme.text2)
                                            .frame(width: 44, height: 44)
                                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Color.white.opacity(0.08)))
                                    } right: {
                                        Text(verbatim: Fmt.clock(f.modifiedMs)).font(Theme.mono(14)).foregroundStyle(Theme.text3)
                                    }
                                }
                            }
                        }
                        Well {
                            Button { nav.panelPath.append(.files) } label: {
                                HStack {
                                    Text("Folders").font(.scaled(size: 19))
                                    Spacer()
                                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                                }
                                .padding(.horizontal, 16)
                                .frame(height: 56)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("panel-folders")
                        }
                    }
                    .padding(.horizontal, 16)
                    .padding(.top, 14)
                    .padding(.bottom, 24)
                }
            }
        }
        .region("panel-files")
        .task(id: client.rev("files:\(project)")) { await load() }
        .task(id: project) { await client.watching(["files:\(project)"]) }
    }

    private func load() async {
        var q = Protocol_V1_FilesList()
        q.project = project
        q.recursive = true
        q.order = "modified_desc"
        q.limit = 100
        if let got = try? await client.call(.filesList(q), { if case .files(let x) = $0 { x.files } else { nil } }) {
            files = got.filter { $0.kind != "folder" && $0.deletedMs == 0 }
        }
        loaded = true
    }
}

/// Schedules tab: the project's schedules, then New schedule.
struct PanelSchedules: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var list: [Schedule] = []
    @State private var loaded = false

    var body: some View {
        ScrollView {
            VStack(spacing: 12) {
                if !list.isEmpty {
                    Well {
                        ForEach(Array(list.enumerated()), id: \.element.id) { i, s in
                            if i > 0 { Sep() }
                            let paused = s.state == "paused"
                            PanelRow(title: s.name, titleColor: paused ? Theme.text2 : Theme.text, sub: s.label, id: "panel-schedule",
                                     action: { nav.open(.schedule(project, s.id)) }) {
                                Image(systemName: paused ? "pause" : "clock").font(.scaled(size: 20)).foregroundStyle(Theme.text2)
                                    .frame(width: 44, height: 44)
                                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Color.white.opacity(0.08)))
                            } right: {
                                if s.state == "active", s.nextRunMs > 0 {
                                    Theme.timed(Fmt.dayTime(s.nextRunMs), 15).font(.scaled(size: 15)).foregroundStyle(Theme.text3)
                                }
                            }
                        }
                    }
                }
                Well {
                    Button {
                        nav.newScheduleProject = project
                        nav.newSchedule = true
                    } label: {
                        HStack {
                            Text("New schedule").font(.scaled(size: 19))
                            Spacer()
                            Image(systemName: "plus").font(.scaled(size: 18)).foregroundStyle(Theme.text2)
                        }
                        .padding(.horizontal, 16)
                        .frame(height: 56)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("panel-new-schedule")
                }
                if loaded, list.isEmpty {
                    StateView(scene: .schedules, title: "No schedules yet").frame(height: 380)
                }
            }
            .padding(.horizontal, 16)
            .padding(.top, 14)
            .padding(.bottom, 24)
        }
        .region("panel-schedules")
        .task(id: "schedules:\(project)") { await client.watching([Streams.schedules(project)]) }
        .task(id: "\(project):\(client.rev(Streams.schedules(project)))") {
            list = await loadSchedules(client, project) ?? list
            loaded = true
        }
    }
}

/// iPhone: a project's Settings as its own sheet from the chat's title capsule, closed with the xmark on the left.
struct ProjectSettingsSheet: View {
    @Environment(\.dismiss) private var dismiss
    let project: String

    var body: some View {
        NavigationStack {
            ProjectSettings(project: project)
                .navigationTitle("Settings")
                .inlineTitle()
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) {
                        Button { dismiss() } label: { Image(systemName: "xmark") }
                            .accessibilityLabel("Close")
                            .accessibilityIdentifier("settings-close")
                    }
                }
        }
        .sheetStyle()
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(Theme.R.sheet)
    }
}

/// A project's Settings: the project's name, instructions, environment and which threads can see each other.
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

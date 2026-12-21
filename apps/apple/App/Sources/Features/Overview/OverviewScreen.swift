import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

/// iPhone: a project's Overview (design system 43), pushed from the chat's threads button. The tabs (`PageSegments`)
/// stay pinned under the nav row on a band of the page's color, so content scrolls out of sight under them; each tab
/// keeps its scroll position. The plus follows the tab: New thread, Add file, New schedule.
struct OverviewScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var tab = OverviewTab.threads
    @State private var opened = false
    @State private var files: [Protocol_V1_FileEntry] = []
    @State private var filesLoaded = false
    @State private var adding = false

    var body: some View {
        ZStack {
            OverviewThreads(project: project, files: files)
                .opacity(tab == .threads ? 1 : 0).allowsHitTesting(tab == .threads)
            OverviewFiles(project: project, files: files, loaded: filesLoaded)
                .opacity(tab == .files ? 1 : 0).allowsHitTesting(tab == .files)
            OverviewSchedules(project: project)
                .opacity(tab == .schedules ? 1 : 0).allowsHitTesting(tab == .schedules)
        }
        .animation(.fade, value: tab)
        .safeAreaBar(edge: .top) {
            PageSegments(
                id: "overview-tabs", options: OverviewTab.allCases.map { ($0.rawValue, $0.rawValue) },
                selection: Binding(get: { tab.rawValue }, set: { tab = OverviewTab(rawValue: $0) ?? .threads })
            )
            .padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 8)
            .background(Theme.bg.ignoresSafeArea(edges: .top))
        }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle("Overview")
        .inlineTitle()
        .toolbar {
            // The Mac's plus is in the chat's toolbar, beside the threads button (ChatBar).
            if !nav.desk {
                ToolbarItem(placement: .primaryAction) {
                    Button(action: plus) {
                        Image(systemName: "plus").font(.system(size: CGFloat(20).kit, weight: .regular)).foregroundStyle(Theme.text)
                            .frame(width: CGFloat(44).kit, height: CGFloat(44).kit).contentShape(Circle())
                    }
                    .buttonStyle(.plain)
                    .glassEffect(Theme.glass.interactive(), in: .circle)
                    .accessibilityLabel(tab == .threads ? "New thread" : tab == .files ? "Add file" : "New schedule")
                    .accessibilityIdentifier("overview-plus")
                }
                .sharedBackgroundVisibility(.hidden)
            }
        }
        .fileImporter(isPresented: $adding, allowedContentTypes: [.item], allowsMultipleSelection: true) { r in
            if case .success(let urls) = r { Task { await add(urls) } }
        }
        .region("overview")
        .onChange(of: nav.overviewPlus) { _, _ in plus() }
        .onChange(of: nav.overviewAsks) { _, _ in
            tab = nav.overviewTab
            nav.overviewTab = .threads
        }
        .onAppear {
            guard !opened else { return }
            opened = true
            tab = nav.overviewTab
            nav.overviewTab = .threads
        }
        .task(id: client.rev("files:\(project)")) { await loadFiles() }
        .task(id: project) { await client.watching(["files:\(project)", Streams.chat(project)]) }
    }

    private func plus() {
        switch tab {
        case .threads: nav.open(.newThread(project))
        case .files: adding = true
        case .schedules:
            nav.newScheduleProject = project
            nav.newSchedule = true
        }
    }

    private func add(_ urls: [URL]) async {
        for u in urls {
            let scoped = u.startAccessingSecurityScopedResource()
            defer { if scoped { u.stopAccessingSecurityScopedResource() } }
            guard let d = try? Data(contentsOf: u) else { continue }
            let mime = UTType(filenameExtension: u.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
            do {
                try await client.attachments.put(project: project, name: u.lastPathComponent, data: d, mime: mime)
            } catch {
                model.show(error.localizedDescription)
            }
        }
    }

    private func loadFiles() async {
        var q = Protocol_V1_FilesList()
        q.project = project
        q.recursive = true
        q.order = "modified_desc"
        q.limit = 100
        if let got = try? await client.call(.filesList(q), { if case .files(let x) = $0 { x.files } else { nil } }) {
            files = got.filter { $0.kind != "folder" && $0.kind != "dir" && $0.deletedMs == 0 && !$0.readOnly && !$0.path.hasPrefix(".trash") }
        }
        filesLoaded = true
    }
}

/// A section label on the Overview: "Needs you · 2", 17 medium in text2 with the count in text3.
struct OverviewLabel: View {
    let title: String
    var count: Int?
    var top: CGFloat = 28

    var body: some View {
        Text("\(title)\(Text(verbatim: count.map { " \u{00B7} \($0)" } ?? "").foregroundStyle(Theme.text3))")
            .font(.scaled(size: 17, weight: .medium))
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.top, top)
            .padding(.bottom, 14)
            .accessibilityAddTraits(.isHeader)
    }
}

/// A file card (design system 43): the type's glyph on a 16:10 tile, the name, then where it came from and when.
struct FileCard: View {
    @Environment(\.openFile) private var openFile
    let project: String
    let file: Protocol_V1_FileEntry

    var body: some View {
        Button {
            openFile?(FileOpen(project: project, path: file.path, entry: file))
        } label: {
            VStack(alignment: .leading, spacing: 0) {
                RoundedRectangle(cornerRadius: 14, style: .continuous)
                    .fill(Theme.bg2)
                    .aspectRatio(16 / 10, contentMode: .fit)
                    .overlay {
                        Image(systemName: FileWords.icon(file)).font(.scaled(size: 28)).foregroundStyle(Theme.text2).accessibilityHidden(true)
                    }
                Text(file.name).font(.scaled(size: 17)).foregroundStyle(Theme.text).lineLimit(1).padding(.top, 8)
                HStack(spacing: 0) {
                    if !from.isEmpty {
                        Text(verbatim: from).lineLimit(1).truncationMode(.tail)
                        Text(verbatim: " \u{00B7} ").fixedSize()
                    }
                    Theme.timed(Fmt.since(file.modifiedMs), 15).lineLimit(1).fixedSize()
                }
                .font(.scaled(size: 15))
                .foregroundStyle(Theme.text3)
                .padding(.top, 2)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("overview-file")
    }

    private var from: String { file.by.kind == "human" ? "You" : file.by.threadTitle }
}

/// Files tab: the project's files as a two-column grid of cards, newest first, then "All files" for the folders.
struct OverviewFiles: View {
    @Environment(Nav.self) private var nav
    let project: String
    let files: [Protocol_V1_FileEntry]
    let loaded: Bool

    var body: some View {
        Group {
            if loaded, files.isEmpty {
                StateView(scene: .files, title: "No files yet").frame(maxHeight: .infinity).region("files-empty")
            } else {
                ScrollView {
                    VStack(spacing: 0) {
                        LazyVGrid(columns: [GridItem(.flexible(), spacing: 12), GridItem(.flexible(), spacing: 12)], spacing: 20) {
                            ForEach(files, id: \.path) { FileCard(project: project, file: $0) }
                        }
                        Button {
                            nav.open(.files(project, ""))
                        } label: {
                            HStack {
                                Text("All files").font(.scaled(size: 19)).foregroundStyle(Theme.text)
                                Spacer()
                                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                            }
                            .padding(.horizontal, 16)
                            .frame(height: 56)
                            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.bg2))
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .padding(.top, 24)
                        .accessibilityIdentifier("overview-all-files")
                    }
                    .padding(.horizontal, 16)
                    .padding(.top, 22)
                    .padding(.bottom, 32)
                }
            }
        }
        .region("overview-files")
    }
}

/// Schedules tab: the project's schedules in the thread row's shape, with the next run on the right.
struct OverviewSchedules: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var list: [Schedule] = []
    @State private var loaded = false

    var body: some View {
        Group {
            if loaded, list.isEmpty {
                StateView(scene: .schedules, title: "No schedules yet").frame(maxHeight: .infinity)
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 22) {
                        ForEach(list, id: \.id) { s in row(s) }
                    }
                    .padding(.horizontal, 16)
                    .padding(.top, 22)
                    .padding(.bottom, 32)
                }
            }
        }
        .region("overview-schedules")
        .task(id: "schedules:\(project)") { await client.watching([Streams.schedules(project)]) }
        .task(id: "\(project):\(client.rev(Streams.schedules(project)))") {
            list = await loadSchedules(client, project) ?? list
            loaded = true
        }
    }

    private func row(_ s: Schedule) -> some View {
        let paused = s.state == "paused"
        return Button {
            nav.open(.schedule(project, s.id))
        } label: {
            HStack(alignment: .top, spacing: 12) {
                Image(systemName: paused ? "pause" : "clock").font(.scaled(size: 18)).foregroundStyle(Theme.text2)
                    .frame(width: 22, height: 24)
                    .accessibilityLabel(Spoken.schedule(s.state))
                VStack(alignment: .leading, spacing: 2) {
                    HStack(alignment: .firstTextBaseline, spacing: 10) {
                        Text(s.name).font(.scaled(size: 19, weight: .semibold)).foregroundStyle(paused ? Theme.text2 : Theme.text)
                            .lineLimit(1)
                        Spacer(minLength: 0)
                        if s.state == "active", s.nextRunMs > 0 {
                            Theme.timed(Fmt.dayTime(s.nextRunMs), 14).font(.scaled(size: 15)).foregroundStyle(Theme.text3).lineLimit(1)
                        }
                    }
                    .frame(minHeight: 24)
                    if !s.label.isEmpty {
                        Theme.timed(s.label, 17).font(.scaled(size: 17)).foregroundStyle(Theme.text2).lineLimit(2)
                    }
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("overview-schedule")
    }
}

/// The project's folders, pushed from "All files" on the Overview.
struct FolderPage: View {
    @Environment(Nav.self) private var nav
    let project: String
    let path: String

    var body: some View {
        FilesScreen(project: project, path: path) { nav.open(.files(project, $0)) }
    }
}

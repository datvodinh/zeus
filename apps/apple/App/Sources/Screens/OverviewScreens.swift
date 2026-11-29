import ClientKit
import Components
import CoreFFI
import SwiftUI
import UniformTypeIdentifiers

enum OverviewTab: String, CaseIterable {
    case threads = "Threads", files = "Files", schedules = "Schedules"
}

/// iPhone: a project's Overview (design system 43), a full page pushed from the chat's threads button. The system
/// segmented control stays pinned under the nav row: Threads, Files and Schedules, each keeping its scroll position.
/// The plus follows the tab: New thread, Add file, New schedule.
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
        .animation(.easeOut(duration: 0.2), value: tab)
        .safeAreaBar(edge: .top) {
            Picker("Show", selection: $tab) {
                ForEach(OverviewTab.allCases, id: \.self) { Text($0.rawValue).tag($0) }
            }
            .pickerStyle(.segmented).labelsHidden().wideSegments()
            .accessibilityIdentifier("overview-tabs")
            .padding(.horizontal, nav.desk ? 14 : 16).padding(.top, 8)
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
                    .glassEffect(.regular.interactive(), in: .circle)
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
private struct OverviewLabel: View {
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

/// Threads tab: Needs you, Working, Recent files, then the latest five of Done and "N more".
struct OverviewThreads: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.coverZoom) private var zoom
    let project: String
    let files: [Protocol_V1_FileEntry]
    @State private var moreDone = false

    var body: some View {
        let chat = client.chat(project)
        let ts = client.threads(project).sorted { $0.updatedMs > $1.updatedMs }
        let questions = chat.items.compactMap { if case .question(_, _, let q) = $0, q.state == "open" { q } else { nil } }
        let asking = ts.filter { t in t.state == "needs_you" || t.state == "failed" || questions.contains { $0.thread == t.id } }
        let done = ts.filter { ThreadWords.finished($0, plan: []) && !asking.contains($0) }
        let working = ts.filter { !asking.contains($0) && !done.contains($0) }
        Loading(ready: chat.loaded, failed: client.loadFailure("threads", loaded: chat.loaded, model: model)) {
            if ts.isEmpty {
                StateView(scene: .threads, title: "No threads yet").frame(maxHeight: .infinity).region("threads-empty")
            } else {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        if !asking.isEmpty {
                            OverviewLabel(title: "Needs you", count: asking.count, top: 22)
                            rows(asking) { t in (Self.asks(t, questions.first { $0.thread == t.id }), Theme.text) }
                        }
                        if !working.isEmpty {
                            OverviewLabel(title: "Working", count: working.count, top: asking.isEmpty ? 22 : 28)
                            rows(working) { (ThreadWords.sub($0), Theme.text2) }
                        }
                        if !files.isEmpty {
                            OverviewLabel(title: "Recent files", top: asking.isEmpty && working.isEmpty ? 22 : 28)
                            ScrollView(.horizontal, showsIndicators: false) {
                                HStack(spacing: 12) {
                                    ForEach(files.prefix(8), id: \.path) { FileCard(project: project, file: $0).frame(width: 148) }
                                }
                                .padding(.horizontal, 16)
                            }
                            .padding(.horizontal, -16)
                            .region("recent-files")
                        }
                        if !done.isEmpty {
                            OverviewLabel(title: "Done", count: done.count,
                                          top: asking.isEmpty && working.isEmpty && files.isEmpty ? 22 : 28)
                            rows(moreDone || done.count <= 5 ? done : Array(done.prefix(5))) { t in
                                (t.latest.isEmpty ? t.stateLine : t.latest, Theme.text2)
                            }
                            if done.count > 5, !moreDone {
                                Button { withAnimation(.easeOut(duration: 0.2)) { moreDone = true } } label: {
                                    Text("\(done.count - 5) more").font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                                        .padding(.leading, 34)
                                        .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                                        .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                                .padding(.top, 12)
                                .accessibilityIdentifier("overview-more-done")
                            }
                        }
                    }
                    .animation(.easeOut(duration: 0.3), value: ts.map { "\($0.id):\($0.state)" })
                    .padding(.horizontal, 16)
                    .padding(.bottom, 32)
                }
                .refreshable { await client.refresh([Streams.chat(project)]) }
            }
        } skeleton: {
            CellsSkeleton(groups: [3, 2])
        }
        .region("threads-grid")
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }

    /// What a Needs you row says: the question as asked (a confirmation with what it runs), else why it stopped.
    static func asks(_ t: ThreadVm, _ q: QuestionVm?) -> String {
        guard let q, let prompt = q.items.first?.prompt, !prompt.isEmpty else { return t.stateLine }
        return q.from == "policy" ? "Allow \u{201C}\(prompt)\u{201D}?" : prompt
    }

    private func rows(_ list: [ThreadVm], line: @escaping (ThreadVm) -> (String, Color)) -> some View {
        VStack(alignment: .leading, spacing: 22) {
            ForEach(list) { t in
                let l = line(t)
                OverviewThreadRow(thread: t, line: l.0, lineColor: l.1,
                                  files: files.filter { $0.by.threadID == t.id })
                    .modifier(ZoomSource(id: "thread-\(t.id)", ns: zoom))
                    .transition(.opacity)
            }
        }
    }
}

/// One thread on the Overview: its state glyph, the title and the time of its last activity, the latest line, then
/// the live picture and the files it made, joined to the glyph by the chat's connector curve.
struct OverviewThreadRow: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openFile) private var openFile
    let thread: ThreadVm
    let line: String
    let lineColor: Color
    let files: [Protocol_V1_FileEntry]
    @State private var chipsMid: CGFloat = 0

    var body: some View {
        let t = thread
        let picture = ["working", "paused"].contains(t.state) && !ThreadWords.finished(t, plan: [])
            && (t.needsKind == "computer" || client.thread(t.id).screen != nil)
        let chips = picture || !files.isEmpty
        HStack(alignment: .top, spacing: 12) {
            MarkGlyph(mark: glyph(t))
                .frame(width: 22, height: 24)
            VStack(alignment: .leading, spacing: 0) {
                HStack(alignment: .firstTextBaseline, spacing: 10) {
                    Text(t.title).font(.scaled(size: 19, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 0)
                    OverviewTime(ms: t.updatedMs)
                }
                .frame(minHeight: 24)
                if !line.isEmpty {
                    lineText(line)
                        .font(.scaled(size: 17))
                        .foregroundStyle(lineColor)
                        .lineSpacing(2)
                        .lineLimit(2)
                        .padding(.top, 2)
                        .accessibilityIdentifier("overview-line")
                }
                if chips {
                    chipRow(t, picture: picture)
                        .padding(.top, 10)
                        .onGeometryChange(for: CGFloat.self) { $0.frame(in: .named("overview-row")).midY } action: { chipsMid = $0 }
                }
            }
        }
        .background(alignment: .topLeading) {
            if chips, chipsMid > 0 {
                RowConnector(mid: chipsMid)
                    .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
                    .frame(width: 34, height: chipsMid + 1, alignment: .topLeading)
            }
        }
        .coordinateSpace(.named("overview-row"))
        .contentShape(Rectangle())
        .onTapGesture { open() }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isButton)
        .accessibilityAction { open() }
        .accessibilityIdentifier(id(t))
    }

    /// The latest line, with a leading plan count ("2/5") and clock times in Geist Mono.
    private func lineText(_ s: String) -> Text {
        guard let r = s.range(of: #"^\d+/\d+"#, options: .regularExpression) else { return Theme.timed(s, 17) }
        return Text("\(Text(verbatim: String(s[r])).font(Theme.mono(16)))\(Theme.timed(String(s[r.upperBound...]), 17))")
    }

    private func open() {
        nav.zoomThread = thread.id
        nav.open(.thread(thread.id))
    }

    private func glyph(_ t: ThreadVm) -> Mark {
        if ThreadWords.finished(t, plan: []) { return .done }
        return switch t.state {
        case "working": .running
        case "done", "review_ready": .done
        default: t.mark
        }
    }

    private func id(_ t: ThreadVm) -> String {
        if ["needs_you", "failed"].contains(t.state) { return "overview-asking" }
        return ThreadWords.finished(t, plan: []) ? "overview-done-thread" : "overview-working"
    }

    private func chipRow(_ t: ThreadVm, picture: Bool) -> some View {
        ViewThatFits(in: .horizontal) {
            ForEach((0...files.count).reversed(), id: \.self) { n in
                HStack(spacing: 8) {
                    if picture { livePicture(t) }
                    ForEach(files.prefix(n), id: \.path) { chip($0) }
                    if n < files.count {
                        Text(verbatim: "+\(files.count - n)")
                            .font(.scaled(size: 17, weight: .medium))
                            .foregroundStyle(Theme.text2)
                            .padding(.horizontal, 12)
                            .frame(height: 40)
                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2))
                            .accessibilityIdentifier("overview-more-files")
                    }
                }
                .fixedSize()
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .frame(height: 40)
    }

    @ViewBuilder
    private func livePicture(_ t: ThreadVm) -> some View {
        if client.thread(t.id).screen != nil {
            ThreadFace(thread: t, radius: 10)
                .frame(width: 64, height: 40)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                .allowsHitTesting(false)
                .accessibilityIdentifier("overview-picture")
        } else {
            RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.bg3).frame(width: 64, height: 40)
                .accessibilityIdentifier("overview-picture")
        }
    }

    private func chip(_ f: Protocol_V1_FileEntry) -> some View {
        Button { openFile?(FileOpen(project: thread.project, path: f.path, entry: f)) } label: {
            HStack(spacing: 8) {
                Image(systemName: FileWords.icon(f)).font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                Text(f.name).font(.scaled(size: 17, weight: .medium)).foregroundStyle(Theme.text).lineLimit(1)
            }
            .padding(.leading, 10)
            .padding(.trailing, 14)
            .frame(height: 40)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("file-chip")
    }
}

/// The time on the right of an Overview row: "now" and weekdays in SF 15, clock times in Geist Mono 14, all text3.
struct OverviewTime: View {
    let ms: Int64

    var body: some View {
        let s = max(0, (Fmt.nowMs() - ms) / 1000)
        let cal = Calendar.current
        let d = Fmt.date(ms)
        Group {
            if ms <= 0 {
                EmptyView()
            } else if s < 60 {
                Text("now").font(.scaled(size: 15))
            } else if cal.isDateInToday(d) {
                Text(verbatim: Fmt.clock(ms)).font(Theme.mono(14))
            } else if s < 6 * 86_400 {
                Text(d, format: .dateTime.weekday(.abbreviated)).font(.scaled(size: 15))
            } else {
                Text(d, format: .dateTime.month(.abbreviated).day()).font(.scaled(size: 15))
            }
        }
        .foregroundStyle(Theme.text3)
        .lineLimit(1)
        .fixedSize()
    }
}

/// The connector from a row's glyph to its chip row: down from 6 under the glyph, then right with a 10 radius into the
/// middle of the chip row, ending 6 before the first chip.
private struct RowConnector: Shape {
    let mid: CGFloat

    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: 11, y: 25))
        p.addArc(tangent1End: CGPoint(x: 11, y: mid), tangent2End: CGPoint(x: 28, y: mid), radius: 10)
        p.addLine(to: CGPoint(x: 28, y: mid))
        return p
    }
}

/// A file card (design system 43): the type's glyph on a 16:10 tile, the name, then where it came from and when.
struct FileCard: View {
    @Environment(\.openFile) private var openFile
    let project: String
    let file: Protocol_V1_FileEntry

    var body: some View {
        Button { openFile?(FileOpen(project: project, path: file.path, entry: file)) } label: {
            VStack(alignment: .leading, spacing: 0) {
                RoundedRectangle(cornerRadius: 14, style: .continuous)
                    .fill(Theme.bg2)
                    .aspectRatio(16 / 10, contentMode: .fit)
                    .overlay {
                        Image(systemName: FileWords.icon(file)).font(.scaled(size: 28)).foregroundStyle(Theme.text2)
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
                        Button { nav.open(.files(project, "")) } label: {
                            HStack {
                                Text("All files").font(.scaled(size: 19)).foregroundStyle(Theme.text)
                                Spacer()
                                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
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
        return Button { nav.open(.schedule(project, s.id)) } label: {
            HStack(alignment: .top, spacing: 12) {
                Image(systemName: paused ? "pause" : "clock").font(.scaled(size: 18)).foregroundStyle(Theme.text2)
                    .frame(width: 22, height: 24)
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

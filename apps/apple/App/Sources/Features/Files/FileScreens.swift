import ClientKit
import DesignSystem
import SwiftUI

/// iPhone: a project's Files, pushed inside its panel. The root shows Recent (the four newest), the folders (Outputs
/// and Uploads first, yours A–Z, Memory last and read only), files at the root, and Recently Deleted. A folder lists
/// its folders, then its files newest first, each conflict copy right under its original. Lists update live; a new
/// file lights up for 2 s, and rows wait until you have stopped scrolling for 5 s before they move.
struct FilesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openFile) private var openFile
    let project: String
    var path = ""
    /// Picking a project file for the composer: tapping a file hands it back instead of opening it.
    var pick: ((Protocol_V1_FileEntry) -> Void)?
    let push: (String) -> Void

    @State private var entries: [Protocol_V1_FileEntry] = []
    @State private var recent: [Protocol_V1_FileEntry] = []
    @State private var loaded = false
    @State private var failed: String?
    @State private var asOf: Int64 = 0
    @State private var fresh: Set<String> = []
    @State private var touched = Date.distantPast
    @State private var held: (entries: [Protocol_V1_FileEntry], recent: [Protocol_V1_FileEntry])?

    private var root: Bool { path.isEmpty }
    private var trash: Bool { path == ".trash" }
    private var isMemory: Bool { path == "memory" }
    private var stream: String { "files:\(project)" }

    var body: some View {
        let failure = failed.map { cause in
            Connectivity.shared.pathOK
                ? LoadFailure(title: "Couldn\u{2019}t load Files", cause: cause) { await load() }
                : LoadFailure(title: "You\u{2019}re offline", cause: "", retry: { await load() }, offline: true)
        }
        Loading(ready: loaded, failed: loaded ? nil : failure) {
            if entries.isEmpty, recent.isEmpty, !trash {
                StateView(scene: .files, title: "No files yet").region("files-empty")
            } else if trash, entries.isEmpty {
                StateView(scene: .files, title: "Nothing deleted")
            } else if trash {
                deleted
            } else {
                list
            }
        } skeleton: {
            CellsSkeleton(groups: root ? [4, 3] : [5])
        }
        .screen()
        .navigationTitle(root ? "Files" : FileWords.folder(path))
        .inlineTitle()
        .toolbar {
            if root, pick == nil {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        search()
                    } label: {
                        Image(systemName: "magnifyingglass")
                    }
                    .accessibilityLabel("Search Files")
                    .accessibilityIdentifier("files-search")
                }
            }
        }
        .task(id: project) {
            restore()
            await client.watching([stream])
        }
        .task(id: client.rev(stream)) { await load() }
        .task(id: touched) {
            try? await Task.sleep(for: .seconds(5))
            if !Task.isCancelled, let h = held { apply(h.entries, h.recent) }
        }
    }

    // MARK: lists

    private var list: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                if offline {
                    HStack(spacing: 6) {
                        Image(systemName: "circle").font(.scaled(size: 9, weight: .bold))
                        FileWords.line(["Offline", "as of", FileWords.when(asOf)], size: 14)
                    }
                    .font(Theme.F.status)
                    .foregroundStyle(Theme.text2)
                    .frame(maxWidth: .infinity)
                    .accessibilityIdentifier("files-offline")
                }
                if isMemory {
                    memoryGroups
                } else if root {
                    rootGroups
                } else {
                    Group2 { rows(ordered(entries)) }
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 4)
            .padding(.bottom, 40)
        }
        .onScrollPhaseChange { _, phase in if phase != .idle { touched = Date() } }
        .refreshable { await load() }
        .region(root ? "files-root" : "files-folder")
    }

    @ViewBuilder
    private var rootGroups: some View {
        let dirs = entries.filter { $0.isDir && $0.path != ".trash" }
        let order = ["outputs": 0, "uploads": 1, "memory": 3]
        let folders = dirs.sorted { a, b in
            let x = order[a.path] ?? 2
            let y = order[b.path] ?? 2
            return x != y ? x < y : a.name.localizedCaseInsensitiveCompare(b.name) == .orderedAscending
        }
        let files = entries.filter { !$0.isDir }.sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
        if !recent.isEmpty {
            Group2(head: "Recent") { rows(recent) }
        }
        if !folders.isEmpty {
            Group2(head: "Folders") { rows(folders) }
        }
        if !files.isEmpty {
            Group2 { rows(files) }
        }
        if let t = entries.first(where: { $0.path == ".trash" }), pick == nil {
            Group2 {
                FileRow(project: project, entry: t, title: "Recently Deleted", count: Int(t.childCount), id: "files-deleted") { push(".trash") }
            }
        }
    }

    @ViewBuilder
    private var memoryGroups: some View {
        HStack(spacing: 5) {
            Image(systemName: "lock").font(.scaled(size: 11, weight: .semibold))
            Text("Read only")
        }
        .font(Theme.F.status)
        .foregroundStyle(Theme.text2)
        .frame(maxWidth: .infinity)
        let named = ["memory/rules.md": "Rules", "memory/commitments.md": "Commitments", "memory/knowledge.md": "Knowledge"]
        let order = ["memory/rules.md", "memory/commitments.md", "memory/knowledge.md"]
        let known = order.compactMap { p in entries.first { $0.path == p } }
        let other = entries.filter { named[$0.path] == nil }
        Group2 {
            ForEach(Array(known.enumerated()), id: \.element.path) { i, e in
                if i > 0 { Sep() }
                FileRow(project: project, entry: e, title: named[e.path], sub: fileSub(e)) { open(e) }
            }
        }
        if !other.isEmpty {
            Group2 { rows(other) }
        }
    }

    private func rows(_ list: [Protocol_V1_FileEntry]) -> some View {
        ForEach(Array(list.enumerated()), id: \.element.path) { i, e in
            if i > 0 { Sep() }
            row(e)
        }
    }

    private func row(_ e: Protocol_V1_FileEntry) -> some View {
        return FileRow(
            project: project, entry: e, title: e.isDir ? FileWords.folder(e.path) : nil, sub: sub(e), lock: e.path == "memory", copy: !e.conflictOf.isEmpty,
            count: e.isDir ? Int(e.childCount) : nil, dim: offline && !e.isDir && !FileLink.saved(e, project: project),
            highlight: fresh.contains(e.path)
        ) { open(e) }
    }

    private func sub(_ e: Protocol_V1_FileEntry) -> Text? {
        if e.isDir {
            switch e.path {
            case "outputs": return Text("From threads")
            case "uploads": return Text("From you")
            case "memory": return Text("Read only")
            default: return nil
            }
        }
        return fileSub(e)
    }

    /// Folders first, then files newest first, each conflict copy right under its original.
    private func ordered(_ list: [Protocol_V1_FileEntry]) -> [Protocol_V1_FileEntry] {
        let dirs = list.filter(\.isDir).sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
        let files = list.filter { !$0.isDir }.sorted { $0.modifiedMs > $1.modifiedMs }
        let paths = Set(files.map(\.path))
        var out = dirs
        for f in files where f.conflictOf.isEmpty || !paths.contains(f.conflictOf) {
            out.append(f)
            out += files.filter { $0.conflictOf == f.path }
        }
        return out
    }

    // MARK: Recently Deleted

    private var deleted: some View {
        List {
            Sec {
                ForEach(entries.sorted { $0.deletedMs > $1.deletedMs }, id: \.path) { e in
                    let left = max(1, 30 - Int((Fmt.nowMs() - e.deletedMs) / 86_400_000))
                    FileRow(project: project, entry: e, sub: Text("\(e.who) \u{00B7} \(left) days left")) { open(e) }
                        .listRowInsets(EdgeInsets())
                        .swipeActions(edge: .trailing) {
                            Button("Restore") { Task { await restore(e) } }
                                .tint(Theme.fill)
                                .accessibilityIdentifier("file-restore")
                        }
                        .contextMenu {
                            Button {
                                Task { await restore(e) }
                            } label: {
                                Label("Restore", systemImage: "arrow.uturn.backward")
                            }
                            Button(role: .destructive) {
                                Task { await deleteNow(e) }
                            } label: {
                                Label("Delete Now", systemImage: "trash")
                            }
                        }
                }
            }
        }
        .boardForm()
        .region("files-trash")
    }

    // MARK: actions

    private func open(_ e: Protocol_V1_FileEntry) {
        if e.isDir {
            push(e.path)
        } else if let pick {
            pick(e)
        } else {
            openFile?(FileOpen(project: project, path: e.path, entry: e))
        }
    }

    private func search() {
        nav.searchProject = project
        nav.select(.search)
    }

    private func restore(_ e: Protocol_V1_FileEntry) async {
        do {
            _ = try await client.call(
                .fileRestore(
                    .with {
                        $0.project = project
                        $0.path = e.path
                    }), { if case .file(let x) = $0 { x } else { nil } })
            model.show("Restored")
            await load()
        } catch {
            model.show(AppModel.cause(error))
        }
    }

    private func deleteNow(_ e: Protocol_V1_FileEntry) async {
        do {
            try await client.send(
                .fileDelete(
                    .with {
                        $0.project = project
                        $0.path = e.path
                    }))
            await load()
        } catch {
            model.show(AppModel.cause(error))
        }
    }

    // MARK: loading

    private var offline: Bool { loaded && client.connection != .open && asOf > 0 }

    private var cacheName: String { "files-\(project)-\(path.isEmpty ? "root" : path.replacingOccurrences(of: "/", with: "_")).pb" }

    private func restore() {
        guard !loaded, let broker = model.broker, model.debugState != "cold", model.debugState != "error" else { return }
        let cache = DiskCache(broker: broker)
        guard let r = cache.readMessage(cacheName, as: Protocol_V1_Files.self) else { return }
        entries = r.files
        if root { recent = cache.readMessage("files-\(project)-recent.pb", as: Protocol_V1_Files.self)?.files ?? [] }
        asOf = Int64(UserDefaults.standard.double(forKey: "files-asof-\(project)"))
        loaded = true
    }

    private func list(_ f: (inout Protocol_V1_FilesList) -> Void) async throws -> [Protocol_V1_FileEntry] {
        var q = Protocol_V1_FilesList()
        q.project = project
        f(&q)
        return try await client.call(.filesList(q), { if case .files(let x) = $0 { x.files } else { nil } })
    }

    private func load() async {
        if model.debugState == "cold" { return }
        if model.debugState == "slow", !loaded { try? await Task.sleep(for: AppModel.slow) }
        if model.debugState == "error" {
            failed = "The server isn\u{2019}t responding."
            return
        }
        do {
            let got = try await list {
                $0.prefix = path
                $0.recursive = trash
            }
            var rec: [Protocol_V1_FileEntry] = []
            if root {
                rec = try await list {
                    $0.recursive = true
                    $0.order = "modified_desc"
                    $0.limit = 4
                }
            }
            if let cache = model.broker.map({ DiskCache(broker: $0) }) {
                cache.writeMessage(cacheName, Protocol_V1_Files.with { $0.files = got })
                if root { cache.writeMessage("files-\(project)-recent.pb", Protocol_V1_Files.with { $0.files = rec }) }
            }
            asOf = Fmt.nowMs()
            UserDefaults.standard.set(Double(asOf), forKey: "files-asof-\(project)")
            failed = nil
            if loaded, Date().timeIntervalSince(touched) < 5 {
                held = (got, rec)
            } else {
                apply(got, rec)
            }
        } catch {
            if !loaded { failed = AppModel.cause(error) }
        }
    }

    private func apply(_ got: [Protocol_V1_FileEntry], _ rec: [Protocol_V1_FileEntry]) {
        let before = Set(recent.map { "\($0.path)@\($0.version)" })
        let new = loaded ? rec.filter { !before.contains("\($0.path)@\($0.version)") }.map(\.path) : []
        held = nil
        withAnimation(.snappy(duration: 0.3)) {
            entries = got
            recent = rec
        }
        loaded = true
        guard !new.isEmpty else { return }
        fresh.formUnion(new)
        Task {
            try? await Task.sleep(for: .seconds(2))
            fresh.subtract(new)
        }
    }
}

/// The Files row of the panel: how many files, and conflicts when there are any.
struct FilesCount: View {
    @Environment(Client.self) private var client
    let project: String
    @State private var line = ""

    var body: some View {
        Text(line)
            .task(id: project) { await client.watching(["files:\(project)"]) }
            .task(id: client.rev("files:\(project)")) {
                guard
                    let all = try? await client.call(
                        .filesList(
                            .with {
                                $0.project = project
                                $0.recursive = true
                            }), { if case .files(let x) = $0 { x.files } else { nil } })
                else { return }
                let live = all.filter { !$0.path.hasPrefix(".trash/") && !$0.isDir }
                let conflicts = live.filter { !$0.conflictOf.isEmpty }.count
                line =
                    live.isEmpty
                    ? ""
                    : "\(live.count) file\(live.count == 1 ? "" : "s")"
                        + (conflicts > 0 ? " \u{00B7} \(conflicts) conflict\(conflicts == 1 ? "" : "s")" : "")
            }
    }
}

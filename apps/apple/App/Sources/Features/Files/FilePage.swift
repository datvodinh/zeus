import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

extension EnvironmentValues {
    @Entry var replaces: (@MainActor (Route, Route) -> Void)?
}

struct FilePage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.barPlace) private var place
    @Environment(\.replaces) private var replaces
    @Environment(\.dismiss) private var dismiss
    let spot: FileSpot
    @State private var version: Int32 = 0
    @State private var load = FileLoad()
    @State private var versions: [Protocol_V1_FileVersion] = []
    @State private var past = false
    @State private var renaming = false
    @State private var moving = false
    @State private var tries = 0

    private var project: String { spot.project }
    private var path: String { spot.path }
    private var name: String { FileWords.base(path) }
    private var deleted: Bool { path.hasPrefix(".trash/") }
    private var query: FileQuery { FileQuery(project: project, prefix: FileWords.parent(path), recursive: deleted) }
    private var entry: Protocol_V1_FileEntry? { FilesStore.shared.list(query)?.first { $0.path == path } }
    private var kept: Bool { !deleted && model.project(project)?.repository.isEmpty != false }
    private var locked: Bool { deleted || entry?.isFixed ?? (path == "README.md" || path.hasPrefix("memory/")) }

    var body: some View {
        let e = entry
        let v = version > 0 ? version : e?.version ?? 0
        Group {
            if FilesStore.shared.list(query) != nil, e == nil, !load.error.isEmpty {
                Gone(what: .file)
            } else if !load.error.isEmpty {
                CantOpen(name: name, why: load.error) {
                    load.again()
                    tries += 1
                }
            } else {
                Loading(ready: load.kind != nil) {
                    FileDocument(name: name, path: path, load: load, line: spot.line, share: share(e), past: $past)
                } skeleton: {
                    DocBones()
                }
            }
        }
        .safeAreaBar(edge: .bottom, spacing: 0) { low(e) }
        .screen()
        .bar(title(e, v), action: renaming || versions.count > 1 || locked ? nil : { renaming = true }) {
            Text(FileWords.line([v > 1 ? "v\(v)" : "", e?.madeBy ?? ""]))
        } buttons: {
            more(e, v)
        }
        .region("file-viewer")
        .loads(query)
        .task(id: "\(version) \(e?.version ?? 0) \(tries)") {
            await load.load(client, project, path, version: version, latest: e?.version ?? 0, mime: e?.mime ?? "")
        }
        .task(id: "\(kept) \(e?.version ?? 0)") { await loadVersions(e?.version ?? 0) }
        .sheet(isPresented: $moving) { MoveSheet(project: project, path: path) { folder in Task { await move(to: folder) } } }
    }

    private func title(_ e: Protocol_V1_FileEntry?, _ v: Int32) -> BarName {
        let flat = load.kind == .picture || load.kind == .pdf || load.kind == .other
        return BarName(
            name: name, extra: v > 1 && !renaming ? "v\(v)" : "", label: "\(name), \(versions.count > 1 ? "versions" : "rename")", id: "file-name",
            late: !flat && !past && load.error.isEmpty, closes: true, menu: versions.count > 1 ? AnyView(versionRows(e, v)) : nil,
            field: renaming ? AnyView(NameField(name: name, done: rename)) : nil,
            beside: place == .pane ? [AnyView(WindowButton(page: .file(spot), id: "file-window"))] : [])
    }

    private func versionRows(_ e: Protocol_V1_FileEntry?, _ v: Int32) -> some View {
        ForEach(versions, id: \.version) { x in
            Toggle(isOn: Binding(get: { x.version == v }, set: { _ in version = x.version == e?.version ? 0 : x.version })) {
                Text("v\(x.version)")
                Text(Fmt.dayTime(x.atMs))
            }
            .accessibilityIdentifier("file-version")
        }
    }

    private func more(_ e: Protocol_V1_FileEntry?, _ v: Int32) -> some View {
        Menu {
            if !Kit.wide, versions.count > 1 { Menu("Versions") { versionRows(e, v) }.accessibilityIdentifier("file-versions") }
            if !locked {
                Button("Rename") { renaming = true }.accessibilityIdentifier("file-rename")
                Button {
                    moving = true
                } label: {
                    Text("Move")
                    Text(FileWords.folder(FileWords.parent(path)))
                }
                .accessibilityIdentifier("file-move")
            }
            if let share = share(e) { share }
            if !locked, let e {
                Section {
                    Button("Delete", role: .destructive) {
                        model.remove(e, from: project)
                        leave()
                    }
                    .accessibilityIdentifier("file-delete")
                }
            }
        } label: {
            Image(systemName: "ellipsis")
        }
        .menuIndicator(.hidden)
        .accessibilityLabel("More")
        .accessibilityIdentifier("file-more")
    }

    private func share(_ e: Protocol_V1_FileEntry?) -> FileShare? {
        FileLink.raw(client.base, project, path, version: version).map { FileShare(url: $0, name: name, size: e?.size ?? 0) }
    }

    @ViewBuilder private func low(_ e: Protocol_V1_FileEntry?) -> some View {
        if deleted {
            FootButtons {
                Button("Restore") {
                    Task {
                        guard await model.restore(path, in: project) else { return }
                        model.show("\(name) is back")
                        leave()
                    }
                }
                .buttonStyle(.main.wide)
                .accessibilityIdentifier("file-restore")
            }
        } else if let e, !e.conflictOf.isEmpty {
            FootButtons {
                Button("Use This One") { resolve("copy") }.buttonStyle(.main.wide).accessibilityIdentifier("file-use-copy")
                Button("Delete This Copy") { resolve("original") }.buttonStyle(.quiet.wide).accessibilityIdentifier("file-delete-copy")
            }
        } else if !Kit.wide {
            Dock {
                MessageBox(stream: "ask:\(project)/\(path)", project: project, placeholder: "Ask about it") { text, _ in
                    client.attachments.reference(project: project, path: path, size: e?.size ?? 0, mime: e?.mime ?? "")
                    client.outbox.send(project: project, text: text, replyTo: "")
                    model.haptic(.send)
                    nav.returnTo(.chat(project))
                    return true
                }
            }
        }
    }

    private func leave() { if place == .pane { nav.back() } else { dismiss() } }

    private func loadVersions(_ latest: Int32) async {
        guard kept, latest > 1 else { return versions = [] }
        let got = try? await client.call(
            .fileVersions(
                .with {
                    $0.project = project
                    $0.path = path
                })
        ) { if case .fileVersions(let x) = $0 { x.versions } else { nil } }
        if let got { versions = got }
    }

    private func rename(_ to: String) {
        renaming = false
        guard to != name else { return }
        let folder = FileWords.parent(path)
        Task { await go(to: folder.isEmpty ? to : "\(folder)/\(to)", said: "Renamed") }
    }

    private func move(to folder: String) async {
        await go(to: folder.isEmpty ? name : "\(folder)/\(name)", said: "Moved to \(folder.isEmpty ? "All Files" : folder)")
    }

    private func go(to: String, said: String) async {
        let (model, client, project, path) = (model, client, project, path)
        let was = entry?.version ?? 0
        guard let moved = await model.move(path, to: to, in: project) else { return }
        FileCopies.moved(client, project, path, moved, version: was)
        let swap = replaces ?? { [nav] old, new in nav.replace(old, with: new) }
        let there = Route.file(FileSpot(project: project, path: moved.path))
        swap(.file(spot), there)
        model.show(said, action: "Undo") {
            Task {
                guard let back = await model.move(moved.path, to: path, in: project) else { return }
                FileCopies.moved(client, project, moved.path, back, version: moved.version)
                swap(there, .file(FileSpot(project: project, path: path)))
            }
        }
    }

    private func resolve(_ keep: String) {
        Task {
            let done = await model.run(
                .conflictResolve(
                    .with {
                        $0.project = project
                        $0.copyPath = path
                        $0.keep = keep
                    }))
            guard done != nil else { return }
            model.show(keep == "copy" ? "This one is used now" : "The copy is deleted")
            leave()
        }
    }
}

struct FileShare: View {
    let url: URL
    let name: String
    let size: Int64

    var body: some View {
        ShareLink(item: ProjectFileDrag(url: url, name: name), preview: SharePreview(name)) {
            Text("Share")
            if size > 0 { Text(FileWords.size(size)) }
        }
        .accessibilityIdentifier("file-share")
    }
}

extension Nav {
    func replace(_ old: Route, with new: Route) {
        var quiet = Transaction()
        quiet.disablesAnimations = true
        withTransaction(quiet) {
            for tab in PhoneTab.allCases {
                let pages = path(tab)
                if let at = pages.wrappedValue.lastIndex(of: old) { pages.wrappedValue[at] = new }
            }
        }
    }
}

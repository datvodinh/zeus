import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct FileItem: View {
    enum Shape { case made, row }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.online) private var online
    let project: String
    let e: Protocol_V1_FileEntry
    var shape = Shape.row
    var title: String?
    var line: String?
    var fresh = false
    var id: String?

    private var name: String { title ?? (e.isDir ? FileWords.folder(e.path) : e.name) }
    private var by: String { line ?? (e.isDir ? FileWords.count(Int(e.childCount)) : e.madeBy) }
    private var at: String { Fmt.when(e.modifiedMs) }
    private var from: String { "file:\(project)/\(e.path)" }

    var body: some View {
        shown
            .opacity(online || e.isDir || FileCopies.has(client, project, e) ? 1 : 0.45)
            .fileDrag(project: project, path: e.path, on: !e.isDir)
            .contextMenu { if e.path != ".trash" { FileMenu(model: model, project: project, e: e, open: open) } }
            .zooms(from: from)
            .accessibilityIdentifier(id ?? kind)
    }

    @ViewBuilder private var shown: some View {
        if shape == .row {
            Button(action: open) {
                ThreadLines(title: Text(verbatim: name), line: Text(verbatim: by)) {
                    Text(at).words(.sub).monospacedDigit().foregroundStyle(Theme.text3)
                }
            }
            .buttonStyle(.row(Kit.wide ? Kit.now.radius.row : 0))
            .accessibilityElement(children: .combine)
        } else if Kit.wide {
            FileLine(name: name, by: by, at: at, fresh: fresh, action: open) { art }
        } else {
            FileCard(name: name, by: by, fresh: fresh, action: open) { art }
        }
    }

    private var art: some View { FileArt(project: project, path: e.path, mime: e.mime, size: e.size, version: e.version) }

    private var kind: String {
        if e.path == ".trash" { return "files-deleted" }
        return e.isDir ? "file-folder" : e.conflictOf.isEmpty ? "file-row" : "file-conflict"
    }

    private func open() {
        if e.isDir { nav.open(.files(project, e.path)) } else { nav.open(.file(FileSpot(project: project, path: e.path)), from: from) }
    }
}

struct FileMenu: View {
    let model: AppModel
    let project: String
    let e: Protocol_V1_FileEntry
    let open: () -> Void

    var body: some View {
        Button("Open", action: open).accessibilityIdentifier("hold-open-file")
        if !e.isDir {
            if let base = model.client?.base, let url = FileLink.raw(base, project, e.path) {
                ShareLink(item: ProjectFileDrag(url: url, name: e.name), preview: SharePreview(e.name)) { Text("Share") }
                    .accessibilityIdentifier("hold-share-file")
            }
            if !e.isFixed {
                Section {
                    Button("Delete", role: .destructive) { model.remove(e, from: project) }.accessibilityIdentifier("hold-delete-file")
                }
            }
        }
    }
}

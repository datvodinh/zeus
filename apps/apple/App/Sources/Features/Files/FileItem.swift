import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct FileItem: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.online) private var online
    let project: String
    let e: Protocol_V1_FileEntry
    var title: String?
    var line: String?
    var fresh = false
    var id: String?

    private var from: String { "\(id ?? kind):\(project)/\(e.path)" }

    var body: some View {
        FileRow(
            icon: e.icon, name: title ?? e.title, line: line ?? e.made(in: model.name(of: project)), at: e.modifiedMs, fresh: fresh, action: open
        )
        .opacity(online || e.isDir || FileCopies.has(client, project, e) ? 1 : 0.45)
        .fileDrag(project: project, path: e.path, on: !e.isDir)
        .contextMenu { if e.path != ".trash" { FileMenu(model: model, project: project, e: e, open: open) } }
        .zooms(from: from)
        .accessibilityIdentifier(id ?? kind)
    }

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
                Divider()
                Button("Delete", role: .destructive) { model.remove(e, from: project) }.accessibilityIdentifier("hold-delete-file")
            }
        }
    }
}

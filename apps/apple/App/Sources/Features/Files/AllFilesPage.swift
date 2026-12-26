import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct AllFilesPage: View {
    @Environment(AppModel.self) private var model
    let project: String
    let folder: String

    var body: some View {
        Group {
            if folder == ".trash" { TrashList(project: project) } else { FolderList(project: project, folder: folder) }
        }
        .screen()
        .bar(title) {
        } buttons: {
            if adds { AddFile(project: project, folder: folder) }
        }
        .region("files-page")
    }

    private var adds: Bool { folder != ".trash" && folder != "memory" && !folder.hasPrefix("memory/") }

    private var title: BarName {
        guard folder.isEmpty, !Kit.wide, let p = model.project(project) else { return BarName(name: FileWords.folder(folder), plain: true) }
        return BarName(name: p.name, look: p.look, label: "\(p.name), settings", project: p.id)
    }
}

private struct FolderList: View {
    @Environment(Client.self) private var client
    let project: String
    let folder: String
    @State private var words = ""

    private static let many = 8
    private static let names = [
        ("memory/rules.md", "Rules"), ("memory/commitments.md", "Commitments"), ("memory/knowledge.md", "Knowledge")
    ]

    private var query: FileQuery { FileQuery(project: project, prefix: folder) }

    var body: some View {
        let list = FilesStore.shared.list(query)
        let why = FilesStore.shared.failed(query)
        Group {
            if list == nil, !why.isEmpty {
                Nothing("Couldn\u{2019}t load Files", mood: .error, size: 128) {
                    Text(why).words(.sub).foregroundStyle(Theme.text2).multilineTextAlignment(.center)
                }
                .region("files-failed")
            } else {
                Loading(ready: list != nil) {
                    if let list { shown(list) }
                } skeleton: {
                    ThreadBones()
                }
            }
        }
        .loads(query)
    }

    @ViewBuilder private func shown(_ list: [Protocol_V1_FileEntry]) -> some View {
        if folder.isEmpty {
            root(list)
        } else if list.isEmpty {
            Nothing("Nothing in this folder", item: "books", size: 128).region("files-empty")
        } else {
            Listed { if folder == "memory" { memory(list) } else { rows(FileOrder.inside(list)) } }
                .refreshable { await FilesStore.shared.load(query, client) }
                .region("files-folder")
        }
    }

    private func rows(_ list: [Protocol_V1_FileEntry]) -> some View { ForEach(list, id: \.path) { FileItem(project: project, e: $0) } }

    @ViewBuilder private func memory(_ list: [Protocol_V1_FileEntry]) -> some View {
        ForEach(Self.names, id: \.0) { path, name in
            if let e = list.first(where: { $0.path == path }) { FileItem(project: project, e: e, title: name) }
        }
        rows(list.filter { e in !Self.names.contains { $0.0 == e.path } })
    }

    @ViewBuilder private func root(_ list: [Protocol_V1_FileEntry]) -> some View {
        let q = words.trimmingCharacters(in: .whitespacesAndNewlines)
        let files = FileOrder.files(list)
        let inside = list.reduce(0) { $0 + ($1.isDir ? Int($1.childCount) : 1) }
        if list.isEmpty {
            Nothing("No files yet", item: "books", size: 128).region("files-empty")
        } else {
            Listed {
                if inside > Self.many {
                    SearchField(text: $words, prompt: "Search Files", id: "files-search")
                        .padding(.horizontal, Kit.pick(16, pad: 2, mac: 2))
                        .padding(.bottom, Kit.pick(10, pad: 8, mac: 8))
                }
                if q.isEmpty {
                    rows(FileOrder.folders(list))
                    if !files.isEmpty { ListHead("Files") }
                    rows(files)
                    Results(project: project)
                    if let trash = list.first(where: { $0.path == ".trash" }) { FileItem(project: project, e: trash).padding(.top, 18) }
                } else {
                    FileFinds(project: project, words: q)
                }
            }
            .scrollDismissesKeyboard(.interactively)
            .refreshable { await FilesStore.shared.load(query, client) }
            .region("files-root")
        }
    }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ProjectFilesSheet: View {
    @Environment(Client.self) private var client
    let project: String
    let pick: (Protocol_V1_FileEntry) -> Void
    @State private var folder = ""
    @State private var files: [Protocol_V1_FileEntry]?
    @State private var failed = ""

    var body: some View {
        SheetPage(folder.isEmpty ? "Files" : FileWords.folder(folder), size: .tall, back: folder.isEmpty ? nil : { folder = FileWords.parent(folder) }) {
            if let files {
                if files.isEmpty { Text("No files here yet").words(.sub).foregroundStyle(Theme.text2).padding(.top, 20) }
                VStack(spacing: 0) {
                    ForEach(files, id: \.path) { f in
                        FileLine(name: f.isDir ? FileWords.folder(f.path) : f.name, by: f.isDir ? FileWords.count(Int(f.childCount)) : f.madeBy, at: at(f)) {
                            if f.isDir { folder = f.path } else { pick(f) }
                        } art: {
                            if f.isDir { FolderArt() } else { FileArt(project: project, path: f.path, mime: f.mime, size: f.size) }
                        }
                        .accessibilityIdentifier(f.isDir ? "file-folder" : "file-row")
                    }
                }
            } else if !failed.isEmpty {
                Text(failed).words(.sub).foregroundStyle(Theme.text2).padding(.top, 20)
            } else {
                RowBones(groups: [5])
            }
        }
        .region("pick-sheet")
        .task(id: folder) { await load() }
    }

    private func at(_ f: Protocol_V1_FileEntry) -> String { f.modifiedMs > 0 ? Fmt.when(f.modifiedMs) : "" }

    private func load() async {
        files = nil
        failed = ""
        do {
            let list = try await client.call(
                .filesList(
                    .with {
                        $0.project = project
                        $0.prefix = folder
                    })
            ) { if case .files(let f) = $0 { f } else { nil } }
            files = list.files.filter { $0.path != ".trash" }
        } catch is CancellationError {
            return
        } catch {
            failed = error.localizedDescription
        }
    }
}

struct FolderArt: View {
    var body: some View {
        GeometryReader { box in
            let side = min(box.size.width, box.size.height)
            Image(systemName: "folder.fill")
                .font(.system(size: side * 0.5))
                .foregroundStyle(Theme.text3)
                .frame(width: box.size.width, height: box.size.height)
        }
        .background(Theme.fill)
        .accessibilityHidden(true)
    }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ProjectFilesSheet: View {
    let project: String
    let pick: (Protocol_V1_FileEntry) -> Void
    @State private var folder = ""
    @State private var deeper = true

    private var query: FileQuery { FileQuery(project: project, prefix: folder) }

    var body: some View {
        let files = FilesStore.shared.list(query)
        let why = FilesStore.shared.failed(query)
        SheetPage(folder.isEmpty ? "Files" : FileWords.folder(folder), size: .tall, back: folder.isEmpty ? nil : { go(FileWords.parent(folder)) }) {
            Loading(ready: files != nil || !why.isEmpty) {
                if let files { list(files.filter { $0.path != ".trash" }) } else { note(why) }
            } skeleton: {
                RowBones(groups: [5])
            }
            .id(folder)
            .transition(.part(deeper: deeper))
        }
        .region("pick-sheet")
        .loads(query)
    }

    @ViewBuilder private func list(_ files: [Protocol_V1_FileEntry]) -> some View {
        if files.isEmpty {
            note("No files here yet")
        } else {
            Rows {
                ForEach(files, id: \.path) { f in
                    FileRow(icon: f.icon, name: f.title, line: f.made, at: f.modifiedMs, bare: false) {
                        if f.isDir { go(f.path) } else { pick(f) }
                    }
                    .accessibilityIdentifier(f.isDir ? "file-folder" : "file-row")
                }
            }
        }
    }

    private func note(_ words: String) -> some View { Text(words).words(.sub).foregroundStyle(Theme.text2).padding(.top, 20) }

    private func go(_ to: String) {
        deeper = to.count > folder.count
        withAnimation(.travel) { folder = to }
    }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AllFilesPage: View {
    let project: String
    let folder: String

    var body: some View {
        Group {
            if folder == ".trash" {
                TrashList(project: project)
            } else {
                FolderList(project: project, folder: folder).loads(FileQuery(project: project, prefix: folder))
            }
        }
        .bar(BarName(name: FileWords.folder(folder), plain: true)) {
        } buttons: {
            if adds { AddFile(project: project, folder: folder) }
        }
        .region("files-page")
    }

    private var adds: Bool { folder != ".trash" && folder != "memory" && !folder.hasPrefix("memory/") }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AllFilesPage: View {
    @Environment(AppModel.self) private var model
    let project: String
    let folder: String

    var body: some View {
        Group {
            if folder == ".trash" { TrashList(project: project) } else { FolderList(project: project, folder: folder) }
        }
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

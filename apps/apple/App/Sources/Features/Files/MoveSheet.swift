import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct MoveSheet: View {
    @Environment(\.dismiss) private var dismiss
    let project: String
    let path: String
    let move: (String) -> Void

    private var query: FileQuery { FileQuery(project: project, recursive: true) }

    var body: some View {
        let here = FileWords.parent(path)
        SheetPage("Move", size: .tall) {
            Rows {
                ForEach([""] + FileOrder.places((FilesStore.shared.list(query) ?? []).map(\.path)), id: \.self) { folder in
                    TickCell(folder.isEmpty ? "All Files" : folder, on: folder == here) {
                        dismiss()
                        if folder != here { move(folder) }
                    }
                    .accessibilityIdentifier("file-move-to")
                }
            }
        }
        .region("file-move-sheet")
        .loads(query)
    }
}

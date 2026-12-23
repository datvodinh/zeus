import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

struct Made: View {
    @Environment(Nav.self) private var nav
    let project: String
    var files: [FileRefVm] = []
    var artifacts: [ArtifactRefVm] = []

    var body: some View {
        if files.count + artifacts.count == 1 {
            cards.frame(width: Kit.pick(232, pad: 216, mac: 216))
        } else {
            FileGrid { cards }
        }
    }

    @ViewBuilder private var cards: some View {
        ForEach(artifacts, id: \.name) { ArtifactCard(project: project, ref: $0) }
        ForEach(files, id: \.path) { f in
            FileCard(name: FileWords.base(f.path)) {
                nav.open(.file(FileSpot(project: project, path: f.path)), from: "made:\(f.path)")
            } art: {
                FileArt(project: project, path: f.path, mime: f.mime, size: f.size)
            }
            .zooms(from: "made:\(f.path)")
            .accessibilityIdentifier("file-chip")
        }
    }
}

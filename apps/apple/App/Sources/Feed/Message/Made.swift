import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Made: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    var files: [FileRefVm] = []
    var artifacts: [ArtifactRefVm] = []

    var body: some View {
        Theirs {
            Lined {
                ForEach(artifacts, id: \.name) { artifact($0) }
                ForEach(files, id: \.path) { file($0) }
            }
            .card()
        }
    }

    private func artifact(_ a: ArtifactRefVm) -> some View {
        let title = client.chat(project).artifacts.first { $0.name == a.name }?.title ?? a.title
        let from = "made:artifact:\(a.name)"
        return FileRow(icon: ArtifactWords.icon(a.kind), name: title, line: ArtifactWords.kind(a.kind), bare: false) {
            nav.open(.artifact(project, a.name), from: from)
        }
        .zooms(from: from)
        .accessibilityIdentifier("artifact-card")
    }

    private func file(_ f: FileRefVm) -> some View {
        let from = "made:\(f.path)"
        return FileRow(
            icon: FileKind.icon(f.path, mime: f.mime), name: FileWords.base(f.path),
            line: FileWords.line([FileWords.trail(f.path), f.size > 0 ? FileWords.size(f.size) : ""]), bare: false
        ) {
            nav.open(.file(FileSpot(project: project, path: f.path)), from: from)
        }
        .zooms(from: from)
        .accessibilityIdentifier("file-chip")
    }
}

import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactItem: View {
    @Environment(Nav.self) private var nav
    let a: ArtifactVm

    var body: some View {
        let unseen = ArtifactsSeen.shared.unseen(a)
        let from = "artifact:\(a.project):\(a.name)"
        FileRow(icon: ArtifactWords.icon(a.kind), name: a.title, line: a.threadTitle, at: a.updatedMs, fresh: unseen) {
            nav.open(.artifact(a.project, a.name), from: from)
        }
        .zooms(from: from)
        .accessibilityLabel(unseen ? "Open \(a.title), updated" : "Open \(a.title)")
        .accessibilityIdentifier("artifact-open")
    }
}

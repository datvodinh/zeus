import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactCard: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let ref: ArtifactRefVm

    var body: some View {
        let live = client.chat(project).artifacts.first { $0.name == ref.name }
        let from = "artifact:\(project):\(ref.name)"
        FileCard(name: live?.title ?? ref.title) {
            nav.open(.artifact(project, ref.name), from: from)
        } art: {
            if let live { ArtifactThumb(a: live) } else { Paper { BlankPaper(name: ref.title) } }
        }
        .zooms(from: from)
        .accessibilityIdentifier("artifact-card")
    }
}

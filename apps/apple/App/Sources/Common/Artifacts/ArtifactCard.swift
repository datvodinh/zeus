import AppRules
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

struct ArtifactMade: View {
    @Environment(Nav.self) private var nav
    let a: ArtifactVm

    var body: some View {
        let unseen = ArtifactsSeen.shared.unseen(a)
        let label = unseen ? "Open \(a.title), updated" : "Open \(a.title)"
        Group {
            if Kit.wide {
                FileLine(name: a.title, by: a.threadTitle, at: Fmt.when(a.updatedMs), fresh: unseen, label: label, action: open) { ArtifactThumb(a: a) }
            } else {
                FileCard(name: a.title, by: a.threadTitle, fresh: unseen, label: label, action: open) { ArtifactThumb(a: a) }
            }
        }
        .zooms(from: from)
        .accessibilityIdentifier("artifact-open")
    }

    private var from: String { "artifact:\(a.project):\(a.name)" }
    private func open() { nav.open(.artifact(a.project, a.name), from: from) }
}

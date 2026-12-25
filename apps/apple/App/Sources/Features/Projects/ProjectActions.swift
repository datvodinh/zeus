import ClientKit
import SwiftUI

extension AppModel {
    func archive(_ p: Project) {
        Task {
            guard await setFlags(p.id, archived: true) else { return }
            show("Archived", action: "Undo") { Task { await self.setFlags(p.id, archived: false) } }
        }
    }

    func bringBack(_ p: Project) {
        Task { if await unarchive(p.id) { show("\(p.name) is back") } }
    }
}

struct ProjectMenu: View {
    let model: AppModel
    let nav: Nav
    let project: Project

    var body: some View {
        Button(project.pinned ? "Unpin" : "Pin") { Task { await model.setFlags(project.id, pinned: !project.pinned) } }
            .accessibilityIdentifier("hold-pin-project")
        Button(project.muted ? "Unmute" : "Mute") { Task { await model.setFlags(project.id, muted: !project.muted) } }
            .accessibilityIdentifier("hold-mute-project")
        Button("Settings\u{2026}") { nav.open(.project(project.id)) }
            .accessibilityIdentifier("hold-project-settings")
        Divider()
        Button("Archive", role: .destructive) { model.archive(project) }
            .accessibilityIdentifier("hold-archive-project")
    }
}

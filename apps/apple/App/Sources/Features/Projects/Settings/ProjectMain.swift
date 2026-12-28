import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ProjectMain: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: Project
    let edits: ProjectEdits
    let open: (ProjectPart) -> Void
    let leave: () -> Void

    var body: some View {
        let p = project
        let machines = client.fleet().machines
        VStack(spacing: Kit.pick(14, pad: 8, mac: 4)) {
            LookButton(look: edits.look(p), size: Kit.pick(104, pad: 84, mac: 72)) { open(.look) }.padding(.top, Kit.pick(0, pad: 10, mac: 10))
            SavedTitle(label: "Name", value: edits.name(p), role: Kit.pick(.title, pad: .name, mac: .name), id: "project-name") {
                edits.rename(p, $0, model: model)
            }
        }
        .padding(.bottom, Kit.pick(10, pad: 4, mac: 4))
        SavedWords(label: "How should I work here?", value: edits.words(p), id: "project-instructions") {
            edits.instruct(p, $0, model: model)
        }
        Rows {
            if p.needsRepository {
                Cell("Code", value: code, chevron: true) { open(.code) }.accessibilityIdentifier("project-code")
            } else {
                Cell("Code", value: code).accessibilityElement(children: .combine).accessibilityIdentifier("project-code")
            }
            Cell("Machines", value: host(machines), chevron: true) { open(.machines) }.accessibilityIdentifier("project-machines")
            PickCell(
                "Threads can read", selection: Binding(get: { edits.sees(p) }, set: { edits.show(p, $0, model: model) }),
                options: [("project", "Every thread"), ("tree", "Only their own")], id: "project-visibility")
        }
        Rows {
            ToggleCell(
                "Mute", isOn: Binding(get: { p.muted }, set: { on in Task { await model.setFlags(p.id, muted: on) } }), id: "project-mute")
            Cell("Archive", danger: true) {
                leave()
                model.archive(p)
            }
            .accessibilityIdentifier("project-archive")
        }
    }

    private var code: String {
        if !project.repository.isEmpty { return project.repository }
        guard let one = project.repos.first else { return "None" }
        return project.repos.count == 1 ? one : "\(project.repos.count) repositories"
    }

    private func host(_ machines: [MachineVm]) -> String {
        if let name = machines.first(where: { $0.id == project.coordinatorMachine })?.name { return name }
        return project.lostWith.isEmpty ? "None" : project.lostWith
    }
}

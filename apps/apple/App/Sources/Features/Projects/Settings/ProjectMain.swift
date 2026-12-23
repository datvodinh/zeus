import AppRules
import ClientKit
import DesignSystem
import Mochi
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
        let own = machines.filter { $0.status == "approved" && $0.role != "capability" }
        VStack(spacing: Kit.pick(14, pad: 8, mac: 4)) {
            Button {
                open(.look)
            } label: {
                Face(edits.look(p), size: Kit.pick(104, pad: 84, mac: 72), seat: .whole)
            }
            .buttonStyle(.press)
            .accessibilityLabel("Look")
            .accessibilityIdentifier("project-look")
            SavedTitle(label: "Name", value: edits.name(p), role: Kit.pick(.title, pad: .name, mac: .name), id: "project-name") {
                edits.rename(p, $0, model: model)
            }
        }
        .padding(.bottom, Kit.pick(10, pad: 4, mac: 4))
        SavedWords(label: "How should I work here?", value: edits.words(p), id: "project-instructions") {
            edits.instruct(p, $0, model: model)
        }
        Rows {
            Cell("Code", value: code)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("project-code")
            Cell("Runs on", value: host(machines), chevron: true) { open(.runsOn) }
                .accessibilityIdentifier("project-coordinator")
            if !own.isEmpty {
                Cell("Machines", value: Fmt.share(own.count { edits.access(p, $0.id) == .always }, of: own.count), chevron: true) {
                    open(.machines)
                }
                .accessibilityIdentifier("project-machines")
            }
            PickCell(
                "Threads see", selection: Binding(get: { edits.sees(p) }, set: { edits.show(p, $0, model: model) }),
                options: [("project", "The whole project"), ("tree", "Their own work")], id: "project-visibility")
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

struct ProjectAccess: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: Project
    let edits: ProjectEdits

    var body: some View {
        Rows {
            ForEach(client.fleet().machines.filter { $0.status == "approved" && $0.role != "capability" }, id: \.id) { m in
                let host = m.id == project.coordinatorMachine
                AccessCell(
                    label: m.name, sub: host ? "Runs this project" : "", access: edits.access(project, m.id), fixed: host, id: "access-\(m.name)"
                ) { edits.allow(project, m.id, $0, model: model) }
            }
        }
        .region("project-access")
    }
}

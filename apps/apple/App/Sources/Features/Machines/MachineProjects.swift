import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The projects that can use a computer (design system 72), each with its access. A change is saved at once:
/// Always asks for Face ID, Ask takes the computer back from the project.
struct MachineProjects: View {
    @Environment(AppModel.self) private var model
    let machine: MachineVm

    var body: some View {
        if !model.projects.isEmpty {
            Group2(head: "Projects That Can Use It") {
                ForEach(Array(model.projects.enumerated()), id: \.element.id) { i, p in
                    if i > 0 { Sep() }
                    let host = p.coordinatorMachine == machine.id
                    AccessCell(
                        label: p.name, sub: host ? "Its coordinator runs here" : "", access: p.access(machine.id), fixed: host,
                        id: "access-\(p.name)"
                    ) { to in Task { await set(p, to) } }
                }
            }
        }
    }

    private func set(_ p: Project, _ to: MachineAccess) async {
        guard let client = model.client else { return }
        let req = Params.projectUpdate(
            .with {
                $0.id = p.id
                $0.name = p.name
                $0.instructions = p.instructions
                $0.repos = p.repos
                $0.sessionVisibility = p.sessionVisibility
                $0.icon = p.icon
                $0.color = p.color
                if to == .always { $0.allowMachines = [machine.id] } else { $0.revokeMachines = [machine.id] }
            })
        do {
            try await ApproveDraft.stepped(req, client: client, model: model)
            await model.loadProjects()
            model.show(to == .always ? "\(p.name) can always use \(machine.name)" : "\(p.name) asks before it uses \(machine.name)")
        } catch {
            model.show(error.localizedDescription)
        }
    }
}

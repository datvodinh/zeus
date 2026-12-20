import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The machines of a project's settings (design system 72): every computer that runs threads, with whether this
/// project may use it. The coordinator's computer is always one of them. A change waits for Save.
struct ProjectMachines: View {
    @Environment(Client.self) private var client
    let project: Project
    @Binding var edits: [String: MachineAccess]

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" && $0.role != "capability" }
        if !machines.isEmpty {
            Group2(head: "Machines") {
                ForEach(Array(machines.enumerated()), id: \.element.id) { i, m in
                    if i > 0 { Sep() }
                    let host = m.id == project.coordinatorMachine
                    AccessCell(
                        label: m.name, sub: host ? "The coordinator runs here" : "", access: edits[m.id] ?? project.access(m.id),
                        fixed: host, id: "access-\(m.name)"
                    ) { edits[m.id] = $0 }
                }
            }
        }
    }
}

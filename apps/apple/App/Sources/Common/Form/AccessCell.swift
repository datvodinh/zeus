import AppRules
import ClientKit
import DesignSystem
import SwiftUI

extension Project {
    func access(_ machine: String) -> MachineAccess {
        MachineAccess.of(machine, coordinator: coordinatorMachine, always: machines, once: machinesOnce)
    }
}

struct AccessCell: View {
    let label: String
    var sub = ""
    let access: MachineAccess
    var fixed = false
    var id = ""
    let change: (MachineAccess) -> Void

    var body: some View {
        if fixed {
            Cell(label, sub: sub, value: access.words)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier(id)
        } else {
            PickCell(
                label, sub: sub, selection: Binding(get: { access }, set: { if $0 != .once { change($0) } }),
                options: MachineAccess.allCases.filter { $0 != .once || access == .once }.map { ($0, $0.words) }, id: id)
        }
    }
}

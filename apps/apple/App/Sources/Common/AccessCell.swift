import AppRules
import ClientKit
import DesignSystem
import SwiftUI

extension Project {
    /// Whether this project may run threads on a machine: always, for one open thread, or only after it asks.
    func access(_ machine: String) -> MachineAccess {
        MachineAccess.of(machine, coordinator: coordinatorMachine, always: machines, once: machinesOnce)
    }
}

/// One machine a project may use, or one project that may use a machine (design system 72): Always, Ask, or This
/// thread while an open thread was allowed once. A fixed one, the coordinator's computer, has no menu.
struct AccessCell: View {
    let label: String
    var sub = ""
    let access: MachineAccess
    var fixed = false
    var id = ""
    let change: (MachineAccess) -> Void

    var body: some View {
        if fixed {
            Cell(label, sub: sub, value: access.words).accessibilityIdentifier(id)
        } else {
            Cell(label, sub: sub) {
                Picker(label, selection: Binding(get: { access }, set: { if $0 != .once { change($0) } })) {
                    ForEach(MachineAccess.allCases.filter { $0 != .once || access == .once }, id: \.self) { a in
                        Text(a.words).tag(a)
                    }
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .tint(Theme.text2)
                .fixedSize()
                .accessibilityIdentifier(id)
            }
        }
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// New Project's Coordinator row (component 54): the computer the project's coordinator runs on. A menu with two or
/// more computers (an offline one can't be chosen), the name alone with one, and "Add a Machine" with none.
struct CoordinatorRow: View {
    let hosts: [MachineVm]
    let chosen: String
    let choose: (String) -> Void
    let add: () -> Void

    /// The computers that can run a coordinator, and the one a new project takes unless you choose another.
    static func eligible(_ machines: [MachineVm]) -> (hosts: [MachineVm], first: String) {
        let hosts = machines.filter { $0.status == "approved" && $0.canHost }
        return (hosts, (hosts.first { $0.online } ?? hosts.first)?.id ?? "")
    }

    var body: some View {
        let name = hosts.first { $0.id == chosen }?.name ?? ""
        if hosts.isEmpty {
            Cell("Coordinator", action: add) { Text("Add a Machine").foregroundStyle(Theme.text) }
                .accessibilityIdentifier("coordinator-add")
        } else if hosts.count == 1 {
            Cell("Coordinator", value: name).accessibilityIdentifier("coordinator-row")
        } else {
            Cell("Coordinator") {
                Menu {
                    ForEach(hosts, id: \.id) { m in
                        Button {
                            choose(m.id)
                        } label: {
                            if m.id == chosen {
                                Label(m.name, systemImage: "checkmark")
                            } else {
                                Text(m.online ? m.name : "\(m.name) \u{00B7} Offline")
                            }
                        }
                        .disabled(!m.online && m.id != chosen)
                    }
                } label: {
                    HStack(spacing: 6) {
                        Text(name)
                        Image(systemName: "chevron.up.chevron.down").font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                    }
                    .foregroundStyle(Theme.text2)
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("project-coordinator")
            }
            .accessibilityIdentifier("coordinator-row")
        }
    }
}

#if os(iOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// The ••• menu of a machine's page: everything the page leaves out.
    struct MachineMenu: ToolbarContent {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav
        let machine: MachineVm
        let facts: SnapshotFacts?
        let unpair: () -> Void

        var body: some ToolbarContent {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button("Details", systemImage: "info.circle") { nav.open(.machineDetails(machine.id)) }
                        .accessibilityIdentifier("machine-details")
                    if machine.desktops || machine.host {
                        Button("Screens", systemImage: "display") { nav.open(.desktops(machine.id)) }
                            .accessibilityIdentifier("machine-screen")
                    }
                    Button("Threads Here", systemImage: "bubble.left") { nav.open(.machineThreads(machine.id)) }
                        .accessibilityIdentifier("machine-threads")
                    Button("Agents", systemImage: "sparkles") { nav.open(.agents) }
                        .accessibilityIdentifier("machine-agents")
                    Button("Connections", systemImage: "link") { nav.open(.credentials) }
                        .accessibilityIdentifier("open-credentials")
                    if facts?.state == "on" {
                        Button("Turn Off Screen Picture", systemImage: "eye.slash") {
                            Task { await MachineSnapshots.set(machine.id, on: false, model: model) }
                        }
                        .accessibilityIdentifier("screen-turn-off")
                    }
                    Button("Unpair \(machine.name)", systemImage: "trash", role: .destructive) { unpair() }
                        .accessibilityIdentifier("remove")
                } label: {
                    Image(systemName: "ellipsis")
                }
                .accessibilityLabel("More")
                .accessibilityIdentifier("machine-menu")
            }
        }
    }
#endif

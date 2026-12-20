import ClientKit
import DesignSystem
import SwiftUI

/// Machines on the desk (design system 03, Inbox, Schedules, Machines): Machines, Agents and Connections as one native
/// segmented control centered in the toolbar, at the system's regular size on the Mac. The tiles run four across in a
/// column up to 1062 wide; Agents and Connections are the iPhone's grouped lists in the reading column.
struct DeskMachines: View {
    enum Tab: String, CaseIterable {
        case machines = "Machines"
        case agents = "Agents"
        case connections = "Connections"
    }

    @State private var tab = Tab.machines

    var body: some View {
        Group {
            switch tab {
            case .machines: DeskMachineTiles().deskEdge().modifier(DeskColumn(limit: DeskMetrics.wide))
            case .agents: AgentsScreen().deskEdge().modifier(DeskColumn())
            case .connections: ConnectionsScreen().deskEdge().modifier(DeskColumn())
            }
        }
        .toolbar {
            ToolbarItem(placement: .principal) {
                Picker("Show", selection: $tab) {
                    ForEach(Tab.allCases, id: \.self) { Text($0.rawValue).tag($0) }
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .controlSize(DeskLook.pointer ? .regular : .extraLarge)
                .buttonSizing(.flexible)
                .frame(width: DeskLook.pick(300, pad: 414))
                .accessibilityIdentifier("machines-tabs")
            }
            if tab == .agents {
                // Agents has no plus. This holds its place, so the tabs stay where they are on all three pages.
                ToolbarItem(placement: .primaryAction) {
                    Button {
                    } label: {
                        Image(systemName: "plus")
                    }
                    .hidden()
                    .accessibilityHidden(true)
                }
                .sharedBackgroundVisibility(.hidden)
            }
        }
    }
}

/// The machine tiles, four across, each opening its machine's page; the plus pairs a new one.
private struct DeskMachineTiles: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var add = false

    var body: some View {
        let fleet = client.fleet()
        let work = workByMachine(model, client)
        let list = fleet.machines.filter { $0.status != "revoked" }
        Loading(ready: fleet.loaded, failed: client.loadFailure("Machines", loaded: fleet.loaded, model: model)) {
            if list.isEmpty {
                StateView(scene: .machines, title: "Pair your first machine", button: "Add Machine", buttonID: "add-machine") { add = true }
            } else {
                ScrollView {
                    LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 18, alignment: .top), count: 4), alignment: .leading, spacing: 18) {
                        ForEach(list) { m in
                            Button {
                                nav.open(.machine(m.id))
                            } label: {
                                MachineCard(machine: m, working: work[m.id] ?? [])
                            }
                            .buttonStyle(.card)
                            .accessibilityIdentifier("machine-card")
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.vertical, 8)
                    .region("machines-grid")
                }
            }
        } skeleton: {
            GridSkeleton(dot: true)
        }
        .screen()
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    add = true
                } label: {
                    Label("Add Machine", systemImage: "plus")
                }
                .help("Add Machine")
                .accessibilityIdentifier("add-machine")
            }
        }
        .sheet(isPresented: $add) { AddMachineSheet() }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

extension MachineVm {
    var activityWord: String {
        if !online { return "off" }
        return activity == "work" ? "work" : "idle"
    }

    /// "3 projects": the projects whose coordinator runs on this computer.
    var hostedWord: String { hostedProjects.count == 1 ? "1 project" : "\(hostedProjects.count) projects" }

    var stateWord: String {
        if status == "pending" { return "Waiting for approval" }
        if role == "capability" { return online ? "Idle" : "Asleep" }
        if role == "coordinator" { return online ? hostedWord : "Asleep" }
        switch activityWord {
        case "work": return "Working"
        case "idle": return "Ready"
        default: return "Asleep"
        }
    }
}

/// Working threads by the machine their latest run is on.
@MainActor
func workByMachine(_ model: AppModel, _ client: Client) -> [String: [ThreadVm]] {
    var out: [String: [ThreadVm]] = [:]
    for t in model.allThreads() where t.state == "working" {
        if let m = client.thread(t.id).runs.last?.machine, !m.isEmpty { out[m, default: []].append(t) }
    }
    return out
}

/// The Machines tab on iPhone: no title, the bar's switch between Machines and Agents. Machines is the machine doing
/// the most work, its threads, every machine in a row, then Connections; Agents is the agents' cards.
struct MachinesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var page = MachinesPage.machines
    @State private var add = false
    @State private var conns: [String] = []

    var body: some View {
        let fleet = client.fleet()
        let work = workByMachine(model, client)
        let list = fleet.machines.filter { $0.status != "revoked" }
        Loading(ready: fleet.loaded, failed: client.loadFailure("Machines", loaded: fleet.loaded, model: model)) {
            ScrollView {
                Group {
                    switch page {
                    case .machines: machines(list, work: work)
                    case .agents: AgentCards()
                    }
                }
                .padding(.top, 8)
                .padding(.horizontal, Theme.S.edge)
                .padding(.bottom, 120)
            }
            .refreshable {
                await client.refresh([Streams.fleet])
                await loadPages()
            }
        } skeleton: {
            GridSkeleton(dot: true)
        }
        .screen()
        .navigationTitle(page.rawValue)
        .inlineTitle()
        .connectionCapsule()
        #if os(iOS)
            .toolbar {
                MachinesBar(page: $page, session: session, add: { add = true }, account: { nav.account = true })
            }
        #endif
        .sheet(isPresented: $add) { AddMachineSheet() }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        .task { await loadPages() }
    }

    /// How much of the coordinator's session is used, for the ring in the bar.
    private var session: Double? {
        guard let h = model.settings?.coordinatorHosts.first else { return nil }
        return usageWindows(h.harness, client.fleet().usage).session?.utilization
    }

    private func loadPages() async {
        if model.debugState == "cold" || model.debugState == "error" { return }
        conns = await loadCredentials(client).filter { ConnectionWords.listed(kind: $0.kind) }.map(\.name)
    }

    @ViewBuilder
    private func machines(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        if list.isEmpty {
            VStack(spacing: Theme.S.section) {
                StateView(scene: .machines, title: "Pair your first machine", button: "Add Machine", buttonID: "add-machine") { add = true }
                    .frame(height: 420)
                ConnectionsCard(names: conns)
            }
        } else {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                let hero = MachineHero.pick(list, work)
                if let hero {
                    MachineHero(machine: hero, working: work[hero.id] ?? [])
                }
                MachineShelf(list: list, work: work, shown: hero?.id) { add = true }
                ConnectionsCard(names: conns)
            }
        }
    }
}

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

/// The Machines tab on iPhone: no title, the bar's switch between Machines and Agents. Machines is every machine as a
/// tile in a fixed order; Agents is the agents' cards. The Mac keeps the hero, the shelf and Connections.
struct MachinesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var page = MachinesPage.machines
    @State private var add = false
    @State private var conns: [String] = []

    var body: some View {
        let fleet = client.fleet()
        let work = working()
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
                #if !os(iOS)
                    await loadPages()
                #endif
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
                MachinesBar(page: $page, add: { add = true }, connections: { nav.open(.credentials) }, account: { nav.account = true })
            }
        #endif
        .sheet(isPresented: $add) { AddMachineSheet() }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        #if os(iOS)
            .task { await client.watchingWorkers() }
            .onChange(of: fleet.loaded ? list.map(\.id) : []) { _, ids in ScreenPictureStore.shared.prune(paired: Set(ids)) }
        #else
            .task { await loadPages() }
        #endif
    }

    /// iPhone and iPad count only the threads in a turn; the Mac counts every thread marked working.
    private func working() -> [String: [ThreadVm]] {
        #if os(iOS)
            PhoneMachines.working(model, client)
        #else
            workByMachine(model, client)
        #endif
    }

    #if !os(iOS)
        private func loadPages() async {
            if model.debugState == "cold" || model.debugState == "error" { return }
            conns = await loadCredentials(client).filter { ConnectionWords.listed(kind: $0.kind) }.map(\.name)
        }
    #endif

    @ViewBuilder
    private func machines(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        if list.isEmpty {
            VStack(spacing: Theme.S.section) {
                StateView(scene: .machines, title: "Pair your first machine", button: "Add Machine", buttonID: "add-machine") { add = true }
                    .frame(height: 420)
                #if !os(iOS)
                    ConnectionsCard(names: conns)
                #endif
            }
        } else {
            #if os(iOS)
                MachineTileGrid(list: list, work: work)
            #else
                VStack(alignment: .leading, spacing: Theme.S.section) {
                    let hero = MachineHero.pick(list, work)
                    if let hero {
                        MachineHero(machine: hero, working: work[hero.id] ?? [])
                    }
                    MachineShelf(list: list, work: work, shown: hero?.id) { add = true }
                    ConnectionsCard(names: conns)
                }
            #endif
        }
    }
}

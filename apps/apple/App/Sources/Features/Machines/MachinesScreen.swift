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

/// The Machines tab and screen: one grouped list, Agents and Credentials as pushed pages, then the machine tiles.
struct MachinesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var add = false
    @State private var agents: [Agent] = []
    @State private var creds: [Credential] = []

    var body: some View {
        let fleet = client.fleet()
        let work = workByMachine(model, client)
        let list = fleet.machines.filter { $0.status != "revoked" }
        Loading(ready: fleet.loaded, failed: client.loadFailure("Machines", loaded: fleet.loaded, model: model)) {
            phone(list, work: work)
        } skeleton: {
            GridSkeleton(dot: true)
        }
        .screen()
        .navigationTitle("Machines")
        .inlineTitle()
        .connectionCapsule()
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    add = true
                } label: {
                    Label("Add Machine", systemImage: "plus")
                }
                .accessibilityIdentifier("add-machine")
            }
        }
        .sheet(isPresented: $add) { AddMachineSheet() }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        .task { await loadPages() }
    }

    private func loadPages() async {
        if model.debugState == "cold" || model.debugState == "error" { return }
        agents = await loadAgents(client)
        creds = await loadCredentials(client)
    }

    /// Agents and Credentials as rows that push their pages, then a Machines label over the tiles.
    private func phone(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        let harnesses = agents.map { Fmt.harness($0.harness) }.reduce(into: [String]()) { if !$0.contains($1) { $0.append($1) } }
        let keys = creds.isEmpty ? "" : "\(creds.count) \(creds.count == 1 ? "key" : "keys")"
        return ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                Group2 {
                    Cell("Agents", sub: harnesses.joined(separator: " \u{00B7} "), action: { nav.open(.agents) })
                        .accessibilityIdentifier("open-agents")
                    Sep()
                    Cell("Credentials", sub: keys, action: { nav.open(.credentials) })
                        .accessibilityIdentifier("open-credentials")
                }
                .padding(.top, 4)
                if list.isEmpty {
                    StateView(scene: .machines, title: "Pair your first machine", button: "Add Machine", buttonID: "add-machine") { add = true }
                        .frame(height: 420)
                } else {
                    Header(text: "Machines")
                        .padding(.top, Theme.S.section)
                    tiles(list, work: work)
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 120)
        }
        .refreshable {
            await client.refresh([Streams.fleet])
            await loadPages()
        }
    }

    private func tiles(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        LazyVGrid(
            columns: [GridItem(.adaptive(minimum: 150), spacing: Theme.mac ? 18 : 12)],
            alignment: .leading, spacing: Theme.mac ? 18 : 20
        ) {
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
        .region("machines-grid")
    }
}

/// A machine tile: its screen inside a fixed 16:10 tile, letterboxed on the raised matte so a phone shows as a
/// phone, then the name (17 semibold) and the status (glyph plus words).
struct MachineCard: View {
    let machine: MachineVm
    let working: [ThreadVm]

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous)
        VStack(alignment: .leading, spacing: 0) {
            ZStack {
                shape.fill(Theme.bg3)
                if machine.role == "capability" {
                    VStack(spacing: 6) {
                        Text("\(machine.commands.count) \(machine.commands.count == 1 ? "command" : "commands")")
                            .font(Theme.F.status)
                            .foregroundStyle(Theme.text2)
                            .accessibilityIdentifier("node-face")
                        Text("Node").font(.scaled(size: 12, weight: .semibold)).foregroundStyle(Theme.text2)
                            .padding(.horizontal, 8).frame(height: 22)
                            .background(Capsule().fill(Theme.fill3))
                    }
                } else if machine.role == "coordinator" {
                    HostedBusts(projects: machine.hostedProjects)
                } else if let t = working.first {
                    ThreadFace(thread: t, radius: Theme.R.inner)
                        .padding(6)
                } else {
                    CoverArt(seed: machine.id)
                }
            }
            .aspectRatio(16 / 10, contentMode: .fit)
            .clipShape(shape)
            .opacity(machine.online ? 1 : 0.45)
            Text(machine.name).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1).padding(.top, 9)
            StatusWords(mark, line).padding(.top, 2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
    }

    private var mark: Mark {
        if !machine.online { return .offline }
        return working.isEmpty ? .none : .running
    }

    private var line: String {
        if !machine.online {
            let d = machine.lastSeenMs > 0 ? Fmt.age(machine.lastSeenMs) : ""
            return d.isEmpty || d == "now" ? "Offline" : "Offline \u{00B7} \(d)"
        }
        if machine.role == "coordinator" { return machine.hostedWord }
        if let t = working.first { return working.count > 1 ? "\(working.count) running" : t.title }
        let quiet = machine.lastActiveMs > 0 ? Fmt.age(machine.lastActiveMs) : ""
        return quiet.isEmpty || quiet == "now" ? "Idle" : "Idle \u{00B7} \(quiet)"
    }
}

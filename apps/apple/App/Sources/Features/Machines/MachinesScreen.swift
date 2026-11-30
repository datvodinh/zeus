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

/// The Machines tab and screen. iPhone: one grouped list, Agents and Credentials as pushed pages, then the machine
/// tiles. Wide: the tiles, or a list beside the selected machine.
struct MachinesScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""
    @State private var add = false
    @State private var selected: String?
    @State private var agents: [Agent] = []
    @State private var creds: [Credential] = []

    var body: some View {
        let fleet = client.fleet()
        let work = workByMachine(model, client)
        let all = fleet.machines.filter { $0.status != "revoked" }
        let list = all.filter { query.isEmpty || $0.name.localizedCaseInsensitiveContains(query) }
        Group {
            if !nav.compact, let sel = selected, list.contains(where: { $0.id == sel }) {
                HStack(spacing: 0) {
                    ScrollView {
                        LazyVStack(spacing: 2) {
                            ForEach(list) { m in row(m, work: work[m.id] ?? [], on: m.id == sel) }
                        }
                        .padding(10)
                    }
                    .frame(width: Theme.mac ? 240 : 300)
                    Rectangle().fill(Theme.macLine).frame(width: 0.5)
                    MachineDetailScreen(id: sel)
                        .frame(maxWidth: .infinity)
                }
                .background(Theme.bg.ignoresSafeArea())
            } else {
                Loading(ready: fleet.loaded, failed: client.loadFailure("Machines", loaded: fleet.loaded, model: model)) {
                    if nav.compact {
                        phone(list, work: work)
                    } else if all.isEmpty {
                        StateView(scene: .machines, title: "Pair your first machine", button: "Add Machine", buttonID: "add-machine") { add = true }
                    } else if list.isEmpty {
                        StateView(scene: .search, title: "No results for \u{201C}\(query)\u{201D}")
                    } else {
                        grid(list, work: work)
                    }
                } skeleton: {
                    GridSkeleton(dot: true)
                }
                .screen()
            }
        }
        .navigationTitle("Machines")
        .inlineTitle()
        .connectionCapsule()
        .searchable(!nav.compact, text: $query)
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
        .task(id: nav.compact) { if nav.compact { await loadPages() } }
    }

    private func loadPages() async {
        if model.debugState == "cold" || model.debugState == "error" { return }
        agents = await loadAgents(client)
        creds = await loadCredentials(client)
    }

    /// iPhone: Agents and Credentials as rows that push their pages, then a Machines label over the tiles.
    private func phone(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        let harnesses = agents.map { Fmt.harness($0.harness) }.reduce(into: [String]()) { if !$0.contains($1) { $0.append($1) } }
        let asks = creds.filter { $0.askEachTime || $0.env == "prod" }.count
        let keys = creds.isEmpty ? "" : "\(creds.count) \(creds.count == 1 ? "key" : "keys")" + (asks > 0 ? " \u{00B7} \(asks) ask every use" : "")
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
                    StateView(
                        scene: query.isEmpty ? .machines : .search,
                        title: query.isEmpty ? "Pair your first machine" : "No results for \u{201C}\(query)\u{201D}",
                        button: query.isEmpty ? "Add Machine" : nil, buttonID: "add-machine"
                    ) { add = true }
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
            columns: [GridItem(.adaptive(minimum: nav.compact ? 150 : 220), spacing: Theme.mac ? 18 : 12)],
            alignment: .leading, spacing: Theme.mac ? 18 : 20
        ) {
            ForEach(list) { m in
                Button {
                    if nav.compact { nav.open(.machine(m.id)) } else { selected = m.id }
                } label: {
                    MachineCard(machine: m, working: work[m.id] ?? [])
                }
                .buttonStyle(.card)
                .accessibilityIdentifier("machine-card")
            }
        }
        .region("machines-grid")
    }

    private func grid(_ list: [MachineVm], work: [String: [ThreadVm]]) -> some View {
        ScrollView {
            tiles(list, work: work)
                .padding(.horizontal, Theme.mac ? 24 : Theme.S.edge)
                .padding(.vertical, 8)
        }
        .refreshable { await client.refresh([Streams.fleet]) }
    }

    /// A machine in the list beside the detail: name, then environment and what it works on.
    private func row(_ m: MachineVm, work: [ThreadVm], on: Bool) -> some View {
        Button {
            selected = m.id
        } label: {
            VStack(alignment: .leading, spacing: 2) {
                Text(m.name).font(.scaled(size: Theme.mac ? 13 : 15, weight: .semibold)).foregroundStyle(Theme.text)
                Text("\(Fmt.env(m.env)) · \(work.first?.title ?? m.stateWord)")
                    .font(.scaled(size: Theme.mac ? 12 : 13)).foregroundStyle(Theme.text2).lineLimit(1)
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 8)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(on ? Theme.macRowOn : Color.clear))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("machine-row")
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

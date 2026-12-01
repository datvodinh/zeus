import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A project's coordinator (component 54): the computer it runs on with its state, the computers it can move to,
/// and its standby, which holds a copy and takes over by itself. A project moves only while its computer is on,
/// because its history is there.
struct CoordinatorPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @State private var moving = ""
    @State private var error = ""

    var body: some View {
        let machines = client.fleet().machines
        let p = model.project(project)
        let now = machines.first { $0.id == p?.coordinatorMachine }
        // While the project runs on its standby, the computer it goes back to.
        let home = machines.first { $0.id == p?.standbyFor }
        let others = machines.filter { $0.status == "approved" && $0.canHost && $0.id != now?.id }
        let stuck = now.map { !$0.online } ?? false
        Page(spacing: 22) {
            Group2 {
                VStack(alignment: .leading, spacing: 2) {
                    Text(now?.name ?? "No computer yet")
                        .font(.scaled(size: 19, weight: .semibold))
                        .foregroundStyle(now == nil ? Theme.text2 : Theme.text)
                    if let now {
                        StatusWords(
                            now.online ? .none : .offline,
                            !now.online ? "Offline" : home.map { "Until \($0.name) is back" } ?? "Online"
                        )
                            .accessibilityIdentifier("coordinator-state")
                    }
                }
                .lineLimit(1)
                .padding(.horizontal, Theme.S.cell)
                .padding(.vertical, 8)
                .frame(maxWidth: .infinity, minHeight: CGFloat(66).grown, alignment: .leading)
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("coordinator-now")
            }
            if !others.isEmpty {
                Group2(head: "Move To") {
                    ForEach(Array(others.enumerated()), id: \.element.id) { i, m in
                        if i > 0 { Sep() }
                        row(m, off: stuck || !m.online || (!moving.isEmpty && moving != m.id))
                    }
                }
            }
            if now != nil, home == nil, !others.isEmpty {
                Group2 { standbyRow(others, chosen: p?.coordinatorStandby ?? "") }
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 4) }
        }
        .region("coordinator-page")
        .navigationTitle("Coordinator")
        .inlineTitle()
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func row(_ m: MachineVm, off: Bool) -> some View {
        Button {
            move(m)
        } label: {
            Cell(m.name, sub: [Fmt.system(m.os), m.arch].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")) {
                if moving == m.id {
                    ProgressView().controlSize(.small)
                } else if !m.online {
                    Text("Offline").foregroundStyle(Theme.text3)
                }
            }
        }
        .buttonStyle(.plain)
        .disabled(off)
        .opacity(off ? 0.4 : 1)
        .accessibilityIdentifier("coordinator-move")
    }

    private func standbyRow(_ others: [MachineVm], chosen: String) -> some View {
        Cell("Standby") {
            Menu {
                Button {
                    change { $0.coordinatorStandby = "none" }
                } label: {
                    if chosen.isEmpty { Label("Off", systemImage: "checkmark") } else { Text("Off") }
                }
                ForEach(others, id: \.id) { m in
                    Button {
                        change { $0.coordinatorStandby = m.id }
                    } label: {
                        if m.id == chosen { Label(m.name, systemImage: "checkmark") } else { Text(m.name) }
                    }
                }
            } label: {
                HStack(spacing: 6) {
                    Text(others.first { $0.id == chosen }?.name ?? "Off")
                    Image(systemName: "chevron.up.chevron.down").font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                }
                .foregroundStyle(Theme.text2)
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("coordinator-standby")
        }
        .region("coordinator-standby-row")
    }

    private func move(_ to: MachineVm) {
        guard moving.isEmpty else { return }
        moving = to.id
        change { $0.coordinatorMachine = to.id }
    }

    /// Sends the project's settings as they are with one change: the coordinator's computer or its standby.
    private func change(_ set: @escaping (inout Protocol_V1_ProjectUpdate) -> Void) {
        guard let p = model.project(project) else {
            moving = ""
            return
        }
        error = ""
        Task {
            defer { moving = "" }
            do {
                _ = try await client.call(
                    .projectUpdate(
                        .with {
                            $0.id = p.id
                            $0.name = p.name
                            $0.instructions = p.instructions
                            $0.repos = p.repos
                            $0.machines = p.machines
                            $0.env = p.env
                            $0.sessionVisibility = p.sessionVisibility
                            $0.icon = p.icon
                            $0.color = p.color
                            set(&$0)
                        }), { if case .project(let x) = $0 { x } else { nil } })
                await model.loadProjects()
                model.haptic(.success)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

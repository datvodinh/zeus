import ClientKit
import CoreFFI
import DesignSystem
import Foundation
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
    @State private var backups: Protocol_V1_Backups?
    /// The computer a restore was asked onto: the phrase is entered next.
    @State private var restoreTo: MachineVm?

    var body: some View {
        let machines = client.fleet().machines
        let p = model.project(project)
        let now = machines.first { $0.id == p?.coordinatorMachine }
        // While the project runs on its standby, the computer it goes back to.
        let home = machines.first { $0.id == p?.standbyFor }
        // While it is restored from its backup, the computer that will run it: the page can be left and found so again.
        let restoring = p?.coordinatorState == "restoring" ? machines.first { $0.id == p?.restoringOn } : nil
        // While it is carried to the computer chosen for it, Move To is off.
        let carried = p?.coordinatorState == "moving" ? now : nil
        let going = moving.isEmpty ? restoring?.id ?? carried?.id ?? "" : moving
        let others = machines.filter { $0.status == "approved" && $0.canHost && $0.id != now?.id }
        let stuck = now.map { !$0.online } ?? false
        let backup = backups?.backups.first { $0.project == project }
        // Its computer is away or gone and there is a backup: the other computers restore it instead of taking a move.
        let gone = !(p?.coordinatorMachine ?? "").isEmpty && !(now?.online ?? false)
        let restores = gone && (backup?.atMs ?? 0) > 0 && home == nil
        // Lost with its removed computer (D5): nothing of it is kept anywhere to move or restore.
        let lost = p?.lostWith ?? ""
        Page(spacing: 22) {
            Group2 {
                VStack(alignment: .leading, spacing: 2) {
                    Text(lost.isEmpty ? now?.name ?? "No computer yet" : lost)
                        .font(.scaled(size: 19, weight: .semibold))
                        .foregroundStyle(now == nil && lost.isEmpty ? Theme.text2 : Theme.text)
                    if !lost.isEmpty {
                        StatusWords(.offline, "Removed").accessibilityIdentifier("coordinator-state")
                    } else if let now {
                        StatusWords(
                            restoring != nil || carried != nil ? .running : now.online ? .none : .offline,
                            Self.state(now, restoring: restoring, carried: carried, home: home)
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
            if !others.isEmpty, lost.isEmpty {
                Group2(head: restores ? "Restore To" : "Move To") {
                    ForEach(Array(others.enumerated()), id: \.element.id) { i, m in
                        if i > 0 { Sep() }
                        row(m, off: (stuck && !restores) || !m.online || (!going.isEmpty && going != m.id), restores: restores, going: going == m.id)
                    }
                }
            }
            if now != nil, home == nil, !others.isEmpty {
                Group2 { standbyRow(others, chosen: p?.coordinatorStandby ?? "") }
            }
            if let backups, !backups.publicKey.isEmpty {
                Group2 {
                    Cell("Backup") {
                        Text(verbatim: (backup?.atMs ?? 0) > 0 ? BackupWords.time(backup?.atMs ?? 0) : "Waiting").monospacedDigit()
                    }
                    .accessibilityIdentifier("coordinator-backup")
                }
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 4) }
        }
        .region("coordinator-page")
        .navigationTitle("Coordinator")
        .inlineTitle()
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task { await loadBackups() }
        .sheet(isPresented: Binding(get: { restoreTo != nil }, set: { if !$0 { restoreTo = nil } })) {
            if let to = restoreTo {
                RestoreSheet(
                    opens: { words in backupOpens(words: words, project: project, sealedKey: backup?.sealedKey ?? Data()) },
                    restore: { words in try await restore(words, to: to, sealedKey: backup?.sealedKey ?? Data()) }
                )
            }
        }
    }

    /// The state line under the computer the coordinator runs on (contract 20).
    static func state(_ now: MachineVm, restoring: MachineVm?, carried: MachineVm?, home: MachineVm?) -> String {
        if let restoring { return "Restoring on \(restoring.name)" }
        if let carried { return "Moving to \(carried.name)" }
        if !now.online { return "Offline" }
        return home.map { "Until \($0.name) is back" } ?? "Online"
    }

    private func row(_ m: MachineVm, off: Bool, restores: Bool, going: Bool) -> some View {
        Button {
            if restores { restoreTo = m } else { move(m) }
        } label: {
            Cell(m.name, sub: [Fmt.system(m.os), m.arch].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")) {
                if going {
                    Dots(size: 5)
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
                        .accessibilityHidden(true)
                }
                .foregroundStyle(Theme.text2)
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("coordinator-standby")
        }
        .region("coordinator-standby-row")
    }

    private func loadBackups() async {
        backups = try? await client.call(.backupList(.init()), { if case .backups(let x) = $0 { x } else { nil } })
    }

    /// The data key is opened with the phrase here and sealed for the computer that restores; the broker sees neither.
    private func restore(_ words: String, to: MachineVm, sealedKey: Data) async throws {
        moving = to.id
        defer { moving = "" }
        let box = try await client.call(.backupBox(.with { $0.machine = to.id }), { if case .boxKey(let x) = $0 { x } else { nil } })
        let key = try backupRestoreKey(
            words: words, project: project, machine: to.id, sealedKey: sealedKey, boxKey: box.key, random: BackupWords.random(32))
        _ = try await client.call(
            .backupRestore(
                .with {
                    $0.project = project
                    $0.machine = to.id
                    $0.key = key
                }), { if case .done(let x) = $0 { x } else { nil } })
        await model.loadProjects()
        await loadBackups()
        model.haptic(.success)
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

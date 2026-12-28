import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct RunsOn: View {
    private enum Pick: Hashable {
        case runs
        case access(MachineAccess)
    }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    let edits: ProjectEdits
    @State private var asked = ""
    @State private var backups: Protocol_V1_Backups?
    @State private var restoreTo: MachineVm?

    var body: some View {
        let at = place
        VStack(spacing: Kit.now.gap) {
            Rows {
                if at.now == nil { here(at.gone, at) }
                ForEach(own, id: \.id) { m in
                    if m.id == at.now?.id { here(m.name, at) } else { other(m, at) }
                }
            }
            .region("project-access")
            Rows {
                if let now = at.now, at.home == nil, !at.others.isEmpty {
                    PickCell(
                        "If \(now.name) is off",
                        selection: Binding(get: { at.standby }, set: { id in change { $0.coordinatorStandby = id.isEmpty ? "none" : id } }),
                        options: [("", "It waits")] + at.others.map { ($0.id, "Use \($0.name)") }, id: "coordinator-standby")
                }
                if at.unpushed > 0 {
                    Cell("Not pushed yet", value: Fmt.count(at.unpushed, "change"))
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("state-unpushed")
                }
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task { await loadBackups() }
        .sheet(isPresented: Binding(get: { restoreTo != nil }, set: { if !$0 { restoreTo = nil } })) {
            if let to = restoreTo {
                RestoreSheet(
                    opens: { backupOpens(words: $0, project: project, sealedKey: at.sealedKey) },
                    restore: { try await restore($0, to: to, sealedKey: at.sealedKey) })
            }
        }
    }

    private var own: [MachineVm] { client.fleet().machines.filter { $0.status == "approved" && $0.role != "capability" } }

    private func here(_ name: String, _ at: RunsAt) -> some View {
        Cell(name, sub: at.state, value: at.now == nil ? "" : "Runs this project")
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("coordinator-now")
    }

    @ViewBuilder private func other(_ m: MachineVm, _ at: RunsAt) -> some View {
        let sub = m.online ? "" : "Offline"
        if at.going == m.id {
            Cell(m.name, sub: sub, value: at.restores ? "Restoring" : "Moving here")
        } else if let p = model.project(project) {
            let access = edits.access(p, m.id)
            PickCell(
                m.name, sub: sub, selection: Binding(get: { Pick.access(access) }, set: { choose($0, m, p, at) }), options: options(m, access, at),
                id: "access-\(m.name)", off: at.isOff(m) ? [.runs, .access(.once)] : [.access(.once)])
        }
    }

    private func options(_ m: MachineVm, _ access: MachineAccess, _ at: RunsAt) -> [(Pick, String)] {
        let runs = at.lost.isEmpty && at.others.contains { $0.id == m.id }
        return (runs ? [(.runs, at.restores ? "Restore this project here" : "Runs this project")] : [])
            + MachineAccess.allCases.filter { $0 != .once || access == .once }.map { (.access($0), $0.words) }
    }

    private func choose(_ next: Pick, _ m: MachineVm, _ p: Project, _ at: RunsAt) {
        switch next {
        case .runs: if at.restores { restoreTo = m } else { move(m) }
        case .access(let to): if to != .once { edits.allow(p, m.id, to, model: model) }
        }
    }

    private var place: RunsAt {
        RunsAt(model.project(project), machines: client.fleet().machines, asked: asked, backups: backups)
    }

    private func loadBackups() async {
        backups = try? await client.call(.backupList(.init()), { if case .backups(let x) = $0 { x } else { nil } })
    }

    private func move(_ to: MachineVm) {
        guard asked.isEmpty else { return }
        asked = to.id
        change { $0.coordinatorMachine = to.id }
    }

    private func change(_ set: @escaping (inout Protocol_V1_ProjectUpdate) -> Void) {
        guard let p = model.project(project) else {
            asked = ""
            return
        }
        var update = Protocol_V1_ProjectUpdate(p)
        set(&update)
        let params = Params.projectUpdate(update)
        Task {
            defer { asked = "" }
            do {
                _ = try await client.send(params)
                await model.loadProjects()
                model.haptic(.success)
            } catch {
                model.show(Fmt.nice(error.localizedDescription))
            }
        }
    }

    private func restore(_ words: String, to: MachineVm, sealedKey: Data) async throws {
        asked = to.id
        defer { asked = "" }
        let box = try await client.call(.backupBox(.with { $0.machine = to.id }), { if case .boxKey(let x) = $0 { x } else { nil } })
        let key = try backupRestoreKey(
            words: words, project: project, machine: to.id, sealedKey: sealedKey, boxKey: box.key, random: BackupWords.random(32))
        _ = try await client.send(
            .backupRestore(
                .with {
                    $0.project = project
                    $0.machine = to.id
                    $0.key = key
                }))
        await model.loadProjects()
        await loadBackups()
        model.haptic(.success)
    }
}

struct RunsAt {
    let now: MachineVm?
    let others: [MachineVm]
    let home: MachineVm?
    let gone: String
    let lost: String
    let standby: String
    let unpushed: Int
    let going: String
    let restores: Bool
    let state: String
    let sealedKey: Data
    private let away: Bool

    init(_ p: Project?, machines: [MachineVm], asked: String, backups: Protocol_V1_Backups?) {
        func named(_ id: String?) -> MachineVm? { machines.first { $0.id == id } }
        let host = named(p?.coordinatorMachine)
        let now = host?.status == "approved" ? host : nil
        let home = named(p?.standbyFor)
        let restoring = p?.coordinatorState == "restoring" ? named(p?.restoringOn) : nil
        let moving = p?.coordinatorState == "moving" ? now : nil
        let backup = backups?.backups.first { $0.project == p?.id }
        self.now = now
        gone = [p?.lostWith, host?.name].compactMap(\.self).first { !$0.isEmpty } ?? "None"
        self.home = home
        others = machines.filter { $0.status == "approved" && $0.canHost && $0.id != now?.id }
        lost = p?.lostWith ?? ""
        standby = p?.coordinatorStandby ?? ""
        unpushed = Int(p?.stateUnpushed ?? 0)
        away = !(p?.coordinatorMachine ?? "").isEmpty && !(now?.online ?? false)
        restores = away && (backup?.atMs ?? 0) > 0 && (p?.standbyFor ?? "").isEmpty
        going = asked.isEmpty ? restoring?.id ?? moving?.id ?? "" : asked
        sealedKey = backup?.sealedKey ?? Data()
        state = Self.words(now, gone: gone, lost: lost, restoring: restoring, moving: moving, home: home)
    }

    func isOff(_ m: MachineVm) -> Bool { (away && !restores) || !m.online || (!going.isEmpty && going != m.id) }

    private static func words(_ now: MachineVm?, gone: String, lost: String, restoring: MachineVm?, moving: MachineVm?, home: MachineVm?) -> String {
        if !lost.isEmpty { return "Removed" }
        guard let now else { return gone == "None" ? "No machine yet" : "Removed" }
        if let restoring { return "Restoring on \(restoring.name)" }
        if let moving { return "Moving to \(moving.name)" }
        if !now.online { return "Offline" }
        return home.map { "Until \($0.name) is back" } ?? ""
    }
}

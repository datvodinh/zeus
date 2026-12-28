import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct RunsOn: View {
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
            if at.apart {
                Rows { here(at) }
                if !at.others.isEmpty, at.lost.isEmpty {
                    Rows(at.restores ? "Restore to" : "Run it on") { rest(at) }
                }
            } else {
                Rows { ForEach(own, id: \.id) { machine($0, at) } }.region("project-access")
            }
            Rows {
                if at.now != nil, at.home == nil, !at.others.isEmpty {
                    PickCell(
                        "If \(at.now?.name ?? "it") is off",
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

    @ViewBuilder private func machine(_ m: MachineVm, _ at: RunsAt) -> some View {
        let sub = m.online ? "" : "Offline"
        if m.id == at.now?.id || at.going == m.id {
            Cell(m.name, sub: sub, value: at.going == m.id ? "Moving here" : "Runs this project")
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("coordinator-now")
        } else if let p = model.project(project) {
            let moves = at.others.contains { $0.id == m.id } && !at.isOff(m)
            PickCell(
                m.name, sub: sub,
                selection: Binding(get: { edits.access(p, m.id) == .always ? "always" : "ask" }, set: { choose($0, m, p) }),
                options: [("always", "Allowed"), ("ask", "Ask me first")] + (moves ? [("runs", "Runs this project")] : []), id: "access-\(m.name)")
        }
    }

    private func choose(_ next: String, _ m: MachineVm, _ p: Project) {
        if next == "runs" { move(m) } else { edits.allow(p, m.id, next == "always" ? .always : .ask, model: model) }
    }

    private func here(_ at: RunsAt) -> some View {
        Cell(at.now?.name ?? (at.lost.isEmpty ? "None" : at.lost), sub: at.state) {
            Tick(on: at.now != nil && !at.restores)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(at.now?.name ?? at.lost)
        .accessibilityValue(at.state)
        .accessibilityIdentifier("coordinator-now")
    }

    private func rest(_ at: RunsAt) -> some View {
        ForEach(at.others, id: \.id) { m in
            let off = at.isOff(m)
            Cell(
                m.name, sub: m.online ? [Fmt.system(m.os), m.arch].filter { !$0.isEmpty }.joined(separator: ", ") : "Offline",
                value: at.going == m.id ? (at.restores ? "Restoring" : "Moving") : ""
            ) {
                if at.restores { restoreTo = m } else { move(m) }
            }
            .disabled(off)
            .opacity(off && at.going != m.id ? 0.45 : 1)
            .accessibilityIdentifier("coordinator-move")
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
    let lost: String
    let standby: String
    let unpushed: Int
    let going: String
    let restores: Bool
    let state: String
    let backsUp: Bool
    let backedUpMs: Int64
    let sealedKey: Data
    private let away: Bool

    init(_ p: Project?, machines: [MachineVm], asked: String, backups: Protocol_V1_Backups?) {
        func named(_ id: String?) -> MachineVm? { machines.first { $0.id == id } }
        let now = named(p?.coordinatorMachine)
        let home = named(p?.standbyFor)
        let restoring = p?.coordinatorState == "restoring" ? named(p?.restoringOn) : nil
        let moving = p?.coordinatorState == "moving" ? now : nil
        let backup = backups?.backups.first { $0.project == p?.id }
        self.now = now
        self.home = home
        others = machines.filter { $0.status == "approved" && $0.canHost && $0.id != now?.id }
        lost = p?.lostWith ?? ""
        standby = p?.coordinatorStandby ?? ""
        unpushed = Int(p?.stateUnpushed ?? 0)
        away = !(p?.coordinatorMachine ?? "").isEmpty && !(now?.online ?? false)
        restores = away && (backup?.atMs ?? 0) > 0 && (p?.standbyFor ?? "").isEmpty
        going = asked.isEmpty ? restoring?.id ?? moving?.id ?? "" : asked
        backsUp = !(backups?.publicKey ?? "").isEmpty
        backedUpMs = backup?.atMs ?? 0
        sealedKey = backup?.sealedKey ?? Data()
        state = Self.words(now, lost: lost, restoring: restoring, moving: moving, home: home)
    }

    var apart: Bool { restores || now == nil || !lost.isEmpty }

    func isOff(_ m: MachineVm) -> Bool { (away && !restores) || !m.online || (!going.isEmpty && going != m.id) }

    private static func words(_ now: MachineVm?, lost: String, restoring: MachineVm?, moving: MachineVm?, home: MachineVm?) -> String {
        if !lost.isEmpty { return "Removed" }
        guard let now else { return "No machine yet" }
        if let restoring { return "Restoring on \(restoring.name)" }
        if let moving { return "Moving to \(moving.name)" }
        if !now.online { return "Offline" }
        return home.map { "Until \($0.name) is back" } ?? "Online"
    }
}

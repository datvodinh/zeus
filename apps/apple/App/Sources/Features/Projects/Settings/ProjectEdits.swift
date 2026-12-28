import AppRules
import ClientKit
import Components
import SwiftUI

extension Project {
    func access(_ machine: String) -> MachineAccess {
        MachineAccess.of(machine, coordinator: coordinatorMachine, always: machines, once: machinesOnce)
    }
}

@MainActor
@Observable
final class ProjectEdits {
    private struct Draft {
        var name: String?
        var words: String?
        var sees: String?
        var look: Look?
        var access: [String: MachineAccess] = [:]
    }

    private var draft = Draft()
    @ObservationIgnored private var version = 0
    @ObservationIgnored private var running: Task<Void, Never>?

    func name(_ p: Project) -> String { draft.name ?? p.name }
    func words(_ p: Project) -> String { draft.words ?? p.instructions }
    func sees(_ p: Project) -> String { draft.sees ?? (p.sessionVisibility.isEmpty ? "project" : p.sessionVisibility) }
    func look(_ p: Project) -> Look { draft.look ?? p.look }
    func access(_ p: Project, _ machine: String) -> MachineAccess { draft.access[machine] ?? p.access(machine) }

    func rename(_ p: Project, _ name: String, model: AppModel) { change(p.id, model) { $0.name = name } }
    func instruct(_ p: Project, _ words: String, model: AppModel) { change(p.id, model) { $0.words = words } }
    func show(_ p: Project, _ sees: String, model: AppModel) { change(p.id, model) { $0.sees = sees } }
    func wear(_ p: Project, _ look: Look, model: AppModel) { change(p.id, model, rests: 0.4) { $0.look = look } }
    func allow(_ p: Project, _ machine: String, _ to: MachineAccess, model: AppModel) { change(p.id, model) { $0.access[machine] = to } }

    private func change(_ project: String, _ model: AppModel, rests: Double = 0, _ set: (inout Draft) -> Void) {
        set(&draft)
        version += 1
        let now = version
        let before = running
        running = Task {
            if rests > 0 { try? await Task.sleep(for: .seconds(rests)) }
            await before?.value
            guard now == version, let p = model.project(project) else { return }
            await send(p, now, model)
        }
    }

    private func send(_ p: Project, _ now: Int, _ model: AppModel) async {
        var update = Protocol_V1_ProjectUpdate(p)
        update.name = name(p)
        update.instructions = words(p)
        update.sessionVisibility = sees(p)
        if let look = draft.look { update.avatar = look.key }
        let machines = MachineAccess.changes(draft.access) { p.access($0) }
        update.allowMachines = machines.allow
        update.revokeMachines = machines.revoke
        do {
            try await model.stepped(.projectUpdate(update))
            await model.loadProjects()
        } catch is CancellationError {
        } catch {
            model.show(error.localizedDescription)
        }
        if now == version { draft = Draft() }
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// What you choose for a computer that asks to join: its environment and the agents to install.
@MainActor @Observable
final class ApproveDraft {
    let id: String
    var env: String
    var on: Set<String>
    /// Off: the computer runs coordinators only, so its environment and agents don't apply.
    var runsThreads = true
    var error = ""
    private(set) var busy = false
    private(set) var approved = false

    init(_ machine: MachineVm) {
        id = machine.id
        env = machine.env.isEmpty ? "dev" : machine.env
        on = Set(Self.offered(machine).filter { $0 != "codex" })
    }

    static func offered(_ machine: MachineVm) -> [String] {
        (machine.harnesses.isEmpty ? ["claude-code", "codex", "computer-use"] : machine.harnesses).filter { $0 != "script" }
    }

    func agent(_ harness: String) -> Binding<Bool> {
        Binding {
            self.on.contains(harness)
        } set: {
            if $0 { self.on.insert(harness) } else { self.on.remove(harness) }
        }
    }

    func decide(_ machine: MachineVm, approve: Bool, model: AppModel, done: (() -> Void)?) {
        guard !busy, let client = model.client else { return }
        busy = true
        error = ""
        Task {
            defer { busy = false }
            do {
                try await client.send(
                    .machineDecide(
                        .with {
                            $0.machine = machine.id
                            $0.decision = approve ? "approve" : "revoke"
                            $0.env = approve ? env : ""
                            $0.harnesses = approve ? Self.offered(machine).filter { on.contains($0) } : []
                            if approve, !runsThreads { $0.role = "coordinator" }
                        }))
                guard approve else { return }
                approved = true
                model.haptic(.success)
                model.show("\(machine.name) is ready")
                done?()
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

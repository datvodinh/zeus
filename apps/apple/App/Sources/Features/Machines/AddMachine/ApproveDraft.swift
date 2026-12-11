import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// What you choose for a computer that asks to join: the agents to install.
@MainActor @Observable
final class ApproveDraft {
    let id: String
    var on: Set<String>
    /// Off: the computer runs coordinators only, so its agents don't apply.
    var runsThreads = true
    var error = ""
    private(set) var busy = false
    private(set) var approved = false

    init(_ machine: MachineVm) {
        id = machine.id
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
        let req = Params.machineDecide(
            .with {
                $0.machine = machine.id
                $0.decision = approve ? "approve" : "revoke"
                $0.harnesses = approve ? Self.offered(machine).filter { on.contains($0) } : []
                if approve, !runsThreads { $0.role = "coordinator" }
            })
        Task {
            defer { busy = false }
            do {
                // Approving trusts the computer with runs and secrets, so the broker asks for the passkey first.
                if approve {
                    try await Self.stepped(req, client: client, model: model)
                } else {
                    try await client.send(req)
                }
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

    /// Sends; when the broker wants your passkey first, confirms with it (Face ID with the device key, else a
    /// passkey) and sends once more. A cancelled confirmation throws, so the caller shows it.
    @discardableResult
    static func stepped(_ req: Params, client: Client, model: AppModel) async throws -> Response {
        do {
            return try await client.send(req)
        } catch let error where BrokerError.needsPasskey(error) {
            try await Passkeys.stepUp(model: model)
            return try await client.send(req)
        }
    }
}

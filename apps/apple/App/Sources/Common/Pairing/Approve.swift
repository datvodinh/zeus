import AppRules
import ClientKit
import Observation
import SwiftUI

@MainActor
@Observable
final class Approve {
    var threads = true
    var agents = false
    private(set) var machine: Joining?
    private(set) var error = ""
    private(set) var busy = false
    private var off: Set<String> = []

    var offered: [String] { machine.map { AgentsAllowed.offered($0.harnesses) } ?? [] }
    var on: [String] { offered.filter { !off.contains($0) } }

    func ask(about next: Joining?) {
        if next?.id != machine?.id {
            threads = true
            agents = false
            error = ""
            off = []
        }
        machine = next
    }

    func allows(_ harness: String) -> Binding<Bool> {
        Binding {
            !self.off.contains(harness)
        } set: {
            if $0 { self.off.remove(harness) } else { self.off.insert(harness) }
        }
    }

    func decide(_ yes: Bool, _ model: AppModel, approved: @escaping (String) -> Void = { _ in }) {
        guard let machine, !busy else { return }
        busy = true
        error = ""
        let params = Params.machineDecide(
            .with {
                $0.machine = machine.id
                $0.decision = yes ? "approve" : "revoke"
                guard yes else { return }
                $0.harnesses = AgentsAllowed.sent(on, of: offered)
                if !threads { $0.role = "coordinator" }
            })
        Task {
            defer { busy = false }
            do {
                try await model.stepped(params)
                guard yes else { return }
                model.haptic(.success)
                approved(machine.id)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

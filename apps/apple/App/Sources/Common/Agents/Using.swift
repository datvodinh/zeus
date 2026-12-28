import ClientKit
import CoreFFI

extension Protocol_V1_Agent {
    func uses(_ machine: String) -> Bool { machines.isEmpty || machines.contains(machine) }
}

extension [Protocol_V1_Agent] {
    func of(_ harness: String) -> Protocol_V1_Agent? { first { $0.harness == harness } }
}

extension MachineVm {
    var agents: [String] { harnesses.filter { $0 != "script" } }

    func keptOff(_ info: Protocol_V1_Machine?) -> [String] {
        (info?.signIns ?? []).map(\.harness).filter { !harnesses.contains($0) }
    }

    func agents(_ info: Protocol_V1_Machine?, _ records: [Protocol_V1_Agent]) -> (used: [String], others: [String]) {
        let used = agents.filter { records.of($0)?.uses(name) ?? true }
        return (used, agents.filter { !used.contains($0) } + keptOff(info))
    }
}

extension AppModel {
    func save(_ record: Protocol_V1_Agent, _ change: (inout Protocol_V1_Agent) -> Void) {
        guard let client else { return }
        var next = record
        change(&next)
        let list = (Stores.agents.now ?? []).filter { $0.harness != next.harness } + [next]
        let params = Params.agentSet(.with { $0.agent = next })
        Task {
            do { try await Stores.agents.change(client, to: list) { _ = try await client.send(params) } } catch { show(error.localizedDescription) }
        }
    }

    func use(_ harness: String, on m: MachineVm) async {
        if !m.harnesses.contains(harness) {
            let params = Params.machineDecide(
                .with {
                    $0.machine = m.id
                    $0.decision = "update"
                    $0.harnesses = m.agents + [harness]
                })
            guard await run(params) != nil else { return }
        }
        guard let record = Stores.agents.now?.of(harness), !record.uses(m.name) else { return }
        save(record) { $0.machines.append(m.name) }
    }
}

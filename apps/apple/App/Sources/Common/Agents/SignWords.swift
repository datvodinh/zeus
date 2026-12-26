import AppRules
import ClientKit
import CoreFFI

extension MachineVm {
    var agents: [String] { harnesses.filter { $0 != "script" } }

    func keptOff(_ info: Protocol_V1_Machine?) -> [String] {
        (info?.signIns ?? []).map(\.harness).filter { !harnesses.contains($0) }
    }

    func allowing(_ harness: String) -> Params {
        .machineDecide(
            .with {
                $0.machine = id
                $0.decision = "update"
                $0.harnesses = agents + [harness]
            })
    }
}

extension Protocol_V1_Machine {
    func signIn(_ harness: String) -> Protocol_V1_MachineSignIn? { signIns.first { $0.harness == harness } }
}

extension Protocol_V1_MachineSignIn {
    var words: String {
        if state == "no" { return "Not signed in" }
        if state != "yes" { return "Known once it runs" }
        if kind == "api_key" { return "API key" }
        return [Fmt.plan(plan), account].first { !$0.isEmpty } ?? "Signed in"
    }
}

extension Client {
    func info(_ machine: String) -> Protocol_V1_Machine? { workers.first { $0.id == machine } }
}

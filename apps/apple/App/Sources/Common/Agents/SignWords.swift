import AppRules
import ClientKit
import CoreFFI

extension Protocol_V1_Machine {
    func signIn(_ harness: String) -> Protocol_V1_MachineSignIn? { signIns.first { $0.harness == harness } }
}

extension Protocol_V1_MachineSignIn {
    var words: String {
        if state == "no" { return "Not signed in" }
        if state != "yes" { return "" }
        if kind == "api_key" { return "API key" }
        return [Fmt.plan(plan), account].first { !$0.isEmpty } ?? "Signed in"
    }
}

extension Client {
    func info(_ machine: String) -> Protocol_V1_Machine? { workers.first { $0.id == machine } }
}

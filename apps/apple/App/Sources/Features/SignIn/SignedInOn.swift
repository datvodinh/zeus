import ClientKit
import DesignSystem
import SwiftUI

/// "Signed in on linux-02, linux-03": the workers that say this agent is signed in, in words. `only` keeps it to the
/// workers the agent may run on; empty means every worker.
func signedInWords(_ harness: String, _ machines: [Protocol_V1_Machine], only: [String] = []) -> String {
    func at(_ state: String) -> String {
        machines
            .filter { m in (only.isEmpty || only.contains(m.name)) && m.signIns.contains { $0.harness == harness && $0.state == state } }
            .map(\.name)
            .sorted { $0.localizedCompare($1) == .orderedAscending }
            .joined(separator: ", ")
    }
    let yes = at("yes")
    if !yes.isEmpty { return "Signed in on \(yes)" }
    // A worker that cannot tell until the agent runs there.
    let unknown = at("unknown")
    if !unknown.isEmpty { return "May be signed in on \(unknown)" }
    return "Not signed in on any worker yet: sign in on the worker itself"
}

/// Where an agent is signed in, read only. A sign-in is made on the worker itself and stays there, so there is
/// nothing to pick here.
struct SignedInOn: View {
    @Environment(Client.self) private var client
    let harness: String
    var only: [String] = []

    var body: some View {
        Text(signedInWords(harness, client.workers, only: only))
            .font(Theme.F.body)
            .foregroundStyle(Theme.text)
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityIdentifier("agent-signed-in")
            .task { _ = try? await client.loadWorkers() }
    }
}

import ClientKit
import DesignSystem
import SwiftUI

/// "Subscription · dana@example.com · Pro", "API key", "Not signed in".
func signInWords(_ s: Protocol_V1_MachineSignIn) -> String {
    if s.state == "no" { return "Not signed in" }
    if s.state != "yes" { return "Not known until it runs" }
    return [s.kind == "api_key" ? "API key" : "Subscription", s.account, s.plan].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
}

/// Which agents are signed in on this worker, as the worker found. A sign-in is made on the worker itself and stays
/// there: this only says whether it is there.
struct MachineSignIns: View {
    @Environment(Client.self) private var client
    let machine: String

    var body: some View {
        let rows = client.workers.first { $0.id == machine }?.signIns ?? []
        Group {
            if !rows.isEmpty {
                Group2(head: "Signed in") {
                    ForEach(Array(rows.enumerated()), id: \.element.harness) { i, s in
                        if i > 0 { Sep() }
                        Cell(Fmt.harness(s.harness), value: signInWords(s))
                            .accessibilityElement(children: .combine)
                            .accessibilityIdentifier("signin-\(s.harness)")
                    }
                }
                .region("machine-signins")
            }
        }
        .task(id: machine) { _ = try? await client.loadWorkers() }
    }
}

import ClientKit
import DesignSystem
import SwiftUI

typealias Credential = Protocol_V1_CredentialInfo

let kindName = [
    "claude_token": "Claude subscription", "github_token": "GitHub", "api_key": "API key", "env_var": "Environment variable",
    "ssh_key": "SSH key", "login": "Login", "secret": "Secret",
]

extension Credential {
    var key: String { "\(kind):\(name):\(env)" }

    func liveLeases(_ now: Int64 = Fmt.nowMs()) -> [Protocol_V1_LeaseInfo] { leases.filter { $0.expiresMs > now } }
}

let leaseLengths: [(Int32, String)] = [(900, "15 min"), (3600, "1 hour"), (14400, "4 hours"), (86400, "1 day")]

func lengthLabel(_ s: Int32) -> String {
    leaseLengths.first { $0.0 == s }?.1 ?? (s > 0 ? "\(Int((Double(s) / 60).rounded())) min" : "1 hour")
}

/// A labelled bar: a lease's time left, a subscription's usage.
struct Meter: View {
    let label: String
    let value: String
    let pct: Double

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text(label).font(Theme.F.body)
                Spacer()
                Text(value).font(Theme.F.sub).foregroundStyle(Theme.text2)
            }
            GeometryReader { g in
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.fill)
                    Capsule().fill(Color.white).frame(width: g.size.width * min(1, max(0, pct / 100)))
                }
            }
            .frame(height: 4)
        }
        .padding(.vertical, 8)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("meter")
    }
}

@MainActor
func loadCredentials(_ client: Client) async -> [Credential] {
    (try? await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }))?.credentials ?? []
}

@MainActor
func loadAgents(_ client: Client) async -> [Protocol_V1_Agent] {
    (try? await client.call(.agentList(.init()), { if case .agents(let x) = $0 { x } else { nil } }))?.agents ?? []
}

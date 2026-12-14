import ClientKit
import DesignSystem
import SwiftUI

typealias Credential = Protocol_V1_CredentialInfo

extension Credential {
    var key: String { "\(kind):\(name)" }

    var threads: [Protocol_V1_ConnectionUse] { allowed.filter { !$0.thread.isEmpty } }

    var schedules: [Protocol_V1_ConnectionUse] { allowed.filter { !$0.schedule.isEmpty } }

    /// "Allowed in 2 threads · 1 schedule", or "Not allowed anywhere yet".
    var allowedWords: String { ConnectionWords.allowedIn(threads: threads.count, schedules: schedules.count) }
}

/// A labelled bar: a subscription's usage.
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
                    Capsule().fill(Theme.text).frame(width: g.size.width * min(1, max(0, pct / 100)))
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

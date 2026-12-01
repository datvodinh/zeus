import ClientKit
import DesignSystem
import SwiftUI

/// The Agent row on top of the model picker (design system 59): a system menu of the agents, each with what it is
/// signed in to. One with no sign-in from the app can still be chosen: its own sign-in on the computer may work, and a
/// thread asks for the sign-in when it needs one. Choosing one only changes the list under the row.
struct AgentRow: View {
    @Environment(Client.self) private var client
    let agents: [String]
    let agent: String
    let pick: (String) -> Void

    var body: some View {
        Group2 {
            Menu {
                ForEach(agents, id: \.self) { a in
                    let login = client.logins[a]
                    Button {
                        pick(a)
                    } label: {
                        Text(Fmt.harness(a))
                        if let login { Text(SignIn.signedIn(login) ? SignIn.summary(login) : "Not signed in") }
                        if a == agent { Image(systemName: "checkmark") }
                    }
                    .accessibilityIdentifier("agent-\(a)")
                }
            } label: {
                HStack(spacing: 6) {
                    Text("Agent").font(.scaled(size: 19)).foregroundStyle(Theme.text)
                    Spacer(minLength: 12)
                    Text(Fmt.harness(agent)).font(.scaled(size: 17)).foregroundStyle(Theme.text2).lineLimit(1)
                    Image(systemName: "chevron.up.chevron.down").font(.scaled(size: 13, weight: .semibold)).foregroundStyle(Theme.text3)
                }
                .padding(.horizontal, Theme.S.cell)
                .frame(minHeight: 56)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            #if os(macOS)
                .menuStyle(.button).menuIndicator(.hidden)
            #endif
            .accessibilityIdentifier("agent-row")
            .accessibilityValue(agent)
        }
        .task { if client.logins.isEmpty { _ = try? await client.loadLogins() } }
    }
}

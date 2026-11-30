import ClientKit
import DesignSystem
import SwiftUI

/// How an ended sign-in reaches you: a question panel with one action row that opens the sign-in sheet
/// (design system 37). Inside a sheet it takes the well's fills.
struct SignInPanel: View {
    @Environment(Client.self) private var client
    let harness: String
    var waiting = 0
    var inSheet = false
    @State private var open = false

    var body: some View {
        let done = SignIn.signedIn(client.logins[harness])
        VStack(alignment: .leading, spacing: 0) {
            Text("\(Fmt.harness(harness)) needs you to sign in to \(SignIn.vendor(harness)) again.")
                .font(.scaled(size: 19)).foregroundStyle(Theme.text2)
                .padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 10)
            if done {
                Label("Signed in", systemImage: "checkmark")
                    .font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                    .frame(height: 52).padding(.horizontal, 16).padding(.bottom, 17)
                    .accessibilityIdentifier("sign-in-panel-done")
            } else {
                OptionRow(
                    title: "Sign In",
                    detail: waiting > 1 ? "Then the \(waiting) threads continue." : "This thread continues by itself.",
                    chevron: true, fill: inSheet ? Color.white.opacity(0.12) : Theme.bg3
                ) { open = true }
                .accessibilityIdentifier("sign-in-panel-action")
            }
        }
        .padding(8)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(inSheet ? Color.white.opacity(0.07) : Theme.bg2))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("sign-in-panel")
        .sheet(isPresented: $open) { SignInSheet(harness: harness) }
        .task { if client.logins[harness] == nil { _ = try? await client.loadLogins() } }
    }
}

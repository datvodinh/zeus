import ClientKit
import DesignSystem
import Mochi
import SwiftUI

private var product: String { Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? "" }

/// A broker with no owner, opened with its setup link: what the product is, and Create a Passkey claims it with no
/// email code. Email (when the broker has mail), GitHub and Apple stay on Sign In, behind the second button.
struct WelcomeScreen: View {
    @Environment(AppModel.self) private var model
    let providers: AuthState.Providers
    let email: () -> Void
    let claimed: ([String]) -> Void
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        VStack(spacing: 0) {
            Spacer()
            Face(mood: .hello, size: CGFloat(200).grown, seat: .large)
            Text("Welcome to \(product)")
                .font(.scaled(size: 30, weight: .semibold))
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .padding(.top, 18)
            Text("Agents that work on your own computers. This broker is new: you\u{2019}re about to become its owner.")
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .multilineTextAlignment(.center)
                .padding(.top, 10)
                .accessibilityIdentifier("welcome-about")
            VStack(spacing: 10) {
                Button("Create a Passkey", action: claim)
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy)
                    .accessibilityIdentifier("claim-passkey")
                if providers.email || providers.github || providers.apple {
                    Button(providers.email ? "Continue with Email" : "Other Ways to Sign In", action: email)
                        .buttonStyle(.pillLarge)
                        .accessibilityIdentifier("welcome-continue")
                }
            }
            .padding(.top, 28)
            if !err.isEmpty {
                Text(err).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.top, 10).accessibilityIdentifier("error")
            }
            Text("The passkey stays on this device and signs you in from now on. No password, no code.")
                .font(Theme.F.footnote)
                .foregroundStyle(Theme.text3)
                .multilineTextAlignment(.center)
                .padding(.top, 14)
            Spacer()
        }
        .padding(.horizontal, 32)
        .frame(maxWidth: 480)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .region("welcome")
    }

    private func claim() {
        busy = true
        err = ""
        Task {
            do {
                claimed(try await Passkeys.register(model: model, setupToken: model.setupToken))
            } catch {
                err = error.localizedDescription
            }
            busy = false
        }
    }
}

/// A broker with no owner, opened without its setup link: nothing to sign in to, and how its owner gets the link.
struct NoOwnerScreen: View {
    @Environment(AppModel.self) private var model
    private let command = "mise run setup-link"

    var body: some View {
        VStack(spacing: 0) {
            Spacer()
            Face(mood: .hello, size: CGFloat(160).grown, seat: .large)
            Text("This Broker Has No Owner Yet")
                .font(.scaled(size: 26, weight: .semibold))
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .padding(.top, 18)
                .accessibilityAddTraits(.isHeader)
            Text("Whoever runs it claims it with the setup link the setup printed. On the server, this prints it again:")
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .multilineTextAlignment(.center)
                .padding(.top, 10)
            Group2 {
                HStack {
                    Text(verbatim: command).font(Theme.F.monoBody).textSelection(.enabled).accessibilityIdentifier("setup-link-command")
                    Spacer()
                    Button("Copy") {
                        Clipboard.copy(command)
                        model.show("Copied")
                    }
                    .buttonStyle(.pillPrimary)
                }
                .padding(.horizontal, Theme.S.cell)
                .frame(minHeight: Theme.S.cellHeight)
            }
            .padding(.top, 20)
            Text("Not yours? There is nothing to sign in to here until its owner claims it.")
                .font(Theme.F.footnote)
                .foregroundStyle(Theme.text3)
                .multilineTextAlignment(.center)
                .padding(.top, 14)
            Button("Use Another Broker") { model.forgetBroker() }
                .buttonStyle(.pillLarge)
                .padding(.top, 20)
            Spacer()
        }
        .padding(.horizontal, 32)
        .frame(maxWidth: 480)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .region("no-owner")
    }
}

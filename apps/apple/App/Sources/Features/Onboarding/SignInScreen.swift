import ClientKit
import DesignSystem
import SwiftUI

struct SignInScreen: View {
    @Environment(AppModel.self) private var model
    let state: AuthState
    @State private var tries = Tries()
    @State private var codes: [String] = []
    @State private var mailing = false
    @State private var recovering = false

    private var needsCode: Bool { !state.setup && !state.providers.email && !state.providers.apple }

    var body: some View {
        if !codes.isEmpty {
            CodesPage(codes: codes) { Task { await model.refresh() } }
        } else if state.setup, model.setupToken == nil {
            NoOwner()
        } else {
            Intro(
                id: state.setup ? "welcome" : "signin", mood: .hello, title: "Hi, I\u{2019}m Mochi", words: "I run your agents on your own machines.",
                error: tries.error, back: { model.forgetBroker() }
            ) {
                if state.providers.github {
                    Button("Continue with GitHub") { enter("github") }
                        .buttonStyle(Capsules.main.first)
                        .accessibilityIdentifier("github")
                }
                Button("Continue with a Passkey", action: passkey)
                    .buttonStyle((state.providers.github ? Capsules.bare : Capsules.main).first)
                    .accessibilityIdentifier(state.setup ? "claim-passkey" : "passkey-signin")
                Group {
                    if state.providers.email {
                        Button("Use Email Instead") { mailing = true }.accessibilityIdentifier("use-email")
                    }
                    if state.providers.apple {
                        Button("Continue with Apple") { enter("apple") }.accessibilityIdentifier("apple")
                    }
                    if needsCode {
                        Button("Use a Recovery Code") { recovering = true }.accessibilityIdentifier("use-recovery-code")
                    }
                }
                .buttonStyle(Capsules.bare.first)
            }
            .disabled(tries.busy)
            .sheet(isPresented: $mailing) { EmailSheet() }
            .sheet(isPresented: $recovering) { RecoverySheet() }
        }
    }

    private func passkey() {
        tries.run {
            if state.setup { codes = try await Passkeys.register(model: model, setupToken: model.setupToken) } else { try await Passkeys.signIn(model: model) }
            if codes.isEmpty { await model.refresh() }
        }
    }

    private func enter(_ provider: String) {
        tries.run {
            try await OAuth.signIn(provider, model: model, setup: model.setupToken)
            await model.refresh()
        }
    }
}

private struct NoOwner: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        Intro(
            id: "no-owner", mood: .hello, title: "No owner yet",
            words: "Whoever runs this server sets it up with its setup link. Run there, this prints the link again."
        ) {
            CommandBox(text: "mise run setup-link", copies: true, id: "setup-link-command")
            Button("Use Another Server") { model.forgetBroker() }.buttonStyle(Capsules.bare.first).accessibilityIdentifier("another-broker")
        }
    }
}

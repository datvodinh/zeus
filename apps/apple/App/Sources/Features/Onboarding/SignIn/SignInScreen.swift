import ClientKit
import DesignSystem
import SwiftUI

struct SignInScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var codes: [String] = []
    @State private var busy = false
    @State private var mailing = false
    @State private var recovering = false

    private var gate: Gate { nav.gate }

    var body: some View {
        ZStack {
            ground
            if !codes.isEmpty {
                CodesPage(codes: codes) { Task { await model.refresh() } }.opacity(gate.isOpen ? 0 : 1)
            } else if let state = gate.state {
                if state.setup, model.setupToken == nil {
                    NoOwner()
                } else {
                    SignInWindow(ways: ways(state), busy: busy, cancel: { WebAuth.cancel() })
                        .region(state.setup ? "welcome" : "signin")
                        .sheet(isPresented: $mailing) { EmailSheet() }
                        .sheet(isPresented: $recovering) { RecoverySheet() }
                }
            }
        }
    }

    private var ground: some View {
        ZStack {
            if gate.showsApp {
                Rectangle()
                    .fill(.ultraThinMaterial)
                    .opacity(gate.isOpen ? 0 : 1)
                    .animation(reduce ? .fade : .easeOut(duration: 0.62), value: gate.isOpen)
                    .transition(.identity)
            }
            ZStack {
                Theme.bg
                SoftLight()
                    .opacity(gate.moment == .out ? 0 : 1)
                    .animation(reduce ? .fade : .easeOut(duration: 1.2), value: gate.moment == .out)
            }
            .opacity(gate.isOpen ? 0 : 1)
            .animation(reduce ? .fade : .easeInOut(duration: 0.46), value: gate.isOpen)
        }
        .ignoresSafeArea()
        .accessibilityHidden(true)
    }

    private func ways(_ state: AuthState) -> [SignInWay] {
        let offers = state.providers
        var ways: [SignInWay] = []
        if offers.github { ways.append(SignInWay(id: "github", title: github, mark: "mark-github") { enter("github", waiting: true) }) }
        ways.append(SignInWay(id: state.setup ? "claim-passkey" : "passkey-signin", title: "Continue with a Passkey", go: passkey))
        if offers.email { ways.append(SignInWay(id: "use-email", title: "Use Email Instead") { mailing = true }) }
        if offers.apple { ways.append(SignInWay(id: "apple", title: "Continue with Apple") { enter("apple") }) }
        if !state.setup, !offers.email, !offers.apple { ways.append(SignInWay(id: "use-recovery-code", title: "Use a Recovery Code") { recovering = true }) }
        return ways
    }

    /// The broker names the account when nobody linked it: "the GitHub account sam isn't linked to …".
    private var github: String {
        gate.moment == .fails && gate.error.hasPrefix("the GitHub account ") ? "Use Another GitHub Account" : "Continue with GitHub"
    }

    private func passkey() {
        let first = model.authState?.setup == true
        tries {
            if first { codes = try await Passkeys.register(model: model, setupToken: model.setupToken) } else { try await Passkeys.signIn(model: model) }
            if codes.isEmpty { await model.refresh() }
        }
    }

    private func enter(_ provider: String, waiting: Bool = false) {
        tries(waiting: waiting) {
            try await OAuth.signIn(provider, model: model, setup: model.setupToken)
            await model.refresh()
        }
    }

    private func tries(waiting: Bool = false, _ send: @escaping @MainActor () async throws -> Void) {
        guard !busy, gate.asks else { return }
        busy = true
        gate.tries(waiting: waiting)
        Task {
            defer { busy = false }
            do {
                try await send()
                guard codes.isEmpty, case .signedOut = model.phase else { return }
                await refuses(model.error.isEmpty ? "Try again." : model.error)
            } catch {
                if error.isCancel { gate.rests() } else { await refuses(error.localizedDescription) }
            }
        }
    }

    private func refuses(_ words: String) async {
        await WebAuth.closes()
        gate.fails(words)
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

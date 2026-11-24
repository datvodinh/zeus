import ClientKit
import SwiftUI

/// Centered first-run page: big title, content, and a footer of pills.
struct OnboardingPage<Content: View, Foot: View>: View {
    var title = ""
    var id: String
    @ViewBuilder let content: Content
    @ViewBuilder let foot: Foot

    var body: some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: 20) {
                    if !title.isEmpty { Text(title).font(.largeTitle.weight(.bold)) }
                    content
                }
                .padding(24)
                .frame(maxWidth: 520, alignment: .leading)
                .frame(maxWidth: .infinity)
            }
            HStack(spacing: 10) { foot }
                .padding(20)
                .frame(maxWidth: 520)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Theme.bg)
        .accessibilityIdentifier(id)
    }
}

/// Which broker this app talks to (the setup link fills it in).
struct BrokerScreen: View {
    @Environment(AppModel.self) private var model
    @State private var text = ""
    @State private var busy = false

    var body: some View {
        OnboardingPage(title: "Connect", id: "broker") {
            TextField("Broker address", text: $text, prompt: Text("https://"))
                .textContentType(.URL)
                .autocorrectionDisabled()
                #if os(iOS)
                .textInputAutocapitalization(.never)
                .keyboardType(.URL)
                #endif
                .padding(14)
                .background(RoundedRectangle(cornerRadius: Theme.radiusControl).fill(Theme.surface2))
                .onSubmit(go)
                .accessibilityIdentifier("broker-url")
            if !model.error.isEmpty {
                Text(model.error).foregroundStyle(Theme.danger).accessibilityIdentifier("error")
            }
        } foot: {
            Spacer()
            Button("Continue", action: go)
                .buttonStyle(.pillPrimaryLarge)
                .disabled(busy || url == nil)
                .accessibilityIdentifier("broker-continue")
        }
        .onAppear { if text.isEmpty { text = model.broker?.absoluteString ?? "" } }
    }

    private var url: URL? {
        var s = text.trimmingCharacters(in: .whitespaces)
        if !s.contains("://") { s = "https://" + s }
        guard let u = URL(string: s), u.host() != nil else { return nil }
        return u
    }

    private func go() {
        guard let url else { return }
        busy = true
        model.error = ""
        Task {
            await model.use(broker: url)
            busy = false
        }
    }
}

struct WelcomeScreen: View {
    let next: () -> Void

    var body: some View {
        OnboardingPage(id: "welcome") {
            Text(Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? "")
                .font(.system(size: 44, weight: .heavy))
                .frame(maxWidth: .infinity)
                .padding(.top, 110)
        } foot: {
            Spacer()
            Button("Continue", action: next).buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("welcome-continue")
        }
    }
}

/// Sign In: Apple, GitHub, or an email code; the passkey comes after as the second factor.
struct SignInScreen: View {
    @Environment(AppModel.self) private var model
    let state: AuthState
    @State private var welcome = true
    @State private var email = ""
    @State private var sent = false
    @State private var code = ""
    @State private var err = ""
    @State private var busy = false

    var body: some View {
        if state.setup, welcome, err.isEmpty, model.setupToken != nil {
            WelcomeScreen { welcome = false }
        } else {
            form
        }
    }

    private var form: some View {
        OnboardingPage(title: "Sign In", id: "signin") {
            VStack(spacing: 10) {
                if !sent {
                    if state.providers.apple {
                        Button { provider("apple") } label: { Label("Sign in with Apple", systemImage: "apple.logo").frame(maxWidth: .infinity) }
                            .buttonStyle(.pillPrimaryLarge)
                            .accessibilityIdentifier("apple")
                    }
                    if state.providers.github {
                        Button { provider("github") } label: { Text("Continue with GitHub").frame(maxWidth: .infinity) }
                            .buttonStyle(.pillLarge)
                            .accessibilityIdentifier("github")
                    }
                    TextField("Email address", text: $email)
                        .textContentType(.emailAddress)
                        .autocorrectionDisabled()
                        #if os(iOS)
                        .textInputAutocapitalization(.never)
                        .keyboardType(.emailAddress)
                        #endif
                        .padding(14)
                        .background(RoundedRectangle(cornerRadius: Theme.radiusControl).fill(Theme.surface2))
                        .padding(.top, state.providers.apple || state.providers.github ? 10 : 0)
                        .onSubmit { if email.contains("@") { start() } }
                        .accessibilityIdentifier("email")
                } else {
                    Text(email).foregroundStyle(Theme.text2)
                    TextField("Code", text: $code)
                        .textContentType(.oneTimeCode)
                        #if os(iOS)
                        .keyboardType(.numberPad)
                        #endif
                        .font(.system(.title3, design: .monospaced))
                        .multilineTextAlignment(.center)
                        .padding(14)
                        .background(RoundedRectangle(cornerRadius: Theme.radiusControl).fill(Theme.surface2))
                        .onChange(of: code) { _, v in code = String(v.filter(\.isNumber).prefix(6)) }
                        .onSubmit(finish)
                        .accessibilityIdentifier("code")
                }
                if !err.isEmpty {
                    Text(err).foregroundStyle(Theme.danger).accessibilityIdentifier("error")
                }
            }
            .padding(.top, 30)
        } foot: {
            if sent {
                Button("Back") { sent = false; code = "" }.buttonStyle(.pillLarge)
            } else if state.setup, model.setupToken != nil {
                Button("Back") { welcome = true }.buttonStyle(.pillLarge)
            } else {
                Button("Other Broker") { model.forgetBroker() }.buttonStyle(.pillLarge)
            }
            Spacer()
            if sent {
                Button("Sign In", action: finish)
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy || code.count < 6)
                    .accessibilityIdentifier("email-finish")
            } else {
                Button("Continue with Email", action: start)
                    .buttonStyle(.pillLarge)
                    .disabled(busy || !email.contains("@"))
                    .accessibilityIdentifier("email-start")
            }
        }
    }

    private func run(_ f: @escaping () async throws -> Void) {
        busy = true
        err = ""
        Task {
            do { try await f() } catch { err = error.localizedDescription }
            busy = false
        }
    }

    private func start() {
        run {
            try await model.auth?.emailStart(email.trimmingCharacters(in: .whitespaces), setupToken: model.setupToken)
            sent = true
        }
    }

    private func finish() {
        run {
            _ = try await model.auth?.emailFinish(email.trimmingCharacters(in: .whitespaces), code: code)
            await model.refresh()
        }
    }

    private func provider(_ p: String) {
        run {
            try await OAuth.signIn(p, model: model, setup: model.setupToken)
            await model.refresh()
        }
    }
}

/// The second factor after a provider sign-in, when the owner has a passkey; or a recovery code.
struct PasskeyStepScreen: View {
    @Environment(AppModel.self) private var model
    @State private var recover = false
    @State private var code = ""
    @State private var err = ""

    var body: some View {
        OnboardingPage(title: "Confirm It’s You", id: "passkey") {
            if recover {
                TextField("Recovery code", text: $code)
                    .font(.system(.body, design: .monospaced))
                    .autocorrectionDisabled()
                    .padding(14)
                    .background(RoundedRectangle(cornerRadius: Theme.radiusControl).fill(Theme.surface2))
                    .accessibilityIdentifier("recovery-code")
            }
            if !err.isEmpty { Text(err).foregroundStyle(Theme.danger).accessibilityIdentifier("error") }
        } foot: {
            Button(recover ? "Use Passkey" : "Use Recovery Code") { recover.toggle() }.buttonStyle(.pillLarge)
            Spacer()
            Button("Continue") {
                err = ""
                Task {
                    do {
                        if recover { try await model.auth?.recover(code.trimmingCharacters(in: .whitespaces)) } else { try await Passkeys.signIn(model: model) }
                        await model.refresh()
                    } catch {
                        err = error.localizedDescription
                    }
                }
            }
            .buttonStyle(.pillPrimaryLarge)
            .accessibilityIdentifier("passkey-go")
        }
    }
}

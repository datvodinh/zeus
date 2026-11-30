import ClientKit
import DesignSystem
import SwiftUI

/// A first-run page as on the boards. iPhone: back and skip on the glass, a large title, groups, then full-width
/// buttons 50 pt above the bottom edge; iPad keeps that in a centered column. Mac: a centered column with Back on the
/// left of the footer.
struct OnboardingPage<Content: View, Foot: View>: View {
    var title = ""
    var id: String
    var back: (() -> Void)?
    var skip: String = ""
    var onSkip: (() -> Void)?
    /// Skip as plain words in the nav row's right slot, with no glass (Connect AI).
    var plainSkip = false
    /// The title as a 17 pt semibold line centred in the nav row, with the list just under it (as on Agents).
    var inline = false
    /// The foot pinned over the scrolling page, 16 from the sides and 38 above the screen's bottom (Pair a Computer).
    var pinned = false
    @ViewBuilder let content: Content
    @ViewBuilder let foot: Foot
    #if os(iOS)
    @Environment(\.horizontalSizeClass) private var size
    private var column: CGFloat { size == .regular ? 480 : .infinity }
    private var centered: Bool { size == .regular }
    #else
    private var column: CGFloat { 464 }
    private var centered: Bool { false }
    #endif

    var body: some View {
        VStack(spacing: 0) {
            if !Theme.mac, inline || back != nil || onSkip != nil {
                ZStack {
                    if inline {
                        Text(title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                            .padding(.horizontal, 64)
                            .accessibilityAddTraits(.isHeader)
                    }
                    HStack {
                        if let back {
                            Button(action: back) {
                                Image(systemName: "chevron.left").font(.scaled(size: 18, weight: .medium)).frame(width: 44, height: 44)
                            }
                            .buttonStyle(.plain)
                            .glassEffect(.regular.interactive(), in: .circle)
                            .accessibilityLabel("Back")
                            .accessibilityIdentifier("back")
                        }
                        Spacer()
                        if let onSkip, plainSkip {
                            Button(action: onSkip) {
                                Text(skip).font(.scaled(size: 17)).foregroundStyle(Theme.text2).padding(.horizontal, 4).frame(height: 44)
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("skip")
                        } else if let onSkip {
                            Button(action: onSkip) {
                                Text(skip).font(.scaled(size: 17, weight: .medium)).padding(.horizontal, 18).frame(height: 44)
                            }
                            .buttonStyle(.plain)
                            .glassEffect(.regular.interactive(), in: .capsule)
                            .accessibilityIdentifier("skip")
                        }
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .frame(height: 54)
                .frame(maxWidth: column)
            }
            ScrollView {
                VStack(alignment: .leading, spacing: Theme.S.section) {
                    if !title.isEmpty, !inline || Theme.mac {
                        Text(title)
                            .font(Theme.mac ? .scaled(size: 26, weight: .bold) : Theme.F.largeTitle)
                            .tracking(Theme.mac ? 0 : 0.37)
                            .padding(.horizontal, Theme.mac ? 4 : 0)
                            .padding(.top, Theme.mac ? 36 : (back == nil && onSkip == nil ? 54 : 2))
                            .padding(.bottom, Theme.mac ? 0 : -6)
                    }
                    content
                }
                .padding(.top, inline && !Theme.mac ? 4 : 0)
                .padding(.horizontal, Theme.S.edge)
                .frame(maxWidth: column, alignment: .leading)
                .frame(maxWidth: .infinity)
                .modifier(MiddleThird(on: centered))
            }
            .scrollBounceBehavior(.basedOnSize)
            .modifier(PinnedFoot(on: pinned, column: column) { foot })
            if pinned {
                EmptyView()
            } else if Theme.mac {
                HStack(spacing: 10) {
                    if let back { Button("Back", action: back).buttonStyle(.pillLarge).accessibilityIdentifier("back") }
                    Spacer()
                    if let onSkip { Button(skip, action: onSkip).buttonStyle(.pillLarge).accessibilityIdentifier("skip") }
                    foot
                }
                .padding(20)
            } else {
                BottomBar { foot }.frame(maxWidth: column)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Theme.bg.ignoresSafeArea())
        .region(id)
    }
}

/// A foot that stays put while the page scrolls under its soft edge.
private struct PinnedFoot<Foot: View>: ViewModifier {
    let on: Bool
    let column: CGFloat
    @ViewBuilder let foot: Foot

    func body(content: Content) -> some View {
        if on {
            content
                .safeAreaBar(edge: .bottom, spacing: 0) {
                    VStack(spacing: 12) { foot }
                        .padding(.horizontal, Theme.S.edge)
                        .padding(.top, 8)
                        .padding(.bottom, 38)
                        .frame(maxWidth: column)
                }
                .ignoresSafeArea(.container, edges: .bottom)
        } else {
            content
        }
    }
}

/// iPad onboarding pages sit in the middle of the screen rather than hugging the top.
private struct MiddleThird: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        if on {
            content.containerRelativeFrame(.vertical, alignment: .center) { h, _ in h * 0.8 }
        } else {
            content
        }
    }
}

extension OnboardingPage where Foot == EmptyView {
    init(title: String = "", id: String, back: (() -> Void)? = nil, skip: String = "", onSkip: (() -> Void)? = nil,
         @ViewBuilder content: () -> Content) {
        self.title = title
        self.id = id
        self.back = back
        self.skip = skip
        self.onSkip = onSkip
        self.content = content()
        foot = EmptyView()
    }
}

/// One text field in a group row, as the boards draw inputs.
struct FieldCell: View {
    let placeholder: String
    @Binding var text: String
    var mono = false
    var secure = false
    var center = false

    var body: some View {
        Group {
            if secure {
                SecureField("", text: $text, prompt: Text(placeholder).foregroundStyle(Theme.text3))
            } else {
                TextField("", text: $text, prompt: Text(placeholder).foregroundStyle(Theme.text3))
            }
        }
        .textFieldStyle(.plain)
        .font(mono ? Theme.F.monoBody : Theme.F.body)
        .multilineTextAlignment(center ? .center : .leading)
        .autocorrectionDisabled()
        .accessibilityLabel(placeholder)
        .padding(.horizontal, Theme.S.cell)
        .frame(minHeight: Theme.S.cellHeight)
    }
}

/// Which broker this app talks to (the setup link fills it in).
struct BrokerScreen: View {
    @Environment(AppModel.self) private var model
    @State private var text = ""
    @State private var busy = false

    var body: some View {
        OnboardingPage(title: "Server", id: "broker") {
            Group2 {
                FieldCell(placeholder: "https://", text: $text)
                    .textContentType(.URL)
                    #if os(iOS)
                    .textInputAutocapitalization(.never)
                    .keyboardType(.URL)
                    #endif
                    .onSubmit(go)
                    .accessibilityIdentifier("broker-url")
            }
            if !model.error.isEmpty {
                Text(model.error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16)
                    .accessibilityIdentifier("error")
            }
        } foot: {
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
        VStack(spacing: 0) {
            Spacer()
            Mochi(state: .hello, size: CGFloat(280).grown, entrance: true)
            Text("Welcome to \(Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? "")")
                .font(.scaled(size: 30, weight: .semibold))
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .padding(.top, 18)
            Button(action: next) {
                Text("Get Started")
                    .font(.scaled(size: 17, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 24)
                    .frame(height: 50)
                    .glassEffect(.regular.tint(Color.white.opacity(0.17)).interactive(), in: .capsule)
            }
            .buttonStyle(.plain)
            .padding(.top, 24)
            .accessibilityIdentifier("welcome-continue")
            Spacer()
        }
        .padding(.horizontal, 32)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .region("welcome")
    }
}

/// Sign In: Apple, GitHub, or an email code, with the passkey after as the second factor; or the passkey (or a
/// recovery code) alone, for an owner who signed up with only a passkey.
struct SignInScreen: View {
    @Environment(AppModel.self) private var model
    let state: AuthState
    @State private var welcome = true
    @State private var step = 0
    @State private var email = ""
    @State private var code = ""
    @State private var err = ""
    @State private var busy = false
    @State private var passkey = false

    private var providers: Bool { state.providers.apple || state.providers.github }

    var body: some View {
        if state.setup, welcome, err.isEmpty, model.setupToken != nil {
            WelcomeScreen { welcome = false }
        } else if passkey {
            PasskeyStepScreen(back: { passkey = false })
        } else {
            form
        }
    }

    /// 0: the provider buttons; 1: the email address; 2: the code that was mailed.
    private var current: Int { step == 0 && !providers ? 1 : step }

    private var backAction: (() -> Void)? {
        if current == 2 { return { step = 1; code = "" } }
        if current == 1, providers { return { step = 0 } }
        if state.setup, model.setupToken != nil { return { welcome = true } }
        return { model.forgetBroker() }
    }

    private var form: some View {
        OnboardingPage(title: "Sign In", id: "signin", back: backAction, inline: true) {
            if current == 1 {
                Group2 {
                    FieldCell(placeholder: "Email address", text: $email)
                        .textContentType(.emailAddress)
                        #if os(iOS)
                        .textInputAutocapitalization(.never)
                        .keyboardType(.emailAddress)
                        #endif
                        .onSubmit { if email.contains("@") { start() } }
                        .accessibilityIdentifier("email")
                }
            } else if current == 2 {
                Group2 {
                    FieldCell(placeholder: "Code", text: $code, mono: true)
                        .textContentType(.oneTimeCode)
                        #if os(iOS)
                        .keyboardType(.numberPad)
                        #endif
                        .onChange(of: code) { _, v in code = String(v.filter(\.isNumber).prefix(6)) }
                        .onSubmit(finish)
                        .accessibilityIdentifier("code")
                }
                Text(email).font(Theme.F.footnote).foregroundStyle(Theme.text2).padding(.leading, Theme.mac ? 4 : 16).padding(.top, -14)
            }
            if !err.isEmpty {
                Text(err).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 16).accessibilityIdentifier("error")
            }
        } foot: {
            switch current {
            case 0:
                if state.providers.apple {
                    Button { provider("apple") } label: { Label("Sign in with Apple", systemImage: "apple.logo") }
                        .buttonStyle(.pillPrimaryLarge)
                        .accessibilityIdentifier("apple")
                }
                if state.providers.github {
                    Button("Continue with GitHub") { provider("github") }
                        .buttonStyle(.pillLarge)
                        .accessibilityIdentifier("github")
                }
                Button("Continue with Email") { step = 1 }
                    .buttonStyle(.pillLarge)
                    .accessibilityIdentifier("email-option")
                passkeyOption
            case 1:
                Button("Continue", action: start)
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy || !email.contains("@"))
                    .accessibilityIdentifier("email-start")
                if !providers { passkeyOption }
            default:
                Button("Sign In", action: finish)
                    .buttonStyle(.pillPrimaryLarge)
                    .disabled(busy || code.count < 6)
                    .accessibilityIdentifier("email-finish")
            }
        }
    }

    @ViewBuilder
    private var passkeyOption: some View {
        if !state.setup {
            Button("Sign In with Passkey") { passkey = true }
                .buttonStyle(.pillLarge)
                .accessibilityIdentifier("passkey-option")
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
            step = 2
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
    /// Set when the passkey is the first factor (from Sign In), not the second.
    var back: (() -> Void)?

    private var backAction: (() -> Void)? {
        recover ? { recover = false } : back
    }

    var body: some View {
        OnboardingPage(id: "passkey", back: backAction) {
            VStack(spacing: 14) {
                Image(systemName: recover ? "key" : "person")
                    .font(.scaled(size: 30, weight: .regular))
                    .frame(width: 84, height: 84)
                    .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.bg3))
                Text(recover ? "Recovery Code" : "Confirm It’s You").font(Theme.F.title1)
                if let e = model.authState?.email, !e.isEmpty {
                    Text(e).font(Theme.F.sub).foregroundStyle(Theme.text2)
                }
            }
            .frame(maxWidth: .infinity)
            .padding(.top, recover ? 40 : (Theme.mac ? 80 : 220))
            if recover {
                Group2 {
                    FieldCell(placeholder: "Recovery code", text: $code, mono: true, center: true)
                        .autocorrectionDisabled()
                        #if os(iOS)
                        .textInputAutocapitalization(.never)
                        #endif
                        .accessibilityIdentifier("recovery-code")
                }
            }
            if !err.isEmpty {
                Text(err).font(Theme.F.footnote).foregroundStyle(Theme.danger).frame(maxWidth: .infinity).accessibilityIdentifier("error")
            }
        } foot: {
            if !recover {
                Button("Use Recovery Code") { recover = true }.buttonStyle(.pillLarge)
            }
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

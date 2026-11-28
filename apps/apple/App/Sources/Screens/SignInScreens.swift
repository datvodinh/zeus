import ClientKit
import CoreFFI
import SwiftUI
#if os(iOS)
import UIKit
#endif

typealias Login = Protocol_V1_Login
typealias LoginMethod = Protocol_V1_LoginMethod
typealias ModelInfo = Protocol_V1_ModelInfo

/// The harnesses in the order Agents lists them (design system 36).
let harnessOrder = ["claude-code", "codex", "opencode", "grok-build", "gemini-cli", "computer-use"]

enum SignIn {
    static func id(_ harness: String) -> String { "login:\(harness)" }
    /// The harness of a shared sign-in item ("login:codex"); nil for one computer's own ("login:codex:<machine>").
    static func shared(_ item: String) -> String? {
        let parts = item.split(separator: ":")
        return parts.count == 2 && parts[0] == "login" ? String(parts[1]) : nil
    }

    /// The plan as the account calls it: "ChatGPT Plus", "Claude Max", or the subscription's name.
    static func plan(_ l: Login) -> String {
        let p = l.plan.isEmpty ? "" : " " + l.plan.prefix(1).uppercased() + l.plan.dropFirst()
        switch l.harness {
        case "codex", "opencode": return "ChatGPT" + p
        case "claude-code": return p.isEmpty ? "Claude subscription" : "Claude" + p
        case "grok-build": return p.isEmpty ? "Grok" : "Grok" + p
        default: return Fmt.harness(l.harness)
        }
    }

    /// Who the harness signs in with, for "<who> signed you out" and "Waiting for <who>".
    static func vendor(_ harness: String) -> String {
        ["codex": "ChatGPT", "opencode": "ChatGPT", "claude-code": "Claude", "grok-build": "Grok", "gemini-cli": "Google",
         "computer-use": "Anthropic"][harness] ?? Fmt.harness(harness)
    }

    static func providerName(_ p: String) -> String {
        ["anthropic": "Anthropic", "openai": "OpenAI", "opencode": "OpenCode", "google": "Google", "xai": "xAI",
         "openrouter": "OpenRouter"][p.lowercased()] ?? p
    }

    static func signedIn(_ l: Login?) -> Bool { l?.state == "ok" }
    /// What a signed-in harness runs on: its plan, or the key's provider.
    static func summary(_ l: Login) -> String {
        l.kind == "api_key" ? "\(providerName(l.methods.first { $0.kind == "api_key" }?.provider ?? "")) API key" : plan(l)
    }
    /// Threads across the projects this app has open that wait on this sign-in.
    @MainActor static func waiting(_ harness: String, _ model: AppModel, _ client: Client) -> Int {
        model.projects.reduce(0) { n, p in n + client.threads(p.id).filter { $0.state == "needs_you" && $0.signIn == id(harness) }.count }
    }
    static func usage(_ harness: String, _ us: [UsageVm]) -> UsageVm? { us.first { $0.login.hasPrefix("\(harness):subscription") } }
    static func ago(_ ms: Int64) -> String { Fmt.age(ms) == "now" ? "just now" : "\(Fmt.age(ms)) ago" }
    static func expired(_ l: Login?) -> Bool { l?.state == "expired" || l?.state == "refused" }
}

/// Machines › Agents on iPhone: a row per harness with its sign-in (design system 36).
struct HarnessRows: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let usage = client.fleet().usage
        Group2 {
            ForEach(Array(harnessOrder.enumerated()), id: \.element) { i, h in
                if i > 0 { Sep() }
                let l = client.logins[h]
                Button { nav.open(.harness(h)) } label: {
                    HStack(spacing: 14) {
                        VStack(alignment: .leading, spacing: 1) {
                            Text(Fmt.harness(h)).font(Theme.F.body).foregroundStyle(Theme.text)
                            subtitle(h, l, usage)
                                .font(Theme.F.sub)
                                .lineLimit(1)
                        }
                        .padding(.vertical, 10)
                        Spacer(minLength: 8)
                        Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                    }
                    .padding(.horizontal, Theme.S.cell)
                    .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight, alignment: .leading)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("harness-row-\(h)")
            }
        }
        .region("harness-list")
        .task { _ = try? await client.loadLogins() }
    }

    @ViewBuilder
    private func subtitle(_ h: String, _ l: Login?, _ usage: [UsageVm]) -> some View {
        if SignIn.expired(l) {
            HStack(spacing: 6) {
                Image(systemName: "square.fill").font(.scaled(size: 8))
                Text("Sign in again").fontWeight(.semibold)
            }
            .foregroundStyle(Theme.text)
        } else if let l, l.state == "ok", l.kind == "api_key" {
            Text(SignIn.summary(l)).foregroundStyle(Theme.text2)
        } else if let l, l.state == "ok" {
            if let u = SignIn.usage(h, usage) {
                Text("\(SignIn.plan(l)) \u{00B7} \(Text(verbatim: "\(Int((u.utilization * 100).rounded()))%").font(Theme.mono(14))) used")
                    .foregroundStyle(Theme.text2)
            } else {
                Text(SignIn.plan(l)).foregroundStyle(Theme.text2)
            }
        } else {
            Text(l?.state == "signing_in" ? "Signing in" : "Not signed in").foregroundStyle(Theme.text2)
        }
    }
}

/// "✓ Signed in": the small check, then the words.
struct SignedInMark: View {
    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: "checkmark").font(.scaled(size: 13, weight: .semibold))
            Text("Signed in")
        }
        .font(.scaled(size: 16))
        .foregroundStyle(Theme.text2)
        .accessibilityElement(children: .combine)
    }
}

/// One harness: its sign-in, the model its threads start on, its API key, Sign Out (design system 36), in the grouped
/// list of Agents and Machines (component 13).
struct HarnessScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let harness: String
    @State private var signingIn = false
    @State private var picking = false
    @State private var agents: [Agent] = []
    @State private var confirmOut = false

    var body: some View {
        let l = client.logins[harness]
        let agent = agents.first { $0.harness == harness }
        ScrollView {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                if SignIn.signedIn(l), let l {
                    Group2 {
                        Cell(SignIn.summary(l), sub: l.account) { SignedInMark() }
                            .accessibilityElement(children: .combine)
                            .accessibilityIdentifier("signed-in")
                        if let u = SignIn.usage(harness, client.fleet().usage) {
                            Sep()
                            usageRow(u)
                        }
                        Sep()
                        Cell("Works on", value: "Every computer")
                        if harness == "claude-code", l.expiresMs > 0 {
                            Sep()
                            Cell("Ends", value: Fmt.date(l.expiresMs).formatted(date: .abbreviated, time: .omitted))
                        }
                    }
                } else {
                    VStack(spacing: 16) {
                        Group2 {
                            if SignIn.expired(l) {
                                signedOut
                            } else {
                                Cell(l?.state == "signing_in" ? "Signing in" : "Not signed in")
                                    .accessibilityElement(children: .combine)
                                    .accessibilityIdentifier("not-signed-in")
                            }
                        }
                        Button(SignIn.expired(l) ? "Sign In Again" : "Sign In") { signingIn = true }
                            .buttonStyle(.pillPrimaryLarge)
                            .accessibilityIdentifier("sign-in")
                    }
                }
                if harness != "computer-use" {
                    Group2 {
                        Cell("Model", value: Fmt.model(agent?.model ?? ""), action: { picking = true })
                            .accessibilityIdentifier("harness-model")
                        Sep()
                        Cell("API key", value: hasKey(l) ? "Set" : "Off", action: { nav.open(.credentials) })
                    }
                }
                if SignIn.signedIn(l), l?.kind == "subscription" {
                    Group2 {
                        Button { confirmOut = true } label: {
                            Text("Sign Out").font(Theme.F.body).foregroundStyle(Theme.danger)
                                .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight)
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("sign-out-harness")
                    }
                }
            }
            .padding(.top, 4)
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 120)
        }
        .screen()
        .navigationTitle(Fmt.harness(harness))
        .inlineTitle()
        .region("harness")
        .task(id: harness) {
            _ = try? await client.loadLogins()
            agents = await loadAgents(client)
        }
        .task(id: "fleet") { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
        .sheet(isPresented: $signingIn) {
            SignInSheet(harness: harness)
        }
        .sheet(isPresented: $picking) {
            ModelPicker(harness: harness, selected: agent?.model ?? "") { m in
                Task {
                    var a = agent ?? Agent()
                    a.harness = harness
                    a.model = m
                    if await model.run(.agentSet(.with { $0.agent = a })) != nil { agents = await loadAgents(client) }
                }
            }
        }
        .confirmationDialog("Sign out of \(SignIn.vendor(harness))?", isPresented: $confirmOut, titleVisibility: .visible) {
            Button("Sign Out", role: .destructive) {
                Task { try? await client.endLogin(SignIn.id(harness)) }
            }
        } message: {
            Text("Threads running on it pause until you sign in again.")
        }
    }

    /// "Used" with the percent and the reset time in mono, over the bar.
    private func usageRow(_ u: UsageVm) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text("Used").font(Theme.F.body).foregroundStyle(Theme.text)
                Spacer()
                let pct = Text(verbatim: "\(Int((u.utilization * 100).rounded()))%").font(Theme.mono(16))
                Group {
                    if u.resetsMs > 0 {
                        Text("\(pct) \u{00B7} resets \(Text(verbatim: Fmt.clock(u.resetsMs)).font(Theme.mono(16)))")
                    } else {
                        pct
                    }
                }
                .font(Theme.F.sub).foregroundStyle(Theme.text2)
            }
            GeometryReader { g in
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.fill)
                    Capsule().fill(Theme.text).frame(width: g.size.width * min(1, max(0, u.utilization)))
                }
            }
            .frame(height: 4)
        }
        .padding(.horizontal, Theme.S.cell)
        .padding(.vertical, 12)
        .frame(minHeight: Theme.S.cellHeight)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("meter")
    }

    private var signedOut: some View {
        let waiting = SignIn.waiting(harness, model, client)
        return VStack(alignment: .leading, spacing: 1) {
            HStack(spacing: 6) {
                Image(systemName: "square.fill").font(.scaled(size: 9))
                Text("\(SignIn.vendor(harness)) signed you out").font(Theme.F.headline)
            }
            .foregroundStyle(Theme.text)
            if waiting > 0 {
                Text(waiting == 1 ? "1 thread is waiting" : "\(waiting) threads are waiting")
                    .font(Theme.F.sub).foregroundStyle(Theme.text2)
            }
        }
        .padding(.vertical, 10)
        .padding(.horizontal, Theme.S.cell)
        .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight, alignment: .leading)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("signed-out")
    }

    private func hasKey(_ l: Login?) -> Bool { l?.kind == "api_key" && l?.state == "ok" }
}

/// A question panel's option row (design system 29), here to pick how to sign in.
struct OptionRow: View {
    let title: String
    var detail = ""
    var recommended = false
    var chevron = false
    var fill: Color = .clear
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(alignment: chevron ? .center : .top, spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.scaled(size: 19, weight: .semibold)).foregroundStyle(Theme.text)
                    if !detail.isEmpty {
                        Text(detail).font(.scaled(size: 16)).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if recommended {
                    Text("Recommended").font(.scaled(size: 14, weight: .medium)).foregroundStyle(Theme.text2).padding(.top, 3)
                }
                if chevron {
                    Image(systemName: "chevron.right").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text3)
                }
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .frame(minHeight: 56)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(recommended ? Theme.bg3 : fill))
            .contentShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
        }
        .buttonStyle(RowPress())
    }
}

/// The pulse dot of a status line that waits.
struct PulseDot: View {
    @State private var on = false

    var body: some View {
        Circle().fill(Theme.text2).frame(width: 7, height: 7)
            .opacity(on ? 0.3 : 1)
            .animation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true), value: on)
            .onAppear { on = true }
    }
}

/// Signing in to one harness, the way its CLI does, in one 548 pt sheet whose steps change in place
/// (design system 35): how, then the code or page the CLI shows, a key, done, or no computer online.
struct SignInSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL
    let harness: String
    var method: String?

    enum Step: Equatable { case loading, pick, provider(String), running, key, done, offline, failed(String) }

    @State private var step = Step.loading
    @State private var chosen: LoginMethod?
    @State private var opened = false
    @State private var pasted = ""
    #if os(iOS)
    @State private var clipboard = false
    #else
    @State private var clipboard = true
    #endif
    @State private var busy = false
    @State private var now = Date()
    @FocusState private var typing: Bool

    private var id: String { SignIn.id(harness) }
    private var login: Login? { client.logins[harness] }
    private var live: Protocol_V1_LoginStep? { client.loginSteps[id] }

    var body: some View {
        VStack(spacing: 0) {
            header
            Text(command)
                .font(Theme.mono(15))
                .foregroundStyle(Theme.text3)
                .lineLimit(1)
                .frame(height: 20)
                .padding(.top, -6)
                .accessibilityIdentifier("sign-in-command")
            VStack(spacing: 10) { content }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .animation(.easeInOut(duration: 0.2), value: step)
            statusLine
                .frame(height: 22)
                .padding(.bottom, 12)
            button
                .frame(height: 50)
        }
        .padding(.horizontal, 16)
        .padding(.top, 10)
        .padding(.bottom, 30)
        .ignoresSafeArea(.container, edges: .bottom)
        .presentationDetents([.height(548)])
        .presentationDragIndicator(.visible)
        .presentationBackground(.regularMaterial)
        .region("sign-in-sheet")
        .task { await begin() }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task(id: "tick") {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(1))
                now = Date()
            }
        }
        .onChange(of: live?.kind ?? "") { _, k in follow(k) }
        .onDisappear {
            if step == .running { Task { await client.cancelLogin(id) } }
        }
    }

    /// What the CLI runs at this step: the chosen way's command, the key's variable, or the CLI's sign-in command
    /// while you pick ("codex login", "opencode auth login").
    private var command: String {
        if let c = chosen, !c.command.isEmpty { return c.command }
        if chosen?.kind == "api_key" { return keyEnv }
        let base = login?.methods.first { !$0.command.isEmpty }?.command ?? ""
        return base.components(separatedBy: " --").first ?? base
    }

    private var keyEnv: String {
        ["anthropic": "ANTHROPIC_API_KEY", "openai": "OPENAI_API_KEY", "google": "GEMINI_API_KEY", "xai": "XAI_API_KEY"][chosen?.provider ?? ""]
            ?? "API key"
    }

    private var title: String {
        if chosen?.kind == "api_key" { return "Add \(articled(SignIn.providerName(chosen?.provider ?? ""))) API Key" }
        return "Sign In to \(Fmt.harness(harness))"
    }

    private func articled(_ w: String) -> String { "AEIOU".contains(w.prefix(1)) ? "an \(w)" : "a \(w)" }

    private var header: some View {
        HStack {
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityIdentifier("sign-in-close")
            Spacer()
            Text(title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
            Spacer()
            Color.clear.frame(width: 44, height: 44)
        }
        .padding(.top, 6)
    }

    @ViewBuilder
    private var content: some View {
        switch step {
        case .loading:
            ProgressView().tint(Theme.text2)
        case .pick:
            picker
        case .provider(let p):
            Well(padding: EdgeInsets(top: 8, leading: 8, bottom: 8, trailing: 8)) {
                VStack(spacing: 0) {
                    ForEach(providers(login?.methods ?? []).first { $0.id == p }?.methods ?? [], id: \.id) { m in
                        OptionRow(title: m.kind == "api_key" ? "API key" : m.label, detail: detail(m), recommended: m.kind == "subscription") { choose(m) }
                            .accessibilityIdentifier("sign-in-method")
                    }
                }
            }
        case .running:
            running
        case .key:
            Well(padding: EdgeInsets(top: 0, leading: 18, bottom: 0, trailing: 12)) {
                HStack(spacing: 12) {
                    ZStack(alignment: .leading) {
                        TextField("", text: $pasted, prompt: Text(keyHint).foregroundStyle(Theme.text3))
                            .font(Theme.mono(17))
                            .foregroundStyle(Theme.text)
                            .autocorrectionDisabled()
                            #if os(iOS)
                            .textInputAutocapitalization(.never)
                            #endif
                            .focused($typing)
                            .opacity(typing || pasted.isEmpty ? 1 : 0)
                            .accessibilityIdentifier("key-input")
                        if !typing, !pasted.isEmpty {
                            Text(verbatim: "\u{2022}\u{2022}\u{2022}\u{2022}\u{2022}\u{2022}" + String(pasted.suffix(4)))
                                .font(Theme.mono(17))
                                .foregroundStyle(Theme.text)
                                .lineLimit(1)
                                .allowsHitTesting(false)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    pasteButton
                }
                .frame(minHeight: 68)
            }
            .region("key-field")
        case .done:
            VStack(spacing: 12) {
                Mochi(state: .hello, size: 150, entrance: true)
                Text(login.map { $0.kind == "api_key" ? "Key saved" : "Signed in to \(SignIn.plan($0))" } ?? "Signed in")
                    .font(.scaled(size: 24, weight: .semibold)).foregroundStyle(Theme.text)
                    .accessibilityIdentifier("signed-in-title")
                Label("Works on every computer", systemImage: "checkmark")
                    .font(.scaled(size: 17)).foregroundStyle(Theme.text2)
            }
        case .offline:
            VStack(spacing: 12) {
                Mochi(state: .offline, size: 150)
                Text("No computer is online").font(.scaled(size: 24, weight: .semibold)).foregroundStyle(Theme.text)
                    .accessibilityIdentifier("sign-in-offline")
            }
        case .failed(let why):
            VStack(spacing: 12) {
                Mochi(state: .error, size: 150)
                Text("The sign-in didn\u{2019}t finish").font(.scaled(size: 24, weight: .semibold)).foregroundStyle(Theme.text)
                Text(why).font(.scaled(size: 16)).foregroundStyle(Theme.text2).multilineTextAlignment(.center).lineLimit(2)
            }
            .accessibilityIdentifier("sign-in-failed")
        }
    }

    private var keyHint: String {
        if chosen?.kind == "token" { return "sk-ant-oat01-\u{2026}" }
        return ["anthropic": "sk-ant-\u{2026}", "openai": "sk-\u{2026}", "google": "AIza\u{2026}", "xai": "xai-\u{2026}"][chosen?.provider ?? ""] ?? "Paste the key"
    }

    /// The system paste control, so reading the clipboard asks nothing. The system greys it out while the clipboard
    /// holds no text; Paste stays at full strength then, and on the key step it opens the field for typing.
    @ViewBuilder
    private var pasteButton: some View {
        Group {
            if clipboard {
                PasteButton(payloadType: String.self) { got in
                    if let s = got.first { Task { @MainActor in pasted = s.trimmingCharacters(in: .whitespacesAndNewlines); typing = false } }
                }
                .labelStyle(.titleOnly)
            } else {
                Button("Paste") { if step == .key { typing = true } }
                    .buttonStyle(.borderedProminent)
                    .foregroundStyle(Theme.text)
            }
        }
        .buttonBorderShape(.capsule)
        .tint(Theme.fill)
        .accessibilityIdentifier("paste")
        #if os(iOS)
        .onAppear { clipboard = UIPasteboard.general.hasStrings }
        .onReceive(NotificationCenter.default.publisher(for: UIPasteboard.changedNotification)) { _ in
            clipboard = UIPasteboard.general.hasStrings
        }
        .onReceive(NotificationCenter.default.publisher(for: UIApplication.willEnterForegroundNotification)) { _ in
            clipboard = UIPasteboard.general.hasStrings
        }
        #endif
    }

    @ViewBuilder
    private var picker: some View {
        let methods = login?.methods ?? []
        if harness == "opencode" {
            Group2 {
                ForEach(Array(providers(methods).enumerated()), id: \.element.id) { i, p in
                    if i > 0 { Sep() }
                    let sub = p.methods.first { $0.kind == "subscription" }
                    let using = sub != nil && SignIn.signedIn(login) && login?.kind == "subscription"
                    Cell(SignIn.providerName(p.id),
                         sub: using ? SignIn.plan(login!) : sub.map { "\($0.label) or API key" } ?? "API key",
                         action: { if p.methods.count > 1 { step = .provider(p.id) } else if let m = p.methods.first { choose(m) } }) {
                        if using { SignedInMark() }
                    }
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("sign-in-method")
                }
            }
            .environment(\.groupFill, Color.white.opacity(0.07))
        } else {
            Well(padding: EdgeInsets(top: 8, leading: 8, bottom: 8, trailing: 8)) {
                VStack(spacing: 0) {
                    ForEach(Array(methods.enumerated()), id: \.element.id) { i, m in
                        OptionRow(title: m.label, detail: detail(m), recommended: i == 0 && m.kind == "subscription") { choose(m) }
                            .accessibilityIdentifier("sign-in-method")
                    }
                }
            }
        }
    }

    private struct Provider {
        let id: String
        let methods: [LoginMethod]
    }

    /// OpenCode's ways in, one row per provider: OpenAI's ChatGPT sign-in and its key share a row.
    private func providers(_ ms: [LoginMethod]) -> [Provider] {
        var order: [String] = []
        var by: [String: [LoginMethod]] = [:]
        for m in ms {
            let p = m.provider.isEmpty ? "openai" : m.provider
            if by[p] == nil { order.append(p) }
            by[p, default: []].append(m)
        }
        return order.map { Provider(id: $0, methods: by[$0] ?? []) }
    }

    private func detail(_ m: LoginMethod) -> String {
        switch m.kind {
        case "subscription": return harness == "claude-code" ? "Pro, Max, Team or Enterprise." : "Your \(SignIn.vendor(harness)) plan."
        case "token": return "One you made with claude setup-token."
        default: return "Billed per use by \(SignIn.providerName(m.provider))."
        }
    }

    @ViewBuilder
    private var running: some View {
        if let s = live, s.kind == "confirm_code" {
            Well(padding: EdgeInsets(top: 20, leading: 16, bottom: 18, trailing: 16)) {
                VStack(spacing: 0) {
                    Text("Confirm this code at").font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                    Text(host(s.url)).font(.scaled(size: 16)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(s.code)
                        .font(Theme.mono(40, .medium))
                        .tracking(1.2)
                        .foregroundStyle(Theme.text)
                        .frame(height: 54)
                        .padding(.top, 10)
                        .textSelection(.enabled)
                        .accessibilityIdentifier("sign-in-code")
                    if s.expiresMs > 0 {
                        Text("Expires in \(Text(verbatim: left(s.expiresMs)).font(Theme.mono(16)))")
                            .font(.scaled(size: 16))
                            .foregroundStyle(Theme.text2)
                            .contentTransition(.numericText())
                            .padding(.top, 6)
                    }
                }
                .multilineTextAlignment(.center)
            }
        } else if let s = live, s.kind == "open_url" || s.kind == "paste_code" {
            numbered(1, "Approve on \(host(s.url))", later: false) {
                Button("Open") { if let u = URL(string: s.url) { openURL(u); opened = true } }
                    .buttonStyle(.pillPrimary)
                    .accessibilityIdentifier("open-sign-in-page")
            }
            numbered(2, pasted.isEmpty ? "Paste the code" : "Code pasted", later: !opened && pasted.isEmpty) {
                pasteButton
            }
        } else {
            ProgressView().tint(Theme.text2)
        }
    }

    private func numbered(_ n: Int, _ label: String, later: Bool, @ViewBuilder right: () -> some View) -> some View {
        Well(padding: EdgeInsets(top: 0, leading: 16, bottom: 0, trailing: 12)) {
            HStack(spacing: 12) {
                Text("\(n)").font(Theme.mono(14)).foregroundStyle(Theme.text)
                    .frame(width: 26, height: 26)
                    .background(Circle().fill(Color.white.opacity(0.12)))
                Text(label).font(.scaled(size: 19)).foregroundStyle(later ? Theme.text2 : Theme.text)
                    .lineLimit(1)
                    .minimumScaleFactor(0.85)
                    .frame(maxWidth: .infinity, alignment: .leading)
                right()
            }
            .frame(minHeight: 68)
        }
    }

    @ViewBuilder
    private var statusLine: some View {
        if step == .running, live?.kind == "confirm_code", opened {
            HStack(spacing: 8) {
                PulseDot()
                Text("Waiting for \(SignIn.vendor(harness))")
            }
            .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
            .accessibilityIdentifier("sign-in-waiting")
        } else {
            Color.clear
        }
    }

    @ViewBuilder
    private var button: some View {
        switch step {
        case .running where live?.kind == "confirm_code":
            Button(opened ? "Open Again" : "Copy Code and Open") {
                #if os(iOS)
                UIPasteboard.general.string = live?.code
                #endif
                if let u = URL(string: live?.url ?? "") { openURL(u) }
                opened = true
            }
            .buttonStyle(.pillPrimaryLarge)
            .accessibilityIdentifier("copy-and-open")
        case .running where live?.kind == "open_url" || live?.kind == "paste_code":
            Button("Continue") { submit(method: "") }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(pasted.isEmpty || busy)
                .accessibilityIdentifier("sign-in-continue")
        case .key:
            Button("Save") { submit(method: chosen?.id ?? "") }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(pasted.isEmpty || busy)
                .accessibilityIdentifier("sign-in-save")
        case .done:
            Button("Done") { dismiss() }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("sign-in-done")
        case .offline, .failed:
            Button("Try Again") { Task { await begin() } }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("sign-in-retry")
        default:
            Color.clear
        }
    }

    private func host(_ url: String) -> String {
        URL(string: url)?.host() ?? url
    }

    private func left(_ ms: Int64) -> String {
        let s = max(0, Int(Double(ms) / 1000 - now.timeIntervalSince1970))
        return String(format: "%d:%02d", s / 60, s % 60)
    }

    private func begin() async {
        step = .loading
        opened = false
        pasted = ""
        let ls = (try? await client.loadLogins()) ?? []
        let methods = ls.first { $0.harness == harness }?.methods ?? []
        if let method, let m = methods.first(where: { $0.id == method }) {
            choose(m)
        } else if methods.count == 1, let m = methods.first {
            choose(m)
        } else {
            chosen = nil
            step = .pick
        }
    }

    private func choose(_ m: LoginMethod) {
        chosen = m
        pasted = ""
        if m.kind == "api_key" || m.kind == "token" {
            step = .key
            return
        }
        step = .running
        Task {
            do {
                _ = try await client.startLogin(harness, method: m.id)
            } catch let e as BrokerError where e.code == "unavailable" {
                step = .offline
            } catch {
                step = .failed(error.localizedDescription)
            }
        }
    }

    private func follow(_ kind: String) {
        guard step == .running else { return }
        switch kind {
        case "done":
            step = .done
            model.haptic(.success)
        case "failed":
            step = .failed(live?.error.isEmpty == false ? live!.error : "Try again.")
        default:
            break
        }
    }

    private func submit(method: String) {
        busy = true
        Task {
            defer { busy = false }
            do {
                _ = try await client.answerLogin(id, code: pasted, method: method)
                if !method.isEmpty {
                    _ = try? await client.loadLogins()
                    step = .done
                    model.haptic(.success)
                }
            } catch {
                step = .failed(error.localizedDescription)
            }
        }
    }
}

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
                OptionRow(title: "Sign In",
                          detail: waiting > 1 ? "Then the \(waiting) threads continue." : "This thread continues by itself.",
                          chevron: true, fill: inSheet ? Color.white.opacity(0.12) : Theme.bg3) { open = true }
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

/// Model: what the harness's CLI lists for the sign-in its runs use, "Default" first (design system 38).
struct ModelPicker: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let harness: String
    let selected: String
    let pick: (String) -> Void
    @State private var list: Protocol_V1_Models?
    @State private var failed = false

    /// A provider group's label: its display name, with the plan when OpenAI runs on the ChatGPT sign-in.
    private func head(_ provider: String) -> String {
        let name = SignIn.providerName(provider)
        if provider.lowercased() == "openai", let l = client.logins[harness], SignIn.signedIn(l), l.kind == "subscription" {
            return "\(name) \u{00B7} \(SignIn.plan(l))"
        }
        return name
    }

    var body: some View {
        let models = (list?.models ?? []).filter { !$0.hidden }
        VStack(spacing: 0) {
            HStack {
                RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                    .accessibilityIdentifier("models-close")
                Spacer()
                Text("Model").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                Spacer()
                if failed || list?.error.isEmpty == false {
                    RoundGlass(action: { Task { await load(refresh: true) } }) { Image(systemName: "arrow.clockwise") }
                        .accessibilityIdentifier("models-retry")
                } else {
                    Color.clear.frame(width: 44, height: 44)
                }
            }
            .padding(.top, 6)
            status
                .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                .frame(height: 22)
                .padding(.top, -4).padding(.bottom, 12)
                .accessibilityIdentifier("models-status")
            ScrollView {
                VStack(alignment: .leading, spacing: 22) {
                    if list == nil || (models.isEmpty && list?.refreshing == true) {
                        Group2 {
                            ForEach(0..<5, id: \.self) { i in
                                if i > 0 { Sep() }
                                skeletonRow
                            }
                        }
                    } else {
                        Group2 { row(id: "", name: "Default", desc: defaultWords(models), isDefault: false) }
                        ForEach(groups(models), id: \.provider) { g in
                            Group2(head: harness == "opencode" ? head(g.provider) : nil) {
                                ForEach(Array(g.models.enumerated()), id: \.element.id) { i, m in
                                    if i > 0 { Sep() }
                                    row(id: m.id, name: m.name.isEmpty ? m.id : m.name, desc: m.description_p, isDefault: m.isDefault)
                                }
                            }
                        }
                    }
                }
                .environment(\.groupFill, Color.white.opacity(0.07))
                .padding(.bottom, 20)
            }
            .scrollIndicators(.hidden)
            .region("model-list")
        }
        .padding(.horizontal, 16)
        .padding(.top, 10)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationBackground(.regularMaterial)
        .task { await load(refresh: false) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .onChange(of: client.modelRevs[harness] ?? 0) { _, _ in Task { await load(refresh: false) } }
        .task(id: list?.refreshing == true) {
            guard list?.refreshing == true else { return }
            try? await Task.sleep(for: .seconds(3))
            await load(refresh: false)
        }
    }

    @ViewBuilder
    private var status: some View {
        let name = Fmt.harness(harness)
        if failed || list?.error == "offline" && (list?.models.isEmpty ?? true) {
            Text("No computer is online to ask \(name)")
        } else if let l = list, !l.error.isEmpty {
            Text("Couldn\u{2019}t update \u{00B7} list from \(l.fetchedMs > 0 ? Fmt.date(l.fetchedMs).formatted(.dateTime.month(.abbreviated).day()) : "never")")
        } else if let l = list, l.refreshing {
            HStack(spacing: 8) {
                PulseDot()
                Text(l.models.isEmpty ? "Getting models from \(name)" : "Updating \u{00B7} list from \(SignIn.ago(l.fetchedMs))")
            }
        } else if let l = list, l.fetchedMs > 0 {
            Text("\(name) \u{00B7} updated \(SignIn.ago(l.fetchedMs))")
        } else if list == nil {
            HStack(spacing: 8) {
                PulseDot()
                Text("Getting models from \(name)")
            }
        }
    }

    private var skeletonRow: some View {
        VStack(alignment: .leading, spacing: 10) {
            SkeletonBar(size: .title, width: 140)
            SkeletonBar(size: .text, width: 240)
        }
        .padding(.horizontal, Theme.S.cell)
        .frame(minHeight: 66, alignment: .leading)
    }

    private func row(id: String, name: String, desc: String, isDefault: Bool) -> some View {
        Button {
            pick(id)
            dismiss()
        } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 2) {
                    HStack(spacing: 8) {
                        Text(name).font(.scaled(size: 19)).foregroundStyle(Theme.text).lineLimit(1)
                        if isDefault {
                            Text("Default").font(.scaled(size: 14, weight: .medium)).foregroundStyle(Theme.text2)
                                .padding(.horizontal, 8).frame(height: 22)
                                .background(Capsule().fill(Color.white.opacity(0.1)))
                        }
                    }
                    if !desc.isEmpty {
                        Text(desc).font(.scaled(size: 16)).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Image(systemName: "checkmark").font(.scaled(size: 18, weight: .semibold)).foregroundStyle(Theme.text)
                    .frame(width: 22, height: 22)
                    .opacity(id == selected ? 1 : 0)
            }
            .padding(.horizontal, Theme.S.cell)
            .frame(minHeight: 66)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("model-row")
        .accessibilityValue(id.isEmpty ? "default" : id)
        .accessibilityAddTraits(id == selected ? .isSelected : [])
    }

    private func defaultWords(_ ms: [ModelInfo]) -> String {
        guard let d = ms.first(where: \.isDefault) else { return "\(Fmt.harness(harness)) chooses." }
        return "\(d.name.isEmpty ? d.id : d.name). \(Fmt.harness(harness)) chooses."
    }

    private struct ProviderGroup {
        let provider: String
        let models: [ModelInfo]
    }

    private func groups(_ ms: [ModelInfo]) -> [ProviderGroup] {
        guard harness == "opencode" else { return [ProviderGroup(provider: "", models: ms)] }
        var order: [String] = []
        var by: [String: [ModelInfo]] = [:]
        for m in ms {
            if by[m.provider] == nil { order.append(m.provider) }
            by[m.provider, default: []].append(m)
        }
        return order.map { ProviderGroup(provider: $0, models: by[$0] ?? []) }
    }

    private func load(refresh: Bool) async {
        do {
            list = try await client.models(harness, refresh: refresh)
            failed = false
        } catch {
            failed = list == nil
        }
    }
}

/// A Model row that opens the harness's model picker. With `retired`, a model the CLI no longer lists shows the one
/// it falls back to, and "<old> was retired" under it (design system 38).
struct ModelCell: View {
    @Environment(Client.self) private var client
    var label = "Model"
    let harness: String
    let selected: String
    var retired = false
    var id = "model"
    let pick: (String) -> Void
    @State private var open = false
    @State private var list: [ModelInfo] = []

    var body: some View {
        let gone = retired && !selected.isEmpty && !list.isEmpty && !list.contains { $0.id == selected }
        let fallback = list.first(where: \.isDefault).map { $0.name.isEmpty ? $0.id : $0.name } ?? "Default"
        Cell(label, sub: gone ? "\(selected) was retired" : "", value: gone ? fallback : Fmt.model(selected), action: { open = true })
            .accessibilityIdentifier(id)
            .sheet(isPresented: $open) { ModelPicker(harness: harness, selected: gone ? "" : selected, pick: pick) }
            .task(id: harness) {
                if retired, !harness.isEmpty { list = (try? await client.models(harness))?.models ?? [] }
            }
    }
}

/// A group of rows on a well (fill white 7%, radius 22).
struct Well<Content: View>: View {
    var padding = EdgeInsets()
    @ViewBuilder var content: Content

    var body: some View {
        VStack(spacing: 0) { content }
            .padding(padding)
            .frame(maxWidth: .infinity)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Color.white.opacity(0.07)))
    }
}

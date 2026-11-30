import ClientKit
import CoreFFI
import DesignSystem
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
        [
            "codex": "ChatGPT", "opencode": "ChatGPT", "claude-code": "Claude", "grok-build": "Grok", "gemini-cli": "Google",
            "computer-use": "Anthropic"
        ][harness] ?? Fmt.harness(harness)
    }

    static func providerName(_ p: String) -> String {
        [
            "anthropic": "Anthropic", "openai": "OpenAI", "opencode": "OpenCode", "google": "Google", "xai": "xAI",
            "openrouter": "OpenRouter"
        ][p.lowercased()] ?? p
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
                Button {
                    nav.open(.harness(h))
                } label: {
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
                        Button {
                            confirmOut = true
                        } label: {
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

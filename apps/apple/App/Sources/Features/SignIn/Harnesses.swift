import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

typealias ModelInfo = Protocol_V1_ModelInfo

/// The harnesses in the order Agents lists them (design system 36).
let harnessOrder = ["claude-code", "codex", "opencode", "grok-build", "gemini-cli", "computer-use"]

enum SignIn {
    static func providerName(_ p: String) -> String {
        [
            "anthropic": "Anthropic", "openai": "OpenAI", "opencode": "OpenCode", "google": "Google", "xai": "xAI",
            "openrouter": "OpenRouter"
        ][p.lowercased()] ?? p
    }

    static func usage(_ harness: String, _ us: [UsageVm]) -> UsageVm? { us.first { $0.login.hasPrefix("\(harness):subscription") } }
    static func ago(_ ms: Int64) -> String { Fmt.age(ms) == "now" ? "just now" : "\(Fmt.age(ms)) ago" }
}

/// Machines › Agents on iPhone: a row per harness with the workers it is signed in on (design system 36).
struct HarnessRows: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        Group2 {
            ForEach(Array(harnessOrder.enumerated()), id: \.element) { i, h in
                if i > 0 { Sep() }
                Button {
                    nav.open(.harness(h))
                } label: {
                    HStack(spacing: 14) {
                        VStack(alignment: .leading, spacing: 1) {
                            Text(Fmt.harness(h)).font(Theme.F.body).foregroundStyle(Theme.text)
                            Text(signedInWords(h, client.workers)).font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
                        }
                        .padding(.vertical, 10)
                        Spacer(minLength: 8)
                        Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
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
        .task { await client.watchingWorkers() }
    }
}

/// "✓ Signed in": the small check, then the words.
struct SignedInMark: View {
    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: "checkmark").font(.scaled(size: 13, weight: .semibold)).accessibilityHidden(true)
            Text("Signed in")
        }
        .font(.scaled(size: 16))
        .foregroundStyle(Theme.text2)
        .accessibilityElement(children: .combine)
    }
}

/// One harness: the workers it is signed in on, its usage and the model its threads start on (design system 36), in
/// the grouped list of Agents and Machines (component 13). A sign-in is made on the worker itself, so nothing here
/// signs in or out.
struct HarnessScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let harness: String
    @State private var picking = false
    @State private var agents: [Agent] = []

    var body: some View {
        let agent = agents.first { $0.harness == harness }
        ScrollView {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                Group2(head: "Signed in") {
                    SignedInOn(harness: harness, only: agent?.machines ?? [])
                        .padding(.vertical, 12)
                        .padding(.horizontal, Theme.S.cell)
                        .frame(minHeight: Theme.S.cellHeight)
                    if let u = SignIn.usage(harness, client.fleet().usage) {
                        Sep()
                        usageRow(u)
                    }
                }
                if harness != "computer-use" {
                    Group2 {
                        Cell("Model", value: Fmt.model(agent?.model ?? ""), action: { picking = true })
                            .accessibilityIdentifier("harness-model")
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
        .task(id: harness) { agents = await loadAgents(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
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

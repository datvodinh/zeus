import ClientKit
import DesignSystem
import SwiftUI

private let agentModes = [("auto", "Work on their own"), ("ask_installs", "Ask for installs and deploys"), ("ask_every", "Ask every step")]

struct ApprovalSettings: View {
    @Environment(AppModel.self) private var model
    @State private var rules: [Protocol_V1_RuleInfo] = []

    var body: some View {
        if let s = model.settings {
            Sec("How You Approve") {
                Toggle("Approvals on iPhone", isOn: Binding(get: { s.approvalsOnPhone }, set: { v in saveSetting(model, s) { $0.approvalsOnPhone = v } }))
                QuietPicker(s: s)
            }
            .task { await loadRules() }
            Sec("Agents") {
                Picker(
                    "Agents",
                    selection: Binding(
                        get: { s.agentMode.isEmpty ? "auto" : s.agentMode },
                        set: { v in saveSetting(model, s) { $0.agentMode = v } })
                ) {
                    ForEach(agentModes, id: \.0) { Text($0.1).tag($0.0) }
                }
                .accessibilityIdentifier("agent-mode")
                Picker(
                    "Messages from Threads",
                    selection: Binding(
                        get: { s.inbound.isEmpty ? "accept" : s.inbound },
                        set: { v in saveSetting(model, s) { $0.inbound = v } })
                ) {
                    Text("Accept").tag("accept")
                    Text("Ask").tag("ask")
                    Text("Refuse").tag("refuse")
                }
                .accessibilityIdentifier("workspace-inbound")
            }
            if !rules.isEmpty {
                Sec("Standing Rules") {
                    ForEach(rules, id: \.id) { r in
                        HStack {
                            Text(r.pattern).font(Theme.F.monoBody)
                            Text(r.harness.isEmpty ? "" : " · " + Fmt.harness(r.harness))
                            Spacer()
                            Text(r.expiresMs > 0 ? "\(max(0, Int(ceil(Double(r.expiresMs - Fmt.nowMs()) / 86_400_000)))) days left" : "No end")
                                .foregroundStyle(Theme.text2)
                        }
                        .swipeActions {
                            Button("Delete Rule", role: .destructive) { Task { await delete(r.id) } }
                        }
                        .contextMenu {
                            Button("Delete Rule", role: .destructive) { Task { await delete(r.id) } }
                        }
                        .accessibilityIdentifier("rule")
                    }
                }
                .region("rules")
            }
        }
    }

    private func loadRules() async {
        guard let client = model.client else { return }
        if let r = try? await client.call(.ruleList(.init()), { if case .rules(let x) = $0 { x } else { nil } }) { rules = r.rules }
    }

    private func delete(_ id: String) async {
        if await model.run(.ruleDelete(.with { $0.id = id })) != nil { await loadRules() }
    }
}

struct AdvancedSettings: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let s = model.settings {
            Picker(
                "Threads at Once per Subscription",
                selection: Binding(
                    get: { Int(s.maxParallelPerSubscription) },
                    set: { v in
                        saveSetting(model, s) { $0.maxParallelPerSubscription = Int32(v) }
                    })
            ) {
                ForEach(Array(Set([Int(s.maxParallelPerSubscription), 1, 2, 3, 4, 5, 8])).sorted(), id: \.self) { Text("\($0)").tag($0) }
            }
            Picker(
                "API Key Spend a Day",
                selection: Binding(
                    get: { Int(s.dailySpendCapUsd) },
                    set: { v in
                        saveSetting(model, s) { $0.dailySpendCapUsd = Double(v) }
                    })
            ) {
                ForEach(Array(Set([Int(s.dailySpendCapUsd), 0, 5, 10, 20, 50, 100])).sorted(), id: \.self) {
                    Text($0 == 0 ? "No API key use" : "$\($0)").tag($0)
                }
            }
        }
    }
}

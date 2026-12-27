import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Approvals: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let s = model.settings {
            let mode = s.agentMode.isEmpty ? "auto" : s.agentMode
            Rows("Agents") {
                ForEach(SettingsWords.modes, id: \.0) { key, words in
                    TickCell(words, on: key == mode) { model.changeSettings { $0.agentMode = key } }.accessibilityIdentifier("mode-\(key)")
                }
            }
            .region("agent-mode")
            Rows {
                ToggleCell(
                    "Approve from iPhone", isOn: Binding(get: { s.approvalsOnPhone }, set: { v in model.changeSettings { $0.approvalsOnPhone = v } }),
                    id: "answer-on-phone")
                PickCell(
                    "Threads can message",
                    selection: Binding(get: { s.inbound.isEmpty ? "accept" : s.inbound }, set: { v in model.changeSettings { $0.inbound = v } }),
                    options: SettingsWords.inbound, id: "workspace-inbound")
            }
            Allowed()
            NetworkRows()
        }
    }
}

private struct Allowed: View {
    @Environment(\.asForm) private var asForm
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client

    var body: some View {
        Group {
            if let all = Stores.rules.now, !all.isEmpty {
                let rules = all.filter { !Later.shared.isOut("rule:\($0.id)") }
                Rows("Allowed without asking") {
                    ForEach(rules, id: \.id, content: row)
                    if rules.isEmpty { Text("Nothing yet").words(.body).foregroundStyle(Theme.text2).row() }
                }
                .region("rules")
            } else {
                Color.clear.frame(height: 0)
            }
        }
        .keeps(Stores.rules)
    }

    private func row(_ rule: Protocol_V1_RuleInfo) -> some View {
        HStack(spacing: Kit.now.gap) {
            Text(verbatim: rule.pattern)
                .words(.code)
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .truncationMode(.middle)
                .frame(maxWidth: asForm ? nil : .infinity, alignment: .leading)
            Text(SettingsWords.ends(rule, now: Fmt.nowMs())).words(.sub).foregroundStyle(Theme.text2).lineLimit(1).layoutPriority(1)
            RoundButton("xmark", label: "Delete \(rule.pattern)", size: Kit.pick(32, pad: 32, mac: 24)) { delete(rule.id) }
                .padding(.trailing, asForm ? 0 : Kit.pick(-8, pad: -8, mac: -6))
                .padding(.vertical, -4)
                .accessibilityIdentifier("delete-rule")
        }
        .row()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("rule")
    }

    private func delete(_ id: String) {
        Later.shared.hold("rule:\(id)", "Deleted", model: model) { [client] in
            _ = try await client.send(.ruleDelete(.with { $0.id = id }))
            await Stores.rules.load(client)
        }
    }
}

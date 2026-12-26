import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ModelChoice: View {
    @Environment(\.dismiss) private var dismiss
    let pick: ModelPick
    @State private var agent: String

    init(pick: ModelPick) {
        self.pick = pick
        _agent = State(initialValue: pick.harness.isEmpty ? pick.agents.first ?? "" : pick.harness)
    }

    var body: some View {
        VStack(spacing: Kit.now.gap) {
            if pick.agents.count > 1 {
                Rows { PickCell("Agent", selection: $agent, options: pick.agents.map { ($0, Fmt.harness($0)) }, id: "model-agent") }
            }
            ModelList(harness: agent, selected: agent == pick.harness ? pick.model : nil) { model in
                pick.pick(agent, model)
                dismiss()
            }
        }
    }
}

struct ModelList: View {
    @Environment(Client.self) private var client
    let harness: String
    let selected: String?
    let pick: (String) -> Void

    private struct Option: Identifiable {
        let id: String
        let name: String
        let note: String
    }

    var body: some View {
        let lists = ModelLists.shared
        let list = lists.lists[harness]
        let models = list?.models ?? []
        let error = lists.failed[harness] ?? list?.error ?? ""
        Group {
            if models.isEmpty, !error.isEmpty {
                VStack(spacing: 12) {
                    Text(error == "offline" ? "No machine is online to ask \(Fmt.harness(harness))" : error)
                        .words(.sub)
                        .foregroundStyle(Theme.text2)
                        .multilineTextAlignment(.center)
                        .accessibilityIdentifier("models-error")
                    Button("Try Again") { Task { await lists.load(harness, client, refresh: true) } }
                        .buttonStyle(.quiet.small)
                        .accessibilityIdentifier("models-retry")
                }
                .padding(.vertical, 20)
                .frame(maxWidth: .infinity)
            } else if models.isEmpty {
                Text("Getting models from \(Fmt.harness(harness))")
                    .words(.sub)
                    .foregroundStyle(Theme.text2)
                    .padding(.vertical, 20)
                    .accessibilityIdentifier("models-loading")
            } else {
                Rows {
                    ForEach(options(models)) { option in
                        TickCell(option.name, sub: option.note, on: option.id == selected) { pick(option.id) }
                            .accessibilityValue(option.id.isEmpty ? "default" : option.id)
                            .accessibilityIdentifier("model-row")
                    }
                }
                .region("model-list")
            }
        }
        .loadsModels(harness)
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task(id: "\(list?.refreshing == true) \(client.rev(Streams.fleet))") {
            guard list?.refreshing == true || error == "offline" else { return }
            try? await Task.sleep(for: .seconds(3))
            if !Task.isCancelled { await lists.load(harness, client) }
        }
    }

    private func options(_ models: [ModelInfo]) -> [Option] {
        let first = models.first(where: \.isDefault)
        let rest = models.filter { !$0.hidden && $0.id != "default" }.map { m in
            Option(id: m.id, name: harness == "opencode" && !m.provider.isEmpty ? "\(m.provider), \(m.said)" : m.said, note: m.description_p)
        }
        return [Option(id: "", name: "Default", note: first.map { $0.id == "default" ? $0.description_p : $0.said } ?? "")] + rest
    }
}

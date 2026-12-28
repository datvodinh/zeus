import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The agents on a phone. The desk has them in the list beside the strip (`AgentsColumn`).
struct AgentsPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let list = model.agents(client)
        Loading(ready: list != nil, failed: client.loadFailure("your agents", loaded: list != nil, model: model, place: .rest)) {
            rows(list ?? [])
        } skeleton: {
            RowBones(groups: [2, 3])
        }
        .screen()
        .bar(BarName(name: "Agents", plain: true))
        .modifier(WatchesAgents())
    }

    private func rows(_ list: [AgentFacts]) -> some View {
        Page {
            Rows { ForEach(list.filter(\.isHost)) { row($0) } }
            Rows { ForEach(list.filter { !$0.isHost }) { row($0) } }
        }
        .refreshable { await Stores.agents.load(client) }
        .region("agent-list")
    }

    private func row(_ a: AgentFacts) -> some View {
        AgentRow(harness: a.harness, line: a.place.line, signIn: a.place.out) { nav.open(.harness(a.harness)) }
            .accessibilityIdentifier("agent-row")
    }
}

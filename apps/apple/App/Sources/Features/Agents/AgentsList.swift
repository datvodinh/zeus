import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The agents in a phone's Machines tab. The desk has them in the list beside the strip (`AgentsColumn`).
struct AgentsList: View {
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
        .modifier(WatchesAgents())
    }

    private func rows(_ list: [AgentFacts]) -> some View {
        Page {
            Rows { ForEach(list.filter(\.isHost)) { row($0) } }
            Rows { ForEach(list.filter { !$0.isHost }) { row($0) } }
            ConnectionsCell()
        }
        .refreshable { await Stores.agents.load(client) }
        .region("agent-list")
    }

    private func row(_ a: AgentFacts) -> some View {
        AgentRow(harness: a.harness, line: a.place.line, signIn: a.place.out) { nav.open(.harness(a.harness)) }
            .accessibilityIdentifier("agent-row")
    }
}

private struct ConnectionsCell: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        Rows {
            Cell("Keys", value: Stores.credentials.connections.map { "\($0.count)" } ?? "", chevron: true) { nav.open(.credentials) }
                .monospacedDigit()
                .accessibilityIdentifier("open-connections")
        }
        .keeps(Stores.credentials)
    }
}

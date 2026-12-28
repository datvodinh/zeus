import AppRules
import ClientKit
import DesignSystem
import SwiftUI

extension Nav {
    /// The agent whose page is open on the desk.
    func shown(of agents: [AgentFacts]) -> AgentFacts? {
        let chosen = agentsPath.last { $0.place == .agents }
        let open = agents.first { chosen == .harness($0.harness) || chosen == .harness($0.record.id) }
        return open ?? agents.first
    }
}

/// All agents, those that run your projects first. What is chosen fills the page beside (`AgentsDesk`).
struct AgentsColumn: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let list = model.agents(client) ?? []
        let shown = nav.shown(of: list)?.harness
        SideColumn(title: nil) {
            ForEach(list) { SideAgent(a: $0, on: $0.harness == shown) }
        } buttons: {
        }
        .modifier(ListKeys(names: list.map(\.harness), shown: shown) { nav.open(.harness($0)) })
        .region("agent-list")
    }
}

private struct SideAgent: View {
    @Environment(Nav.self) private var nav
    let a: AgentFacts
    let on: Bool

    private var used: String {
        let session = a.session.map { "Session \($0.percent)%" }
        let week = a.week.map { session == nil ? "Week \($0.percent)%" : "week \($0.percent)%" }
        return [session, week].compactMap { $0 }.joined(separator: ", ")
    }

    var body: some View {
        let open = { nav.open(.harness(a.harness)) }
        Button(action: open) {
            HStack(spacing: SideList.gap) {
                AgentMark(harness: a.harness, size: Kit.pick(30, pad: 30, mac: 25)).frame(width: SideList.face)
                VStack(alignment: .leading, spacing: 2) {
                    Text(a.name).words(.strong).foregroundStyle(Theme.text)
                    Text(a.place.line).words(.sub).foregroundStyle(Theme.text2)
                    if !used.isEmpty, !a.place.out { Text(verbatim: used).words(.sub).foregroundStyle(Theme.text3) }
                }
                .monospacedDigit()
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                if a.place.out { ActWords("Sign In") }
            }
            .padding(.vertical, 9)
            .padding(.leading, SideList.lead)
            .padding(.trailing, SideList.trail)
            .frame(minHeight: SideList.row)
        }
        .buttonStyle(SidePress(on: on, opens: open))
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("agent-row")
    }
}

/// The agent that is chosen in the list beside it.
struct AgentsDesk: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let list = model.agents(client)
        let bar = BarName(name: "", plain: true)
        Loading(ready: list != nil, failed: client.loadFailure("your agents", loaded: list != nil, model: model, place: .middle, bar: bar)) {
            ZStack {
                if let a = nav.shown(of: list ?? []) { AgentPage(id: a.harness).id(a.harness).transition(.opacity) }
            }
        } skeleton: {
            RowBones(groups: [3, 2, 3]).bar(bar)
        }
        .screen()
        .modifier(WatchesAgents())
        .region("agents")
    }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AgentsList: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let list = model.agents(client)
        Loading(ready: list != nil, failed: client.loadFailure("your agents", loaded: list != nil, model: model, place: .rest)) {
            if Kit.wide { AgentTable(list: list ?? []) } else { rows(list ?? []) }
        } skeleton: {
            RowBones(groups: [2, 3])
        }
        .modifier(WatchesAgents())
        .onChange(of: list?.first?.harness, initial: true) { _, first in nav.offer(first.map(Route.harness), for: MachinesPart.agents.rawValue) }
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

private struct AgentTable: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let list: [AgentFacts]
    @State private var width: CGFloat = 900

    private var narrow: Bool { width < 732 }
    private var week: Bool { width >= Kit.pick(452, pad: 500, mac: 452) }
    private var limit: CGFloat { narrow ? 104 : 128 }
    private var columns: Columns {
        Columns(widths: [.part(1), .fixed(limit)] + (week ? [.fixed(limit)] : []) + (narrow ? [] : [.fixed(90)]))
    }

    var body: some View {
        ScrollView {
            VStack(spacing: 0) {
                columns {
                    Text("Name")
                    Text("This session")
                    if week { Text("This week") }
                    if !narrow { Text("Model") }
                }
                .words(.small, .semibold)
                .foregroundStyle(Theme.text3)
                .padding(.horizontal, Kit.tileSide)
                .frame(height: 26)
                .accessibilityHidden(true)
                ForEach(list) { row($0) }
            }
            .padding(.horizontal, Kit.tileEdge)
            .padding(.top, Kit.paneTop - 6)
            .padding(.bottom, 40)
        }
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .region("agent-list")
    }

    private func row(_ a: AgentFacts) -> some View {
        Button {
            nav.open(.harness(a.harness))
        } label: {
            HStack(spacing: 16) {
                if a.place.out {
                    AgentName(a: a).frame(maxWidth: .infinity, alignment: .leading)
                    ActWords("Sign In")
                } else {
                    columns {
                        AgentName(a: a)
                        Used(limit: a.session, none: a.unread ? "No data yet" : "")
                        if week { Used(limit: a.week) }
                        if !narrow { Text(a.on.isEmpty ? "" : Fmt.model(chosen(a))).words(.body).foregroundStyle(Theme.text2).lineLimit(1) }
                    }
                }
            }
            .padding(.horizontal, Kit.tileSide)
            .frame(height: CGFloat(Kit.pick(48, pad: 54, mac: 48)).grown)
        }
        .buttonStyle(.row(Kit.now.radius.row, on: nav.top(.harness(a.harness))))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("agent-row")
    }

    private func chosen(_ a: AgentFacts) -> String { a.place.host.map { model.hosts[$0].model } ?? a.record.model }
}

private struct AgentName: View {
    let a: AgentFacts

    var body: some View {
        HStack(spacing: 12) {
            AgentMark(harness: a.harness).frame(width: Kit.pick(28, pad: 28, mac: 22))
            VStack(alignment: .leading, spacing: 0) {
                Text(a.name).words(.strong).foregroundStyle(Theme.text)
                Text(a.place.line).words(.small).monospacedDigit().foregroundStyle(Theme.text2)
            }
            .lineLimit(1)
        }
    }
}

private struct Used: View {
    let limit: Limit?
    var none = ""

    var body: some View {
        HStack(spacing: 9) {
            if let limit {
                MeterLine(part: limit.used)
                Text("\(limit.percent)%")
                    .font(.drawn(Kit.pick(13, pad: 13, mac: 12), .medium))
                    .monospacedDigit()
                    .foregroundStyle(Theme.text2)
                    .frame(width: Kit.pick(34, pad: 34, mac: 30), alignment: .leading)
            } else if !none.isEmpty {
                Text(none).words(.small).foregroundStyle(Theme.text3).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
            }
        }
        .frame(maxWidth: .infinity)
    }
}

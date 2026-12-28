import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ConnectionsPage: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        ConnectionsList()
            .bar(BarName(name: "Keys", plain: true)) {
            } buttons: {
                Button {
                    nav.addConnection = true
                } label: {
                    Image(systemName: "plus")
                }
                .accessibilityLabel("Add a Key")
                .accessibilityIdentifier("add-connection")
            }
    }
}

struct ConnectionsList: View {
    private static let many = 12

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""

    var body: some View {
        let list = Stores.credentials.connections
        Loading(ready: list != nil, failed: client.loadFailure("your keys", loaded: list != nil, model: model)) {
            if let list, !list.isEmpty { page(list) } else { empty }
        } skeleton: {
            RowBones(groups: [3])
        }
        .keeps(Stores.credentials)
        .onChange(of: list?.first?.name, initial: true) { _, name in
            nav.offer(name.map(Route.credential), for: MachinesPart.connections.rawValue)
        }
    }

    private var empty: some View {
        Nothing("No keys yet", size: Kit.wide ? nil : 150, place: Kit.wide ? .middle : .high) {
            Button("Add a Key") { nav.addConnection = true }.buttonStyle(.main).accessibilityIdentifier("empty-add-connection")
        }
        .screen()
    }

    @ViewBuilder private func page(_ list: [Connection]) -> some View {
        let words = query.trimmingCharacters(in: .whitespaces)
        let shown = words.isEmpty ? list : list.filter { "\($0.name)\n\($0.description_p)".localizedCaseInsensitiveContains(words) }
        if Kit.wide {
            ConnectionTable(list: shown, query: list.count > Self.many ? $query : nil)
        } else {
            Page {
                if list.count > Self.many { SearchField(text: $query, prompt: "Search", id: "connections-search") }
                Rows {
                    ForEach(shown, id: \.name) { c in
                        Cell(c.name, value: c.places, chevron: true) { nav.open(.credential(c.name)) }.accessibilityIdentifier("connection-row")
                    }
                }
                .region("connection-list")
            }
            .scrollDismissesKeyboard(.interactively)
            .refreshable { await Stores.credentials.load(client) }
        }
    }
}

private struct ConnectionTable: View {
    @Environment(Nav.self) private var nav
    let list: [Connection]
    let query: Binding<String>?
    @State private var narrow = false

    private var columns: Columns { Columns(widths: [.part(1), .part(0.8)] + (narrow ? [] : [.part(0.8)])) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                if let query {
                    SearchField(text: query, prompt: "Search", id: "connections-search")
                        .frame(maxWidth: 256)
                        .padding(EdgeInsets(top: 6, leading: Kit.tileSide, bottom: 10, trailing: Kit.tileSide))
                }
                columns {
                    Text("Name")
                    Text("Threads using it")
                    if !narrow { Text("Websites that get it") }
                }
                .words(.small, .semibold)
                .foregroundStyle(Theme.text3)
                .padding(.horizontal, Kit.tileSide)
                .frame(height: 26)
                .accessibilityHidden(true)
                ForEach(list, id: \.name) { row($0) }
            }
            .padding(.horizontal, Kit.tileEdge)
            .padding(.top, Kit.paneTop - 6)
            .padding(.bottom, 40)
        }
        .onGeometryChange(for: Bool.self) {
            $0.size.width < 732
        } action: {
            narrow = $0
        }
        .region("connection-list")
    }

    private func row(_ c: Connection) -> some View {
        Button {
            nav.open(.credential(c.name))
        } label: {
            columns {
                Text(c.name).words(.strong).foregroundStyle(Theme.text)
                Text(c.places).words(.body).foregroundStyle(Theme.text2)
                if !narrow { Text(c.hosts.joined(separator: ", ")).words(.code).foregroundStyle(Theme.text2) }
            }
            .lineLimit(1)
            .padding(.horizontal, Kit.tileSide)
            .frame(height: CGFloat(Kit.pick(40, pad: 46, mac: 40)).grown)
        }
        .buttonStyle(.row(Kit.now.radius.row, on: nav.top(.credential(c.name))))
        .help(ConnectionWords.firstLine(c.description_p))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("connection-row")
    }
}

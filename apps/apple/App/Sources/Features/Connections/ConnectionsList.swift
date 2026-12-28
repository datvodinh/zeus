import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The keys on a phone. The desk has them in the list beside the strip (`KeysColumn`).
struct ConnectionsPage: View {
    private static let many = 12

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""

    var body: some View {
        let list = Stores.credentials.connections
        Loading(ready: list != nil, failed: client.loadFailure("your keys", loaded: list != nil, model: model)) {
            if let list, !list.isEmpty { page(list) } else { NoKeys(size: 150, place: .high) }
        } skeleton: {
            RowBones(groups: [3])
        }
        .keeps(Stores.credentials)
        .bar(BarName(name: "Keys", plain: true)) {
        } buttons: {
            AddKey()
        }
    }

    private func page(_ list: [Connection]) -> some View {
        let words = query.trimmingCharacters(in: .whitespaces)
        let shown = words.isEmpty ? list : list.filter { $0.has(words) }
        return Page {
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

struct AddKey: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        Button {
            nav.addConnection = true
        } label: {
            Image(systemName: "plus")
        }
        .help("Add a Key")
        .accessibilityLabel("Add a Key")
        .accessibilityIdentifier("add-connection")
    }
}

struct NoKeys: View {
    @Environment(Nav.self) private var nav
    var size: CGFloat?
    let place: NothingPlace

    var body: some View {
        Nothing("No keys yet", size: size, place: place) {
            Button("Add a Key") { nav.addConnection = true }.buttonStyle(.main).accessibilityIdentifier("empty-add-connection")
        }
        .screen()
    }
}

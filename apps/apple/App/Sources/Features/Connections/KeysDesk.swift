import AppRules
import ClientKit
import DesignSystem
import SwiftUI

extension Nav {
    /// The key whose page is open on the desk.
    func shown(of keys: [Connection]) -> String? {
        let chosen = keysPath.last { $0.place == .keys }
        let open = keys.first { chosen == .credential($0.name) }
        return (open ?? keys.first)?.name
    }
}

/// All keys. What is chosen fills the page beside (`KeysDesk`).
struct KeysColumn: View {
    private static let many = 12

    @Environment(Nav.self) private var nav

    var body: some View {
        @Bindable var nav = nav
        let list = Stores.credentials.connections ?? []
        let words = nav.keyWords.trimmingCharacters(in: .whitespaces)
        let found = words.isEmpty ? list : list.filter { $0.has(words) }
        let shown = nav.shown(of: list)
        SideColumn(title: nil, keeps: "keys") {
            if list.count > Self.many { SearchField(text: $nav.keyWords, prompt: "Search", id: "connections-search").padding(.bottom, 6) }
            ForEach(found, id: \.name) { SideKey(c: $0, on: $0.name == shown).comesIntoSight() }
        } buttons: {
            AddKey()
        }
        .animation(.settle, value: found.map(\.name))
        .modifier(ListKeys(names: found.map(\.name), shown: shown) { nav.open(.credential($0)) })
        .region("connection-list")
    }
}

private struct SideKey: View {
    @Environment(Nav.self) private var nav
    let c: Connection
    let on: Bool

    var body: some View {
        let open = { nav.open(.credential(c.name)) }
        Button(action: open) {
            VStack(alignment: .leading, spacing: 2) {
                Text(c.name).words(.strong).foregroundStyle(Theme.text)
                Text(c.hosts.isEmpty ? ConnectionWords.firstLine(c.description_p) : c.hosts.joined(separator: ", ")).words(.sub).foregroundStyle(Theme.text2)
            }
            .lineLimit(1)
            .padding(.leading, SideList.lead)
            .padding(.trailing, SideList.trail)
            .frame(maxWidth: .infinity, minHeight: SideList.row, alignment: .leading)
        }
        .buttonStyle(SidePress(on: on, opens: open))
        .help(ConnectionWords.firstLine(c.description_p))
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("connection-row")
    }
}

/// The key that is chosen in the list beside it. Without any there is no list.
struct KeysDesk: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let list = Stores.credentials.connections
        let bar = BarName(name: "", plain: true)
        Loading(ready: list != nil, failed: client.loadFailure("your keys", loaded: list != nil, model: model, place: .middle, bar: bar)) {
            ZStack {
                if let key = nav.shown(of: list ?? []) {
                    ConnectionPage(key: key).modifier(KeepsScroll(page: "key \(key)")).id(key).transition(.opacity)
                } else {
                    NoKeys(place: .middle).bar(BarName(name: "Keys", plain: true)) {
                    } buttons: {
                        AddKey()
                    }
                }
            }
        } skeleton: {
            RowBones(groups: [1, 2, 2]).bar(bar)
        }
        .screen()
        .keeps(Stores.credentials)
        .region("keys")
    }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ConnectionPage: View {
    let key: String

    var body: some View {
        let list = Stores.credentials.connections
        ZStack {
            if let c = list?.first(where: { $0.name == key }) {
                ConnectionBody(c: c)
                    .id(c.name)
                    .bar(BarName(name: c.name, plain: true)) { Text(c.hosts.first ?? ConnectionWords.firstLine(c.description_p)) }
            } else if list != nil {
                Gone(what: .connection).bar(BarName(name: "Key", plain: true))
            } else {
                Loading(ready: false) {
                    EmptyView()
                } skeleton: {
                    RowBones(groups: [1, 2, 2])
                }.screen().bar(BarName(name: key, plain: true))
            }
        }
        .keeps(Stores.credentials)
        .region("connection-detail")
    }
}

private struct ConnectionBody: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let c: Connection
    @State private var value: SheetKey?
    @State private var choosing = false

    var body: some View {
        Page {
            SavedWords(label: "What it is for", value: c.description_p, needed: true, id: "conn-about") { words in
                model.put(c) { $0.description_p = words }
            }
            Rows("Values") {
                ForEach(c.keys, id: \.key) { k in
                    Cell(k.key, value: "\u{2022}\u{2022}\u{2022}\u{2022}\(k.hint)", mono: true, chevron: true) { value = SheetKey(id: k.key) }
                        .monospacedDigit()
                        .accessibilityIdentifier("conn-key-row")
                }
                Cell("Add a Value") { value = SheetKey(id: "") }.accessibilityIdentifier("conn-add-value")
            }
            .region("conn-keys")
            Rows("Websites that get it") {
                WordRows(words: c.hosts, prompt: "api.example.com", ids: (word: "conn-host", add: "conn-hosts")) { word in
                    let new = ConnectionForm.hosts(word).filter { !c.hosts.contains($0) }
                    if !new.isEmpty { model.put(c) { $0.hosts += new } }
                    return true
                } remove: { word in
                    model.put(c) { $0.hosts.removeAll { $0 == word } }
                }
            }
            .region("conn-where")
            AllowedIn(c: c)
            Rows {
                Cell("Machines", value: MachinesSheet.words(c.machines), chevron: true) { choosing = true }.accessibilityIdentifier("scope-machines")
            }
            Rows {
                Cell("Delete", danger: true) {
                    let next = InboxTurn.next(after: c.name, in: (Stores.credentials.connections ?? []).map(\.name))
                    nav.leave(.credential(c.name))
                    if nav.desk, let next { nav.open(.credential(next)) }
                    model.remove(c)
                }
                .accessibilityIdentifier("delete")
            }
        }
        .scrollDismissesKeyboard(.interactively)
        .refreshable { await Stores.credentials.load(client) }
        .sheet(item: $value) { ValueSheet(c: c, name: $0.id) }
        .sheet(isPresented: $choosing) {
            MachinesSheet(title: "Machines", chosen: c.machines) { names in model.put(c) { $0.machines = names } }
        }
    }
}

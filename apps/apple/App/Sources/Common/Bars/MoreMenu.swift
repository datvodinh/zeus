import SwiftUI

struct MoreMenu<Items: View>: View {
    let id: String
    @ViewBuilder let items: Items

    var body: some View {
        Menu {
            items
        } label: {
            Image(systemName: "ellipsis")
        }
        .menuIndicator(.hidden)
        .menuOrder(.fixed)
        .accessibilityLabel("More")
        .accessibilityIdentifier(id)
    }
}

struct MenuTick: View {
    let title: String
    let sub: String
    let on: Bool
    let pick: () -> Void

    var body: some View {
        Toggle(isOn: Binding(get: { on }, set: { _ in pick() })) {
            Text(title)
            Text(sub)
        }
        .toggleStyle(.automatic)
    }
}

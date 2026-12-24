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

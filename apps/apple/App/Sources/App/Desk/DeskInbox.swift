import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Inbox on the Mac (design system 03, Inbox): the list at 340 and, beside it, the page of the item it has selected,
/// the first one until you choose and the next when that one is answered. Up and Down move through the list. With
/// nothing waiting it is the one column the iPad and the iPhone draw.
struct DeskInbox: View {
    @Environment(Client.self) private var client
    @State private var picked: String?
    @FocusState private var listFocused: Bool

    var body: some View {
        let held = Held.shared.ids
        let ids = InboxItem.all(client.inbox()) { InboxDeletes.shared.isOut($0) || held.contains($0) }.map(\.open)
        let shown = picked.flatMap { ids.contains($0) ? $0 : nil } ?? ids.first
        if let shown {
            HStack(spacing: 0) {
                InboxScreen(selected: shown) {
                    picked = $0
                    listFocused = true
                }
                .frame(width: DeskLook.list)
                .focusable()
                .focusEffectDisabled()
                .focused($listFocused)
                .onKeyPress(.downArrow) { move(1, ids, from: shown) }
                .onKeyPress(.upArrow) { move(-1, ids, from: shown) }
                Rectangle().fill(Theme.sep).frame(width: 1).ignoresSafeArea(edges: .bottom).accessibilityHidden(true)
                InboxItemScreen(id: shown, split: true)
                    .id(shown)
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .region("inbox-item")
            }
            .deskEdge()
            .background(Theme.bg.ignoresSafeArea())
            .toolbar {
                ToolbarItem(placement: .navigation) { DeskTitle(text: "Inbox") }
                    .sharedBackgroundVisibility(.hidden)
            }
            .onAppear { listFocused = true }
        } else {
            InboxScreen().deskPage("Inbox")
        }
    }

    private func move(_ by: Int, _ ids: [String], from shown: String) -> KeyPress.Result {
        guard let at = ids.firstIndex(of: shown) else { return .ignored }
        picked = ids[min(max(at + by, 0), ids.count - 1)]
        return .handled
    }
}

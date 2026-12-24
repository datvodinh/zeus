import DesignSystem
import SwiftUI

struct SegmentBar<Value: Hashable, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    let id: String
    let options: [(value: Value, label: String)]
    @Binding var selection: Value
    var adds = true
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        content.navigationTitle("").inlineTitle().toolbar { items }
    }

    @ToolbarContentBuilder private var items: some ToolbarContent {
        if place == .pane {
            PaneItems(back: nil, hasButtons: adds, title: Segments(id, place: .pane, options: options, selection: $selection), buttons: buttons)
        } else if Kit.wide {
            ToolbarItem(placement: .navigation) { Segments(id, place: .tabs, options: options, selection: $selection) }
                .sharedBackgroundVisibility(.hidden)
            DeskBarCenter()
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        } else {
            ToolbarItem(placement: .principal) { Segments(id, options: options, selection: $selection) }
                .sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    }
}

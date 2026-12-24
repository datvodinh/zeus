import DesignSystem
import SwiftUI

struct SegmentBar<Value: Hashable, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(Nav.self) private var nav
    let id: String
    let options: [(value: Value, label: String)]
    @Binding var selection: Value
    var name = ""
    var adds = true
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        content.modifier(BarWords(name: Kit.pointer ? name : "")).inlineTitle().toolbar { if !covered { items } }
    }

    @ToolbarContentBuilder private var items: some ToolbarContent {
        if place == .pane {
            PaneItems(back: nil, hasButtons: adds, title: Segments(id, place: .pane, options: options, selection: $selection), buttons: buttons)
        } else if Kit.wide {
            BarLead(closes: false, side: host == .column && !nav.sideShown)
            ToolbarItem(placement: .navigation) { Segments(id, place: .tabs, options: options, selection: $selection) }
                .sharedBackgroundVisibility(.hidden)
            DeskBarCenter()
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
            BarTail(pane: host == .column && nav.hasPane && !nav.paneShown)
        } else {
            ToolbarItem(placement: .principal) { Segments(id, options: options, selection: $selection) }
                .sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    }
}

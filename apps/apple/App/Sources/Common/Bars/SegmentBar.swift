import DesignSystem
import SwiftUI

struct SegmentBar<Value: Hashable, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.paneRoom) private var room
    @Environment(Nav.self) private var nav
    let id: String
    let options: [(value: Value, label: String)]
    @Binding var selection: Value
    var name = ""
    var adds = true
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        if place.draws(host) {
            content.modifier(DeskBar(hasButtons: adds, title: Segments(id, place: place == .pane ? .pane : .tabs, options: options, selection: $selection), buttons: buttons))
        } else {
            content.modifier(BarWords(name: Kit.pointer ? name : "")).inlineTitle().toolbar { if !covered { items } }
        }
    }

    #if os(macOS)
        @ToolbarContentBuilder private var items: some ToolbarContent {
            if place == .pane {
                PaneItems(
                    room: room, back: nil, hasButtons: adds, title: Segments(id, place: .pane, options: options, selection: $selection), buttons: buttons)
            } else {
                BarLead(closes: false, side: host == .column && !nav.sideShown)
                ToolbarItem(placement: .navigation) {
                    Segments(id, place: .tabs, options: options, selection: $selection).padding(.leading, 4).modifier(Dims())
                }
                .sharedBackgroundVisibility(.hidden)
                DeskBarCenter()
                if adds { ToolbarItem(placement: .primaryAction) { buttons.modifier(Dims()) } }
                BarTail(pane: host == .column && nav.hasPane && !nav.paneShown)
            }
        }
    #else
        @ToolbarContentBuilder private var items: some ToolbarContent {
            ToolbarItem(placement: .principal) { Segments(id, options: options, selection: $selection) }.sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    #endif
}

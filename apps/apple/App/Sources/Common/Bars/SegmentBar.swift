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
            content.modifier(DeskBar(hasButtons: adds, title: segments, buttons: buttons))
        } else {
            content.modifier(BarWords(name: Kit.pointer ? name : "")).inlineTitle().toolbar { if !covered { items } }
        }
    }

    private var segments: some View {
        Segments(id, place: !Kit.wide ? .bar : place == .pane ? .pane : .tabs, tight: nav.mainTight, options: options, selection: $selection)
    }

    #if os(macOS)
        @ToolbarContentBuilder private var items: some ToolbarContent {
            if place == .pane, Animation.kind == 4 {
                ToolbarItem(placement: .primaryAction) { Color.clear.frame(width: 1, height: 1) }
            } else if place == .pane {
                PaneItems(room: room, back: nil, hasButtons: adds, title: segments, buttons: buttons)
            } else {
                BarLead(side: host == .column && !nav.sideShown, title: segments.padding(.leading, 4))
                DeskBarCenter()
                if adds { ToolbarItem(placement: .primaryAction) { buttons.modifier(Dims()) } }
                BarTail(pane: host == .column && nav.hasPane && !nav.paneShown)
            }
        }
    #else
        @ToolbarContentBuilder private var items: some ToolbarContent {
            ToolbarItem(placement: .principal) { segments }.sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    #endif
}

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
        if place.draws(host) {
            content.modifier(SoftTop()).modifier(
                DeskBar(name: name, hasButtons: adds, lead: Kit.pointer ? SegmentPlace.reach : 0, title: segments, buttons: buttons))
        } else {
            #if os(iOS)
                content.modifier(BarWords(name: "")).inlineTitle().toolbar { if !covered { items } }
            #else
                content
            #endif
        }
    }

    private var segments: some View {
        Segments(id, place: Kit.wide ? .tabs : .bar, tight: nav.sideGives, options: options, selection: $selection)
    }

    #if os(iOS)
        @ToolbarContentBuilder private var items: some ToolbarContent {
            ToolbarItem(placement: .principal) { segments }.sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    #endif
}

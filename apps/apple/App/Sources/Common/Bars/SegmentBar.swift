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
    var adds = true
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        if place.draws(host) {
            content.modifier(SoftTop()).modifier(
                DeskBar(hasButtons: adds, title: BarTabs(id: id, options: options, selection: $selection, gives: nav.sideGives), buttons: buttons))
        } else {
            #if os(iOS)
                content.modifier(BarWords(name: "")).inlineTitle().toolbar { if !covered { items } }
            #else
                content
            #endif
        }
    }

    #if os(iOS)
        @ToolbarContentBuilder private var items: some ToolbarContent {
            ToolbarItem(placement: .principal) { BarTabs(id: id, options: options, selection: $selection, gives: nav.sideGives) }.sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    #endif
}

/// The titles stand closer where a Mac's pane has no room for all of them.
private struct BarTabs<Value: Hashable>: View {
    @Environment(\.titleRoom) private var room
    let id: String
    let options: [(value: Value, label: String)]
    @Binding var selection: Value
    let gives: Bool

    var body: some View {
        Segments(id, place: Kit.wide ? .tabs : .bar, tight: gives || Kit.pointer && room < 250, options: options, selection: $selection)
    }
}

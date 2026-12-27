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
            content.modifier(OverPane()).modifier(DeskBar(name: name, hasButtons: adds, title: segments.padding(.leading, aside), buttons: buttons))
        } else {
            #if os(iOS)
                content.modifier(BarWords(name: "")).inlineTitle().toolbar { if !covered { items } }
            #else
                content
            #endif
        }
    }

    private var aside: CGFloat { place == .page ? Kit.pick(0, pad: 0, mac: 4) : 0 }

    private var segments: some View {
        Segments(id, place: !Kit.wide ? .bar : place == .pane ? .pane : .tabs, tight: nav.mainTight, options: options, selection: $selection)
    }

    #if os(iOS)
        @ToolbarContentBuilder private var items: some ToolbarContent {
            ToolbarItem(placement: .principal) { segments }.sharedBackgroundVisibility(.hidden)
            if adds { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    #endif
}

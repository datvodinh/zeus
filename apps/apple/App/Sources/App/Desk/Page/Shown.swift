import AppRules
import DesignSystem
import SwiftUI

/// What of a page shows on the desk: the list and the pane lie over the rest of its room. A chat of a Mac goes on under them
/// (`Room`), and any other page is no wider than this. Once you are in another place it stays as it was, and leaves like that.
struct Shown: ViewModifier {
    @Environment(Nav.self) private var nav
    @Environment(\.deskWidths) private var widths
    @State private var lines = PageLines(widest: FeedStand.widest)
    @State private var all: CGFloat = 0
    @State private var held = Held<DeskBeside>()
    let tab: PhoneTab

    func body(content: Content) -> some View {
        if let widths {
            let beside = held(widths.beside(nav), while: nav.tab == tab)
            let all = all > 0 ? all : widths.room
            Between(beside: beside) { content.inRoom(all > 0 ? room(Self.places(in: all, beside)) : nil) }
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.width
                } action: {
                    self.all = $0
                    widths.room = $0
                }
        } else {
            content
        }
    }

    /// On an iPad a feed goes on under the list and the pane.
    private func room(_ places: DeskPlaces) -> PageRoom {
        lines.room(CGFloat(places.page), ahead: Kit.pointer ? 0 : CGFloat(places.ahead), under: Kit.pointer ? 0 : CGFloat(places.under))
    }

    nonisolated private static func places(in room: CGFloat, _ beside: DeskBeside) -> DeskPlaces {
        #if os(macOS)
            let columns = DeskColumns.mac
        #else
            let columns = DeskColumns.pad
        #endif
        return columns.places(in: Double(room) + columns.strip, beside)
    }

    private struct Between: Layout {
        let beside: DeskBeside

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize { proposal.replacingUnspecifiedDimensions() }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
            let places = Shown.places(in: bounds.width, beside)
            let room = ProposedViewSize(width: CGFloat(places.page), height: bounds.height)
            for one in subviews { one.place(at: CGPoint(x: bounds.minX + CGFloat(places.ahead), y: bounds.minY), proposal: room) }
        }
    }
}

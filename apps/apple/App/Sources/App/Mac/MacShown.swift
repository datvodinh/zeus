#if os(macOS)
    import AppRules
    import SwiftUI

    /// What of a page shows on a Mac: the list and the pane lie over the rest of its room. A chat goes on under them (`Room`),
    /// and any other page is no wider than this.
    struct Shown: ViewModifier {
        @Environment(Nav.self) private var nav
        @Environment(\.deskWidths) private var widths
        @State private var lines = PageLines(widest: FeedStand.widest)
        @State private var all: CGFloat = 0

        func body(content: Content) -> some View {
            if let widths {
                let beside = widths.beside(nav)
                Between(beside: beside) { content.inRoom(all > 0 ? lines.room(CGFloat(Self.places(in: all, beside).page)) : nil) }
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.width
                    } action: {
                        all = $0
                    }
            } else {
                content
            }
        }

        nonisolated private static func places(in room: CGFloat, _ beside: DeskBeside) -> DeskPlaces {
            DeskColumns.mac.places(in: Double(room) + DeskColumns.mac.strip, beside)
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
#endif

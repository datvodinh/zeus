#if os(macOS)
    import DesignSystem
    import SwiftUI

    struct BarLead<Title: View>: ToolbarContent {
        let side: Bool
        /// In the window with the panels the bar stands on their line.
        var low = true
        let title: Title

        var body: some ToolbarContent {
            ToolbarItem(placement: .navigation) {
                HStack(spacing: BarLine.gap) {
                    if side { SideToggle().buttonStyle(BarIcon()) }
                    title
                }
                .offset(x: side ? -8 : 0)
                .modifier(OnTheLine(on: low))
                .modifier(Dims())
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }

    /// A page's own buttons and the pane's. The last one stands where the pane has its last one.
    struct BarTail<Buttons: View>: ToolbarContent {
        var low = true
        @ViewBuilder let buttons: Buttons

        var body: some ToolbarContent {
            ToolbarItem(placement: .primaryAction) {
                HStack(spacing: BarLine.gap) { buttons }
                    .menuStyle(.button)
                    .buttonStyle(BarIcon())
                    .modifier(BarEdge())
                    .modifier(OnTheLine(on: low))
                    .modifier(Dims())
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }

    struct DeskBarCenter: ToolbarContent {
        var body: some ToolbarContent {
            ToolbarItem(placement: .principal) { Color.clear.frame(width: 1, height: 1).accessibilityHidden(true) }
                .sharedBackgroundVisibility(.hidden)
        }
    }

    /// The toolbar puts its items 26 below the window's top. The panels begin at 8, so the middle of their buttons is at 30.
    struct OnTheLine: ViewModifier {
        static let middle: CGFloat = 30
        var on = true

        func body(content: Content) -> some View { content.offset(y: on ? Self.middle - 26 : 0) }
    }

    /// From where the toolbar ends its last item to the button's place in the panel's corner. An item is 44 wide at least
    /// with 4 at each side, and a smaller one would stand in the middle of that.
    struct BarEdge: ViewModifier {
        func body(content: Content) -> some View { content.padding(.trailing, 4).frame(minWidth: 36, alignment: .trailing).offset(x: -4) }
    }
#endif

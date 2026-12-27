#if os(macOS)
    import DesignSystem
    import SwiftUI

    // The bars of a window with one page stand in its toolbar. In the window with the columns each column draws its own
    // (`DeskBar`), and the toolbar there has nothing in it.

    struct BarLead<Title: View>: ToolbarContent {
        let title: Title

        var body: some ToolbarContent { ToolbarItem(placement: .navigation) { title }.sharedBackgroundVisibility(.hidden) }
    }

    struct BarTail<Buttons: View>: ToolbarContent {
        @ViewBuilder let buttons: Buttons

        var body: some ToolbarContent {
            ToolbarItem(placement: .primaryAction) {
                HStack(spacing: BarLine.gap) { buttons }
                    .menuStyle(.button)
                    .buttonStyle(BarIcon())
                    .padding(.trailing, 4)
                    .frame(minWidth: 36, alignment: .trailing)
                    .offset(x: -4)
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }

    /// Without any item a window has no toolbar, and with it lower corners and a lower top.
    struct DeskBarCenter: ToolbarContent {
        var body: some ToolbarContent {
            ToolbarItem(placement: .principal) { Color.clear.frame(width: 1, height: 1).accessibilityHidden(true) }
                .sharedBackgroundVisibility(.hidden)
        }
    }
#endif

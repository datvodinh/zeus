#if os(macOS)
    import DesignSystem
    import SwiftUI

    // The bars of a window with one page stand in its toolbar. In the window with the columns each column draws its own
    // (`DeskBar`), and the toolbar there has nothing in it.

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

    /// The title in the middle. Without any item a window has no toolbar, and with it lower corners and a lower top.
    struct DeskBarCenter<Title: View>: ToolbarContent {
        @ViewBuilder let title: Title

        var body: some ToolbarContent { ToolbarItem(placement: .principal) { title }.sharedBackgroundVisibility(.hidden) }
    }

    extension DeskBarCenter where Title == NoTitle {
        init() { self.init { NoTitle() } }
    }

    struct NoTitle: View {
        var body: some View { Color.clear.frame(width: 1, height: 1).accessibilityHidden(true) }
    }
#endif

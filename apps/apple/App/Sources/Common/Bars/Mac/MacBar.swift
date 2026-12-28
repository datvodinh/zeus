#if os(macOS)
    import DesignSystem
    import SwiftUI

    /// Nothing, in the middle of the window's toolbar: without any item a window has none, and with it lower corners and a lower
    /// top. Every page draws its own bar (`DeskBar`).
    struct DeskBarCenter: ToolbarContent {
        var body: some ToolbarContent {
            ToolbarItem(placement: .principal) { Color.clear.frame(width: 1, height: 1).accessibilityHidden(true) }.sharedBackgroundVisibility(.hidden)
        }
    }
#endif

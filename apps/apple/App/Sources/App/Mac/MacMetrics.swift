#if os(macOS)
    import DesignSystem
    import SwiftUI

    /// The sizes of the Mac window (mac-spec v1.1, The window). The sidebar, the main column and the pane share the
    /// system's toolbar line and one input bar line (the composer keeps its bars 20 above the window's bottom edge).
    enum MacMetrics {
        static let sidebar: CGFloat = 306
        static let pane: CGFloat = 450
        /// The reading column: `min(720, width - 86)`. Machine tiles run to 1062.
        static let column: CGFloat = 720
        static let wide: CGFloat = 1062
        static let columnMargin: CGFloat = 86
        /// With the pane open, a window narrower than this hides the sidebar.
        static let tight: CGFloat = 1100
        /// A toolbar control.
        static let control: CGFloat = 40
    }

    /// Keeps a page to the reading column, centered in the main column: `min(limit, width - 86)` of text. Pages pad 16
    /// themselves, so the column is that much wider on each side and their text starts on its edge.
    struct MacColumn: ViewModifier {
        var limit = MacMetrics.column

        func body(content: Content) -> some View {
            content
                .frame(maxWidth: limit + 2 * Theme.S.edge)
                .padding(.horizontal, MacMetrics.columnMargin / 2 - Theme.S.edge)
                .frame(maxWidth: .infinity)
                .background(Theme.bg.ignoresSafeArea())
        }
    }
#endif

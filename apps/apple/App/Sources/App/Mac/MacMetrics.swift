#if os(macOS)
import SwiftUI

/// The sizes of the Mac window (mac-spec v1.0, The window). The sidebar, the main column and the pane share the
/// system's toolbar line, then one status line and one input bar line.
enum MacMetrics {
    static let sidebar: CGFloat = 306
    static let pane: CGFloat = 450
    /// The reading column: `min(720, width - 86)`. Machine tiles run to 1062.
    static let column: CGFloat = 720
    static let wide: CGFloat = 1062
    static let columnMargin: CGFloat = 86
    /// With the pane open, a window narrower than this hides the sidebar.
    static let tight: CGFloat = 1100
    /// An input bar's bottom edge sits 20 from the bottom of the window; the bar pads 8 of that itself.
    static let inputBottom: CGFloat = 12
    /// A toolbar control.
    static let control: CGFloat = 40
}

/// Keeps a page to the reading column, centered in the main column: `min(limit, width - 86)` of text. Pages pad 16
/// themselves, so the column is that much wider on each side and their text starts on its edge.
struct MacColumn: ViewModifier {
    var limit = MacMetrics.column

    func body(content: Content) -> some View {
        content
            .safeAreaPadding(.bottom, MacMetrics.inputBottom)
            .frame(maxWidth: limit + 2 * Theme.S.edge)
            .padding(.horizontal, MacMetrics.columnMargin / 2 - Theme.S.edge)
            .frame(maxWidth: .infinity)
            .background(Theme.bg.ignoresSafeArea())
    }
}
#endif

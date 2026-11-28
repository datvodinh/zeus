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

/// Keeps a page to the reading column, centered in the main column. Scroll views still run the full width, so the
/// pointer scrolls them from the margins; bars and rows stay inside the column.
struct MacColumn: ViewModifier {
    var limit = MacMetrics.column
    /// The 16 that pages pad themselves is taken off, so their text starts on the column's edge.
    var padded = true
    @State private var width: CGFloat = 0

    func body(content: Content) -> some View {
        let column = max(0, min(limit, width - MacMetrics.columnMargin)) + (padded ? 2 * Theme.S.edge : 0)
        content
            .safeAreaPadding(.horizontal, max(0, (width - column) / 2))
            .safeAreaPadding(.bottom, MacMetrics.inputBottom)
            .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
    }
}
#endif

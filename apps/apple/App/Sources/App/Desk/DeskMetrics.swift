import DesignSystem
import SwiftUI

/// The sizes of the desk, the Mac's window and the iPad's (mac-spec v1.1, The window). The sidebar, the main column
/// and the pane share the toolbar line and one input bar line (the composer keeps its bars 20 above the bottom edge).
enum DeskMetrics {
    static let sidebar: CGFloat = 306
    static let pane: CGFloat = 450
    /// The reading column: `min(720, width - 86)`. Machine tiles run to 1062.
    static let column: CGFloat = 720
    static let wide: CGFloat = 1062
    static let columnMargin: CGFloat = 86
    /// A toolbar control.
    static let control: CGFloat = 40
}

/// Keeps a page to the reading column, centered in the main column: `min(limit, width - 86)` of text. Pages pad 16
/// themselves, so the column is that much wider on each side and their text starts on its edge.
struct DeskColumn: ViewModifier {
    var limit = DeskMetrics.column

    func body(content: Content) -> some View {
        content
            .frame(maxWidth: limit + 2 * Theme.S.edge)
            .padding(.horizontal, DeskMetrics.columnMargin / 2 - Theme.S.edge)
            .frame(maxWidth: .infinity)
            .background(Theme.bg.ignoresSafeArea())
    }
}

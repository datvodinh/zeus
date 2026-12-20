import AppRules
import DesignSystem
import SwiftUI

/// The sizes of the desk, the Mac's window and the iPad's (design system 03, The Mac's window). The sidebar, the main
/// column and the pane share the toolbar line and one input bar line.
enum DeskMetrics {
    /// The Mac's columns are a pointer's and its sidebar drags; the iPad's keep their touch widths.
    static let columns = DeskColumns.of(mac: DeskLook.pointer)
    static let sidebar = CGFloat(columns.sidebar)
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

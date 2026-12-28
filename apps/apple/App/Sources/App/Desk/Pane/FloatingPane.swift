import DesignSystem
import SwiftUI

extension EnvironmentValues {
    /// How far the pane stands in from the window's edge. As a column of the window it does not.
    @Entry var paneEdge: CGFloat = 0
}

/// The pane as a card over the window, a little in from its edges. Its bar stands on the line of all bars.
struct FloatingPane: ViewModifier {
    /// A Mac's buttons are as far from its top as from its side.
    static var edge: CGFloat { Kit.pick(8, pad: 8, mac: 5) }

    @Environment(\.deskTop) private var top

    func body(content: Content) -> some View {
        let radius: CGFloat = Kit.pick(26, pad: 26, mac: 25)
        let edges = Edges(top: Kit.pointer ? Self.edge : top - Self.edge)
        content
            .safeAreaPadding(.bottom, HomeBar.high > 0 ? 0 : Self.edge)
            .padding(.trailing, Self.edge)
            .environment(\.ground, .float)
            .environment(\.paneEdge, Self.edge)
            .mask { Theme.rounded(radius).inset(by: PanelBack.line).modifier(edges) }
            .background { PanelBack(radius).modifier(edges) }
    }

    private struct Edges: ViewModifier {
        let top: CGFloat

        func body(content: Content) -> some View {
            content
                .padding(EdgeInsets(top: top, leading: 0, bottom: FloatingPane.edge, trailing: FloatingPane.edge))
                .ignoresSafeArea(edges: Kit.pointer ? .all : .bottom)
        }
    }
}

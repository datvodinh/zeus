import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var slim = false
}

struct DeskSheet: ViewModifier {
    /// What is left free beside it.
    static let side: CGFloat = 8

    @Environment(\.deskTop) private var top
    var slim = false

    func body(content: Content) -> some View {
        let corner: CGFloat = Kit.pick(26, pad: 26, mac: 18)
        let edges = Edges(top: top)
        content
            .safeAreaPadding(.top, Kit.pick(0, pad: 0, mac: 4))
            .safeAreaPadding(.bottom, HomeBar.high > 0 ? 0 : 8)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .padding(.trailing, Self.side)
            .environment(\.ground, .pane)
            .environment(\.slim, slim)
            .mask { Theme.rounded(corner).inset(by: PanelBack.line).modifier(edges) }
            .background { PanelBack(corner).modifier(edges) }
    }

    private struct Edges: ViewModifier {
        let top: CGFloat

        func body(content: Content) -> some View {
            content.padding(.trailing, DeskSheet.side).padding(.bottom, 8).padding(.top, top).ignoresSafeArea(edges: Kit.pointer ? .all : .bottom)
        }
    }
}

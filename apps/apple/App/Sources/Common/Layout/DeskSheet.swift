import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var slim = false
}

struct DeskSheet: ViewModifier {
    var slim = false

    func body(content: Content) -> some View {
        let shape = Theme.rounded(Kit.pick(26, pad: 26, mac: 18))
        content
            .safeAreaPadding(.bottom, Kit.pointer ? side : 0)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .padding(.trailing, side)
            .environment(\.ground, .pane)
            .environment(\.slim, slim)
            .mask { shape.modifier(Edges(side: side)) }
            .background { Color.clear.panel(Kit.pick(26, pad: 26, mac: 18)).modifier(Edges(side: side)) }
    }

    private var side: CGFloat { Kit.pick(12, pad: 12, mac: 8) }

    private struct Edges: ViewModifier {
        let side: CGFloat

        func body(content: Content) -> some View {
            content.padding(.trailing, side).padding(.bottom, side).padding(.top, Kit.pick(30, pad: 30, mac: side)).ignoresSafeArea()
        }
    }
}

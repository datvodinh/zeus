import DesignSystem
import SwiftUI

struct Dock<Inside: View>: View {
    @Environment(\.ground) private var ground
    @Environment(\.slim) private var slim
    var asks = false
    @ViewBuilder let inside: Inside

    var body: some View {
        let radius = asks ? Kit.now.radius.ask : Kit.pick(27, pad: slim ? 24 : 26, mac: slim ? 20 : 26)
        let shape = Theme.rounded(radius)
        ZStack(alignment: .bottom) { inside }
            .frame(maxWidth: .infinity, alignment: .leading)
            .clipShape(shape)
            .background { if asks || !Kit.wide || Kit.pointer && ground.narrow { shape.fill(under) } }
            .glassEffect(.regular, in: shape)
            .frame(maxWidth: Kit.wide && !slim ? 720 : .infinity)
            .padding(.horizontal, FeedStand.side(slim: slim))
            .padding(.top, 8)
            .modifier(DockLow())
            .frame(maxWidth: .infinity)
    }

    private var under: AnyShapeStyle { asks ? AnyShapeStyle(Theme.glassAsk) : Kit.wide ? AnyShapeStyle(Theme.glass) : AnyShapeStyle(Theme.glassLow) }
}

/// It stands as far from the foot of the window, or of a pane that floats, as from the sides of its column.
struct DockLow: ViewModifier {
    @Environment(\.paneEdge) private var edge
    @State private var up = Keyboard.up

    func body(content: Content) -> some View {
        content.padding(.bottom, Self.low(up: up, edge: edge)).animation(.keyboard, value: up).hearsKeyboard($up)
    }

    static func low(up: Bool = Keyboard.up, edge: CGFloat = 0) -> CGFloat {
        guard !up else { return 8 }
        let home = HomeBar.high > 0
        return Kit.wide ? home ? edge - 4 : 16 : home ? -10 : 14
    }
}

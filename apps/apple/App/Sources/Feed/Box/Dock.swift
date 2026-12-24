import DesignSystem
import SwiftUI

struct Dock<Inside: View>: View {
    @Environment(\.ground) private var ground
    @Environment(\.slim) private var slim
    var asks = false
    @ViewBuilder let inside: Inside

    var body: some View {
        let radius = asks ? Kit.now.radius.ask : Kit.pick(27, pad: slim ? 22 : 26, mac: slim ? 18 : 26)
        let shape = Theme.rounded(radius)
        ZStack(alignment: .bottom) { inside }
            .frame(maxWidth: .infinity, alignment: .leading)
            .clipShape(shape)
            .background { shape.fill(asks ? Theme.glassAsk : Theme.glass).opacity(asks || Kit.pointer && ground == .pane ? 1 : 0) }
            .glassEffect(.regular, in: shape)
            .frame(maxWidth: Kit.wide && !slim ? 720 : .infinity)
            .padding(.horizontal, slim ? 8 : Kit.pick(16, pad: 28, mac: 28))
            .padding(.top, 8)
            .modifier(DockLow(slim: slim, panel: ground == .pane))
            .frame(maxWidth: .infinity)
    }
}

private struct DockLow: ViewModifier {
    let slim: Bool
    let panel: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            let up = KeyboardWatch.shared.up
            content.padding(.bottom, up ? 8 : low).animation(.keyboard, value: up)
        #else
            content.padding(.bottom, low)
        #endif
    }

    private var low: CGFloat {
        let home = HomeBar.high > 0
        guard Kit.wide else { return home ? -10 : 14 }
        return (slim ? 8 : panel ? 12 : 16) - (home ? panel ? 12 : 20 : 0)
    }
}

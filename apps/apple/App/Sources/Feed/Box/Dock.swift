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
            .background { if asks || !Kit.wide || Kit.pointer && ground == .pane { shape.fill(under) } }
            .modifier(DockGlass(shape: shape))
            .frame(maxWidth: Kit.wide && !slim ? 720 : .infinity)
            .padding(.horizontal, slim ? 8 : Kit.pick(16, pad: 28, mac: 28))
            .padding(.top, 8)
            .modifier(DockLow(slim: slim, panel: ground == .pane))
            .frame(maxWidth: .infinity)
    }

    private var under: AnyShapeStyle { asks ? AnyShapeStyle(Theme.glassAsk) : Kit.wide ? AnyShapeStyle(Theme.glass) : AnyShapeStyle(Theme.glassLow) }
}

private struct DockGlass<S: Shape>: ViewModifier {
    let shape: S

    func body(content: Content) -> some View {
        #if os(macOS)
            if MacTrial.words.contains("no-glass") { content.background(Theme.bg2, in: shape) } else { content.glassEffect(.regular, in: shape) }
        #else
            content.glassEffect(.regular, in: shape)
        #endif
    }
}

private struct DockLow: ViewModifier {
    let slim: Bool
    let panel: Bool
    @State private var up = Keyboard.up

    func body(content: Content) -> some View {
        content.padding(.bottom, up ? 8 : low).animation(.keyboard, value: up).hearsKeyboard($up)
    }

    private var low: CGFloat {
        let home = HomeBar.high > 0
        guard Kit.wide else { return home ? -10 : 14 }
        return (slim ? 8 : panel ? 12 : 16) - (home ? panel ? 12 : 20 : 0)
    }
}

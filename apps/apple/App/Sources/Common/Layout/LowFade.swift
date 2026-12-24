import DesignSystem
import SwiftUI

extension View {
    func lower<Bar: View>(@ViewBuilder _ bar: () -> Bar) -> some View { modifier(Lower(bar: bar())) }
}

private struct Lower<Bar: View>: ViewModifier {
    let bar: Bar

    func body(content: Content) -> some View {
        if Kit.wide {
            content.safeAreaInset(edge: .bottom, spacing: 0) { bar.modifier(LowFade()) }
        } else {
            content.safeAreaBar(edge: .bottom, spacing: 0) { bar }
        }
    }
}

private struct LowFade: ViewModifier {
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        let color = ground == .pane ? Theme.panelBottom : ground.back
        let marks: [(Double, Double)] = [(1, 0), (1, 0.24), (0.88, 0.5), (0.45, 0.76), (0, 1)]
        content.background {
            LinearGradient(stops: marks.map { .init(color: color.opacity($0.0), location: $0.1) }, startPoint: .bottom, endPoint: .top)
                .padding(.top, -28)
                .ignoresSafeArea(.container, edges: .bottom)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
    }
}

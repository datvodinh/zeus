import DesignSystem
import SwiftUI

struct TopFade: ViewModifier {
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        #if os(macOS)
            content
                .scrollEdgeEffectHidden(true, for: .top)
                .overlay(alignment: .top) {
                    LinearGradient(stops: stops, startPoint: .top, endPoint: .bottom)
                        .frame(height: ground == .pane ? 64 : 70)
                        .ignoresSafeArea(edges: .top)
                        .allowsHitTesting(false)
                        .accessibilityHidden(true)
                }
        #else
            content
        #endif
    }

    private var stops: [Gradient.Stop] {
        let color = ground == .pane ? Theme.panelTop : Theme.bg
        let marks: [(Double, Double)] = ground == .pane ? [(1, 0.76), (0.8, 0.83), (0.35, 0.93), (0, 1)] : [(1, 0.7), (0.82, 0.79), (0.4, 0.9), (0, 1)]
        return [.init(color: color, location: 0)] + marks.map { .init(color: color.opacity($0.0), location: $0.1) }
    }
}

import DesignSystem
import SwiftUI

struct TopFade: ViewModifier {
    func body(content: Content) -> some View {
        #if os(macOS)
            content.scrollEdgeEffectHidden(true, for: .all).overlay(alignment: .top) { if !without("shade") { TopShade().ignoresSafeArea(edges: .top) } }
        #else
            content.scrollEdgeEffectHidden(Kit.wide, for: .all)
        #endif
    }
}

struct TopShade: View {
    @Environment(\.ground) private var ground
    var above: CGFloat = 0

    var body: some View {
        let pane = ground == .pane
        let color = pane ? Theme.panelTop : Theme.bg
        let marks: [(Double, Double)] = pane ? [(1, 0.76), (0.8, 0.83), (0.35, 0.93), (0, 1)] : [(1, 0.7), (0.82, 0.79), (0.4, 0.9), (0, 1)]
        let stops = [Gradient.Stop(color: color, location: 0)] + marks.map { .init(color: color.opacity($0.0), location: $0.1) }
        let above = pane && Kit.pointer ? 6 : above
        VStack(spacing: 0) {
            if above > 0 { color.frame(height: above) }
            LinearGradient(stops: stops, startPoint: .top, endPoint: .bottom).frame(height: pane ? 64 : 70)
        }
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}

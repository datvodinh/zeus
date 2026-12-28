import DesignSystem
import SwiftUI

/// The system's own edge under a bar. The desk leaves it out: an iPad has a softer one (`SoftTop`), and on a Mac everything
/// stops at the line under the bar.
struct TopFade: ViewModifier {
    func body(content: Content) -> some View { content.scrollEdgeEffectHidden(Kit.wide, for: .all) }
}

/// What the top of a thread stands on, on a phone.
struct TopShade: View {
    var above: CGFloat = 0

    var body: some View {
        let marks: [(Double, Double)] = [(1, 0), (1, 0.7), (0.82, 0.79), (0.4, 0.9), (0, 1)]
        VStack(spacing: 0) {
            if above > 0 { Theme.bg.frame(height: above) }
            LinearGradient(stops: marks.map { .init(color: Theme.bg.opacity($0.0), location: $0.1) }, startPoint: .top, endPoint: .bottom).frame(height: 70)
        }
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}

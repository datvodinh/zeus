import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

extension View {
    func lower<Bar: View>(@ViewBuilder _ bar: () -> Bar) -> some View { modifier(Lower(bar: bar())) }
}

private struct Lower<Bar: View>: ViewModifier {
    let bar: Bar

    func body(content: Content) -> some View {
        if Kit.wide {
            content.safeAreaInset(edge: .bottom, spacing: 0) { bar.modifier(LowFade()) }
        } else {
            content.modifier(LowEdge()).safeAreaBar(edge: .bottom, spacing: 0) { bar }
        }
    }
}

/// The system blurs what lies under the bar, and puts that blur where the bar will be before the bar is there: it ran
/// over the last lines with a hard edge while the keyboard came up. So it is away until the bar has arrived.
private struct LowEdge: ViewModifier {
    @State private var rose: Date?

    func body(content: Content) -> some View {
        #if os(iOS)
            content
                .scrollEdgeEffectHidden(rose != nil, for: .bottom)
                .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillShowNotification)) { _ in rose = Date() }
                .task(id: rose) {
                    guard rose != nil else { return }
                    try? await Task.sleep(for: .milliseconds(450))
                    if !Task.isCancelled { withAnimation(.fade) { rose = nil } }
                }
        #else
            content
        #endif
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

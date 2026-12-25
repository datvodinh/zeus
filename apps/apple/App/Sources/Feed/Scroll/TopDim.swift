import DesignSystem
import SwiftUI

/// What the system lays over a feed under the bar of an iPhone's page. It does so only on a page that stands still: while
/// one opens or closes, a white message under the bar lit up the top of the screen.
struct TopDim: ViewModifier {
    private static let past: CGFloat = 28
    private static let marks: [(Double, Double)] = [(0.78, 0), (0.57, 0.1), (0.55, 0.5), (0.48, 0.68), (0.26, 0.8), (0.08, 0.92), (0, 1)]

    @State private var here = false
    @State private var dimmed = false

    func body(content: Content) -> some View {
        #if os(iOS)
            content
                .overlay(alignment: .top) { if !Kit.wide { shade } }
                .modifier(Arrived(here: $here))
                .task(id: here) {
                    if here { try? await Task.sleep(for: .milliseconds(150)) }
                    if !Task.isCancelled { withAnimation(here ? .fade : nil) { dimmed = here } }
                }
        #else
            content
        #endif
    }

    private var shade: some View {
        Color.clear
            .frame(height: Self.past)
            .background {
                LinearGradient(
                    stops: Self.marks.map { .init(color: Theme.bg.opacity($0.0), location: $0.1) }, startPoint: .top, endPoint: .bottom
                )
                .ignoresSafeArea(edges: .top)
            }
            .opacity(here && dimmed ? 0 : 1)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

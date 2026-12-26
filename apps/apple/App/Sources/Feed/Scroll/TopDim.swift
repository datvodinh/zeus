import DesignSystem
import SwiftUI

/// What the system lays over a feed under the bar of an iPhone's page. It does so only on a page that stands still: while
/// one opens or closes, a white message under the bar lit up the top of the screen. This takes a message only as far to
/// the ground as the system does, also while both lie there, so nobody sees the system take over.
struct TopDim: ViewModifier {
    private static let past: CGFloat = 28
    private static let marks: [(left: Double, covers: Double, at: Double)] = [
        (0.3, 1, 0), (0.45, 1, 0.1), (0.47, 1, 0.5), (0.47, 0.8, 0.68), (0.47, 0.4, 0.8), (0.47, 0.1, 0.92), (0.47, 0, 1)
    ]

    @Environment(\.colorScheme) private var scheme
    @State private var here = false
    @State private var done = false

    func body(content: Content) -> some View {
        #if os(iOS)
            content
                .overlay(alignment: .top) { if !Kit.wide, !(here && done) { shade } }
                .modifier(Arrived(here: $here))
                .task(id: here) {
                    if here { try? await Task.sleep(for: .milliseconds(600)) }
                    if !Task.isCancelled { done = here }
                }
        #else
            content
        #endif
    }

    private var shade: some View {
        let stops = Self.marks.map {
            Gradient.Stop(color: Theme.bg.mix(with: Theme.accent, by: $0.left, in: .device).opacity($0.covers), location: $0.at)
        }
        return Color.clear
            .frame(height: Self.past)
            .background { LinearGradient(stops: stops, startPoint: .top, endPoint: .bottom).ignoresSafeArea(edges: .top) }
            .blendMode(scheme == .dark ? .darken : .lighten)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

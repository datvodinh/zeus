import DesignSystem
import SwiftUI

/// What the system lays over a feed under the bar of an iPhone's page. It does so only on a page that stands still: while
/// one opens or closes, a white message under the bar lit up the top of the screen. Until then this covers as much at
/// each height as the system does there, measured from films, so nobody sees the system take over.
struct TopDim: ViewModifier {
    private static let past: CGFloat = 34
    private static let covers: [(part: Double, at: Double)] = [
        (0.605, 0), (0.573, 0.16), (0.525, 0.4), (0.5, 0.5), (0.437, 0.56), (0.367, 0.64), (0.313, 0.69), (0.218, 0.75), (0.125, 0.827), (0.048, 0.9),
        (0.016, 0.96), (0, 1)
    ]
    private static let light = 0.825

    @Environment(\.colorScheme) private var scheme
    @State private var here = false

    func body(content: Content) -> some View {
        #if os(iOS)
            content
                .overlay(alignment: .top) { if !Kit.wide, !here { shade } }
                .modifier(Arrived(here: $here))
        #else
            content
        #endif
    }

    private var shade: some View {
        let much = scheme == .dark ? 1 : Self.light
        let stops = Self.covers.map { Gradient.Stop(color: Theme.bg.opacity($0.part * much), location: $0.at) }
        return Color.clear
            .frame(height: Self.past)
            .background { LinearGradient(stops: stops, startPoint: .top, endPoint: .bottom).ignoresSafeArea(edges: .top) }
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

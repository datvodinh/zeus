import AppRules
import DesignSystem
import SwiftUI

/// The soft edge at the top of a page on an iPad. A feed has its own, below what it lays over itself (`OverFeed`). On a Mac
/// everything stops at the line under the bar.
struct SoftTop: ViewModifier {
    var feeds = false

    func body(content: Content) -> some View {
        #if os(iOS)
            content.overlay(alignment: .top) { if Kit.wide, !feeds { SoftBand(reach: .bar).ignoresSafeArea(edges: .top) } }
        #else
            content
        #endif
    }
}

/// The edge over a feed, while anything lies above its page: a chat at its beginning stands clear below the bar.
struct OverFeed: ViewModifier {
    @State private var under = false

    func body(content: Content) -> some View {
        #if os(iOS)
            content
                .onScrollGeometryChange(for: Bool.self) {
                    Kit.wide && $0.contentOffset.y + $0.contentInsets.top > 1
                } action: { _, now in
                    under = now
                }
                .overlay(alignment: .top) {
                    if Kit.wide { SoftBand(reach: .feed).opacity(under ? 1 : 0).animation(.fade, value: under).ignoresSafeArea(edges: .top) }
                }
        #else
            content
        #endif
    }
}

#if os(iOS)
    /// What scrolls under the glass of an iPad's bars blurs toward the top and goes under a veil of the ground's own color, as
    /// at the top of a phone (`SoftEdge`).
    struct SoftBand: View {
        /// How far down it goes.
        enum Reach {
            /// To where a list begins below the bar.
            case bar
            /// Over the first line below the bar, for a feed.
            case feed
        }

        private static let marks = stride(from: 0.0, through: 1, by: 0.1).map(\.self)

        @Environment(\.deskTop) private var top
        @Environment(\.ground) private var ground
        let reach: Reach

        var body: some View {
            let color = ground == .side ? Theme.panelTop : Theme.bg
            Softened()
                .overlay {
                    LinearGradient(
                        stops: Self.marks.map { .init(color: color.opacity(SoftEdge.pad.veil($0)), location: $0) }, startPoint: .top, endPoint: .bottom)
                }
                .frame(height: top + (reach == .feed ? 91 : BarLine.high + 12))
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
    }
#endif

import DesignSystem
import SwiftUI

/// What scrolls under the bar of a chat, or of a page in the pane, blurs toward the top edge, and nothing else happens to
/// it: no shade and no tint, so a white message stays white.
struct TopBlur: View {
    /// How far down from the window's top it reaches.
    enum Reach {
        /// To the bar's end: a list begins right below it.
        case bar
        /// Over the first line below the bar, for a feed.
        case feed
    }

    @Environment(\.deskTop) private var top
    let reach: Reach

    var body: some View {
        Softened()
            .frame(height: high)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }

    private var high: CGFloat {
        switch reach {
        case .bar: Kit.pick(0, pad: top + BarLine.high, mac: 56)
        case .feed: Kit.pick(0, pad: top + 95, mac: 72)
        }
    }
}

/// The blur of a page in the pane that is no feed. A feed has its own, below what it lays over itself.
struct OverPane: ViewModifier {
    @Environment(\.barPlace) private var place
    var feeds = false

    func body(content: Content) -> some View {
        content.overlay(alignment: .top) { if Kit.wide, place != .page, !feeds { TopBlur(reach: .bar).ignoresSafeArea(edges: .top) } }
    }
}

/// The blur over a feed, while anything lies above its page: a chat at its beginning stands clear below the bar.
struct OverFeed: ViewModifier {
    @State private var under = false

    func body(content: Content) -> some View {
        content
            .onScrollGeometryChange(for: Bool.self) {
                Kit.wide && $0.contentOffset.y + $0.contentInsets.top > 1
            } action: { _, now in
                under = now
            }
            .overlay(alignment: .top) {
                if Kit.wide { TopBlur(reach: .feed).opacity(under ? 1 : 0).animation(.fade, value: under).ignoresSafeArea(edges: .top) }
            }
    }
}

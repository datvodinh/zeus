import AppRules
import DesignSystem
import SwiftUI

/// The soft edge at the top of a page on the desk. A feed has its own, below what it lays over itself (`OverFeed`).
struct SoftTop: ViewModifier {
    var feeds = false

    func body(content: Content) -> some View {
        content.overlay(alignment: .top) { if Kit.wide, !feeds { SoftBand(reach: .bar).ignoresSafeArea(edges: .top) } }
    }
}

/// The edge over a feed, while anything lies above its page: a chat at its beginning stands clear below the bar.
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
                if Kit.wide { SoftBand(reach: .feed).opacity(under ? 1 : 0).animation(.fade, value: under).ignoresSafeArea(edges: .top) }
            }
    }
}

/// What scrolls under the glass of the bars blurs toward the top and goes under a veil of the ground's own color, as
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
        let high = top + BarLine.high + (reach == .feed ? Kit.pick(43, pad: 43, mac: 24) : Kit.pick(12, pad: 12, mac: 10))
        Group {
            if ground == .float { solid(high) } else { soft }
        }
        .frame(height: high)
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }

    private var soft: some View {
        Group { if Try.off("band") { Color.clear } else { Softened() } }.overlay {
            LinearGradient(
                stops: Self.marks.map { .init(color: ground.back.opacity(SoftEdge.desk.veil($0)), location: $0) }, startPoint: .top, endPoint: .bottom)
        }
    }

    /// Under a title without glass nothing may show.
    private func solid(_ high: CGFloat) -> some View {
        LinearGradient(
            stops: [.init(color: ground.back, location: 1 - 12 / high), .init(color: ground.back.opacity(0), location: 1)], startPoint: .top,
            endPoint: .bottom)
    }
}

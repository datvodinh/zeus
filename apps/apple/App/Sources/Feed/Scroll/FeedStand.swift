import AppRules
import SwiftUI

#if os(iOS)
    import UIKit
#endif

@MainActor
final class FeedStand {
    nonisolated static let column = "feed-column"

    var near = true
    var still = false
    var touched = false
    var settled = 0
    var unfolds: ((Bool) -> Void)?
    var left: CGFloat = 0
    private(set) var moving = false
    private let opened = Date()
    var glide: Glide?
    #if os(iOS)
        weak var scroll: UIScrollView?
        weak var content: UIView?
    #else
        weak var scroll: NSScrollView?
    #endif

    var sinceOpenMs: Int { Int(Date().timeIntervalSince(opened) * 1000) }

    var rides: Bool { FeedLaying.rides(near: near, moving: moving, still: still, sinceOpenMs: sinceOpenMs) }

    func moves(_ phase: ScrollPhase) {
        moving = phase == .tracking || phase == .interacting || phase == .decelerating
        if phase == .interacting { touched = true }
    }

    func stands(left: CGFloat) {
        self.left = left
        if FeedLaying.near(left: left) { near = true } else if moving { near = false }
    }
}

extension EnvironmentValues {
    @Entry var feedStand: FeedStand?
}

struct FeedGeometry: Equatable {
    let high: CGFloat
    let wide: CGFloat
    let room: CGFloat
    let low: CGFloat
    let left: CGFloat

    init() { (high, wide, room, low, left) = (0, 0, 0, 0, 0) }

    init(_ g: ScrollGeometry) {
        high = g.contentSize.height.rounded()
        wide = g.containerSize.width.rounded()
        low = g.contentInsets.bottom.rounded()
        room = (g.containerSize.height - g.contentInsets.bottom).rounded()
        left = (g.contentSize.height + g.contentInsets.bottom - g.visibleRect.maxY).rounded()
    }
}

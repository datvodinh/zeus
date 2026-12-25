import AppRules
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

@MainActor
final class FeedStand {
    nonisolated static let column = "feed-column"
    static var gap: CGFloat { Kit.pick(12, pad: 14, mac: 14) }

    var near = true
    var still = false
    var unfolding = false
    var touched = false
    var settled = 0
    var unfolds: ((Bool) -> Void)?
    var left: CGFloat = 0
    private(set) var seen: FeedGeometry?
    var sees: (() -> Void)?
    var wants: ((String) -> Bool)?
    private(set) var moving = false
    private let opened = Date()
    private var stray: Task<Void, Never>?
    private var followed: (glides: Bool, at: Date)?
    var glide: Glide?
    #if os(iOS)
        weak var scroll: UIScrollView?
        weak var content: UIView?
    #else
        weak var scroll: NSScrollView?
    #endif

    var sinceOpenMs: Int { Int(Date().timeIntervalSince(opened) * 1000) }

    var rides: Bool { FeedLaying.rides(near: near, moving: moving, still: still, sinceOpenMs: sinceOpenMs) }

    /// Which way the feed goes along with the box and the keyboard. A movement that SwiftUI began it also ends.
    func glides(from was: FeedGeometry, to now: FeedGeometry) -> Bool {
        let own = followed.map { !$0.glides && Date().timeIntervalSince($0.at) * 1000 < Double(FeedLaying.followsMs) } ?? false
        let glides = !own && FeedLaying.glides(high: now.high, page: now.page, was: was.low, low: now.low, keyboard: Keyboard.high)
        followed = (glides, Date())
        return glides
    }

    private var strays: Bool { FeedLaying.strays(near: near, moving: moving, still: still, touched: touched, left: left) }

    func moves(_ phase: ScrollPhase) {
        moving = phase == .tracking || phase == .interacting || phase == .decelerating
        if phase == .interacting { touched = true }
    }

    func looks(at now: FeedGeometry) {
        seen = now
        sees?()
    }

    /// Moves the feed along with rows that were moved by as much, so that nothing on screen changes.
    func shifts(by: CGFloat) {
        guard let scroll else { return }
        #if os(iOS)
            UIView.performWithoutAnimation { scroll.contentOffset.y += by }
        #else
            let clip = scroll.contentView
            clip.scroll(to: NSPoint(x: clip.bounds.minX, y: clip.bounds.minY + by))
            scroll.reflectScrolledClipView(clip)
        #endif
    }

    func stands(left: CGFloat, rose: Bool) {
        self.left = left
        let rose = rose && sinceOpenMs >= FeedLaying.settleMs
        if rose { touched = true }
        if FeedLaying.near(left: left) { near = true } else if moving || unfolding || rose { near = false }
    }

    func returns(_ back: @escaping @MainActor () -> Void) {
        stray?.cancel()
        guard strays else { return }
        stray = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(FeedLaying.strayMs))
            if !Task.isCancelled, self?.strays == true { back() }
        }
    }
}

extension EnvironmentValues {
    @Entry var feedStand: FeedStand?
}

struct FeedGeometry: Equatable {
    let high: CGFloat
    let wide: CGFloat
    let room: CGFloat
    let page: CGFloat
    let tall: CGFloat
    let low: CGFloat
    let left: CGFloat

    init(_ g: ScrollGeometry) {
        high = g.contentSize.height.rounded()
        wide = g.containerSize.width.rounded()
        tall = g.visibleRect.height.rounded()
        low = g.contentInsets.bottom.rounded()
        room = (g.containerSize.height - g.contentInsets.bottom).rounded()
        page = (g.containerSize.height - g.contentInsets.top).rounded()
        left = (g.contentSize.height + g.contentInsets.bottom - g.visibleRect.maxY).rounded()
    }

    func rose(from was: Self) -> Bool {
        left > was.left && high == was.high && wide == was.wide && room == was.room && low == was.low
    }
}

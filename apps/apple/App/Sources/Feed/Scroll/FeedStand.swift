import AppRules
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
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
    private(set) var moving = false
    private let opened = Date()
    private var led = Date.distantPast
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

    /// The app is about to bring a row on screen that you asked for.
    func leads() {
        touched = true
        led = Date()
    }

    func ends() {
        near = true
        led = .distantPast
    }

    func stands(left: CGFloat, rose: Bool) {
        self.left = left
        let rose = rose && sinceOpenMs >= FeedLaying.settleMs
        if rose { touched = true }
        let asked = Date().timeIntervalSince(led) * 1000 < Double(FeedLaying.strayMs)
        near = FeedLaying.stays(near: near, left: left, taken: moving || unfolding || rose || asked)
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
    let low: CGFloat
    let left: CGFloat

    init(_ g: ScrollGeometry) {
        high = g.contentSize.height.rounded()
        wide = g.containerSize.width.rounded()
        low = g.contentInsets.bottom.rounded()
        room = (g.containerSize.height - g.contentInsets.bottom).rounded()
        page = (g.containerSize.height - g.contentInsets.top).rounded()
        left = (g.contentSize.height + g.contentInsets.bottom - g.visibleRect.maxY).rounded()
    }

    func rose(from was: Self) -> Bool {
        left > was.left && high == was.high && wide == was.wide && room == was.room && low == was.low
    }
}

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
    /// At its very end, not only near it.
    private(set) var ends = true
    var holds = false
    var touched = false
    var settled = 0
    /// What the feed shows of it. None of these may hold the stand, or a page you left stays in memory for good.
    var onFold: ((Int) -> Void)?
    var onNews: (() -> Void)?
    /// The rows that show only their end until they stand, and how each shows all of itself.
    var whole: [String: () -> Void] = [:]
    var left: CGFloat = 0
    var page: CGFloat = 0
    var last: String?
    /// Something long takes the rest of its room, above the page where nobody sees it.
    private(set) var fills = false
    private(set) var moving = false
    /// The page is on a way of its own.
    private var going = false
    private(set) var sinceOpenMs = 0
    private var laidMs = 0
    private var folds = 0 { didSet { onFold?(folds) } }
    private var led = Date.distantPast
    private var stray: Task<Void, Never>?
    weak var glide: Glide?
    #if os(iOS)
        weak var scroll: UIScrollView?
        weak var content: UIView?
    #else
        weak var scroll: NSScrollView?
    #endif

    var unfolding: Bool { folds > 0 }

    private var still: Bool { holds || unfolding }

    var rests: Bool { FeedLaying.rests(sinceOpenMs: sinceOpenMs, sinceLaidMs: sinceOpenMs - laidMs) }

    var rides: Bool { FeedLaying.rides(ends: ends, moving: moving, still: still, rests: rests) }

    var follows: Bool { FeedLaying.follows(near: near, moving: moving, still: still, sinceOpenMs: sinceOpenMs) }

    /// The app has just brought a row on screen that you asked for.
    private var asked: Bool { Date().timeIntervalSince(led) * 1000 < Double(FeedLaying.strayMs) }

    private var strays: Bool { FeedLaying.strays(near: near, moving: moving, still: still, touched: touched, left: left) }

    /// The feed comes onto the screen, for the first time or once more.
    func opens() {
        sinceOpenMs = 0
        laidMs = 0
        settled = 0
    }

    func ticks() { sinceOpenMs += FeedLaying.tickMs }

    /// One of its rows found its place.
    func lays() { if !rests { laidMs = sinceOpenMs } }

    /// One of its rows starts to unfold or to fold, or is done with it.
    func unfolds(_ on: Bool) {
        touched = true
        #if DEBUG && os(iOS)
            if on { ChromeProbe.shared.folds() }
        #endif
        if on {
            folds += 1
        } else {
            Task {
                try? await Task.sleep(for: .milliseconds(120))
                folds -= 1
            }
        }
    }

    /// There is more or less to read in it than before.
    func grows(_ was: Int, _ now: Int) {
        if FeedLaying.fresh(near: near, was: was, now: now) { onNews?() }
    }

    /// How much a row shows of itself as it comes in. A lazy stack lets go of what is much further away than a page.
    var most: CGFloat { rides && page > 0 ? page : .infinity }

    func fill() {
        fills = true
        Task {
            try? await Task.sleep(for: .milliseconds(100))
            fills = false
        }
    }

    /// Whether something that has just come in shows all of itself only now, because you are about to scroll to it.
    func moves(_ phase: ScrollPhase) -> Bool {
        moving = phase == .tracking || phase == .interacting || phase == .decelerating
        going = phase == .animating
        if phase == .interacting { touched = true }
        guard moving, !whole.isEmpty else { return false }
        fill()
        for shows in whole.values { shows() }
        whole = [:]
        return true
    }

    /// The app is about to bring a row on screen that you asked for.
    func leads() {
        touched = true
        led = Date()
    }

    /// You go to its end: it opens there once more.
    func goesToItsEnd() {
        (near, ends) = (true, true)
        touched = false
        led = .distantPast
        opens()
    }

    func stands(left: CGFloat, rose: Bool) {
        let mistaken = rose && !asked && isAtItsEnd
        self.left = mistaken ? 0 : left
        let rose = rose && !mistaken && sinceOpenMs >= FeedLaying.settleMs
        if mistaken { FeedLog.say("SwiftUI is mistaken: \(left)") }
        if rose { FeedLog.say("rose to \(left)") }
        if rose { touched = true }
        let taken = moving || unfolding || rose || asked
        near = FeedLaying.stays(near: near, left: self.left, taken: taken)
        ends = FeedLaying.ends(ends, left: self.left, taken: taken)
    }

    func returns(_ back: @escaping @MainActor () -> Void) {
        stray?.cancel()
        guard strays else { return }
        stray = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(FeedLaying.strayMs))
            if !Task.isCancelled, self?.strays == true { FeedLog.say("strays, back"); back() }
        }
    }

    #if os(iOS)
        private var isAtItsEnd: Bool { false }
    #else
        /// Where the page stood when it was last at its end.
        private var end: CGFloat?

        /// Where the page really is. A Mac's SwiftUI is wrong about that for a while when a feed grew twice in two frames.
        private var isAtItsEnd: Bool { scroll.map { abs(Glide.left(in: $0)) <= 2 } ?? false }

        /// The page or its end moved.
        func looks() {
            if isAtItsEnd { end = scroll?.contentView.bounds.minY }
        }

        /// Holds a page at its end when that went on without it. SwiftUI does so for the first of two changes in two
        /// frames, and not for the second.
        func keeps(arrives: Bool = false) {
            guard let scroll, ends, !moving, !going, !still, !asked, !isAtItsEnd else { return }
            let clip = scroll.contentView
            guard arrives || clip.bounds.minY == end else {
                FeedLog.say("keeps not, at \(clip.bounds.minY), the end was \(end ?? -1), left \(Glide.left(in: scroll))")
                return
            }
            FeedLog.say("keeps by \(Glide.left(in: scroll)) arrives \(arrives)")
            if FeedLog.set("FEED_NOKEEPS") { return }
            clip.scroll(to: NSPoint(x: clip.bounds.minX, y: clip.bounds.minY + Glide.left(in: scroll)))
            scroll.reflectScrolledClipView(clip)
        }
    #endif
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
    /// What shows of the feed, down to the message box and up to the top of the screen.
    let page: CGFloat

    init(_ g: ScrollGeometry) {
        high = g.contentSize.height.rounded()
        wide = g.containerSize.width.rounded()
        low = g.contentInsets.bottom.rounded()
        room = g.containerSize.height.rounded()
        left = (g.contentSize.height + g.contentInsets.bottom - g.visibleRect.maxY).rounded()
        page = max(0, g.visibleRect.height - g.contentInsets.bottom).rounded()
    }

    func rose(from was: Self) -> Bool {
        left > was.left && high == was.high && wide == was.wide && room == was.room && low == was.low
    }
}

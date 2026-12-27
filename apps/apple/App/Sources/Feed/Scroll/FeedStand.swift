import AppRules
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

@MainActor
final class FeedStand {
    nonisolated static let column = "feed-column"
    /// No feed is wider, whatever its page is.
    nonisolated static let widest: CGFloat = 776
    static var gap: CGFloat { Kit.pick(12, pad: 14, mac: 14) }

    var near = true
    /// At its very end, not only near it.
    private(set) var ends = true
    /// It changes its width, and keeps to its end until that is over.
    private(set) var holds = false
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
    private(set) var sinceOpenMs = 0
    private var laidMs = 0
    private var folds = 0 { didSet { onFold?(folds) } }
    private var led = Date.distantPast
    private var went = Date.distantPast
    private var alone = Date.distantPast
    private var until = Date.distantPast
    private var holding: Task<Void, Never>?
    private var stray: Task<Void, Never>?
    weak var glide: Glide?
    /// The message whose tools show.
    weak var pointed: Pointed?
    let quiet = Quiet()
    let looks = Looks()
    #if os(iOS)
        weak var scroll: UIScrollView?
        weak var content: UIView?
    #else
        weak var scroll: NSScrollView? {
            didSet {
                quiet.page = scroll
                bar(shows: false)
            }
        }
    #endif

    var unfolding: Bool { folds > 0 }

    private var still: Bool { holds || unfolding || Date().timeIntervalSince(alone) < FeedArrivals.arrives }

    var rests: Bool { FeedLaying.rests(sinceOpenMs: sinceOpenMs, sinceLaidMs: sinceOpenMs - laidMs) }

    var rides: Bool { FeedLaying.rides(ends: ends, moving: moving, still: still, rests: rests) }

    /// It opens, you scroll, or its rows are on their way: what lies under the pointer is only passing by.
    var flows: Bool { moving || !rests || Date().timeIntervalSince(went) < FeedArrivals.arrives }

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

    /// It leaves the screen, perhaps in the middle of a movement.
    func leaves() {
        moving = false
        quiet.moves(false)
        lets()
    }

    func ticks() { sinceOpenMs += FeedLaying.tickMs }

    /// The bar of a page that looks for its end as it opens would show for a moment, though you have not moved it.
    func bar(shows: Bool) {
        #if os(macOS)
            guard let scroll, shows || scroll.scrollerStyle == .overlay else { return }
            scroll.verticalScroller?.alphaValue = shows ? 1 : 0
        #endif
    }

    /// One of its rows found its place.
    func lays() { if !rests { laidMs = sinceOpenMs } }

    /// One of its rows starts to unfold or to fold, or is done with it.
    func unfolds(_ on: Bool) {
        touched = true
        if on {
            folds += 1
        } else {
            Task {
                try? await Task.sleep(for: .milliseconds(120))
                folds -= 1
            }
        }
    }

    /// Its width changes, now and perhaps some more. No state of the feed says so: all of it would be gone through for
    /// each step of an edge that is dragged.
    func holds(_ over: @escaping @MainActor () -> Void) {
        until = Date().addingTimeInterval(Double(FeedLaying.holdMs) / 1000)
        guard !holds else { return }
        holds = true
        holding = Task { [weak self] in
            while let left = self?.until.timeIntervalSinceNow, left > 0 {
                try? await Task.sleep(for: .seconds(left))
                if Task.isCancelled { return }
            }
            self?.holds = false
            over()
        }
    }

    func lets() {
        holding?.cancel()
        holds = false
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
        let rested = !moving
        moving = phase == .tracking || phase == .interacting || phase == .decelerating
        quiet.moves(moving)
        if moving { bar(shows: true) }
        #if os(macOS)
            if moving, rested { Pointed.starts(in: self) }
        #endif
        if phase == .interacting { touched = true }
        if phase == .animating { goes() }
        guard moving, !whole.isEmpty else { return false }
        fill()
        for shows in whole.values { shows() }
        whole = [:]
        return true
    }

    /// Its rows, or all of it, start on a way.
    func goes() { went = Date() }

    /// The page itself moves for what changes in it, and none of its rows.
    func goesAlone() {
        alone = Date()
        #if DEBUG && os(iOS)
            ChromeProbe.shared.folds()
        #endif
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
            if !Task.isCancelled, self?.strays == true { back() }
        }
    }

    #if os(iOS)
        private var isAtItsEnd: Bool { false }
    #else
        /// Trial only: where SwiftUI believes that the page stands, beside where it does.
        var said: CGFloat = 0

        func compares() {
            guard let scroll, !moving else { return }
            let (clip, real) = (scroll.contentView, Glide.left(in: scroll))
            let at = clip.bounds.origin
            MacLaunch.says(String(format: "%d ms open: SwiftUI says left %.1f, really %.1f", sinceOpenMs, said, real))
            if without("tells"), abs(real - said) > 1 { steps(clip, [at.y - 1, at.y]) }
            if without("steps"), sinceOpenMs == 700 { steps(clip, [max(0, at.y - 400), at.y], lays: true) }
        }

        private func steps(_ clip: NSClipView, _ places: [CGFloat], lays: Bool = false) {
            for y in places {
                clip.scroll(to: NSPoint(x: clip.bounds.minX, y: y))
                scroll?.reflectScrolledClipView(clip)
                if lays { scroll?.window?.contentView?.layoutSubtreeIfNeeded() }
            }
            MacLaunch.says("told SwiftUI by \(places.count) steps")
        }

        /// Where in the page the pointer is.
        var spot: CGFloat? {
            guard let scroll, let window = scroll.window, let page = scroll.documentView else { return nil }
            return page.convert(window.mouseLocationOutsideOfEventStream, from: nil).y
        }

        func sees(_ spot: CGFloat?) -> Bool {
            guard let scroll, let spot else { return true }
            let seen = scroll.documentVisibleRect
            return seen.minY <= spot && spot <= seen.maxY
        }

        /// Where the page really is. A Mac's SwiftUI is wrong about that for a while when a feed grew twice in two frames.
        private var isAtItsEnd: Bool { scroll.map { abs(Glide.left(in: $0)) <= 2 } ?? false }
    #endif
}

extension EnvironmentValues {
    @Entry var feedStand: FeedStand?
}

/// How often the feed has come to rest after it opened. Its rows look then where they are. The environment does not say
/// it: everything in the feed would be gone through for what only the rows read.
@MainActor
@Observable
final class Looks {
    private(set) var times = 0

    func again() { times += 1 }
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

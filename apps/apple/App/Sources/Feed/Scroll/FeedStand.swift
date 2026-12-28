import AppRules
import Combine
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

@MainActor
final class FeedStand {
    nonisolated static let column = "feed-column"
    /// No feed is wider than its words and its sides, whatever its page is.
    nonisolated static let words: CGFloat = 720
    nonisolated static var widest: CGFloat { words + 2 * Kit.pick(16, pad: 16, mac: 28) }
    static var gap: CGFloat { Kit.pick(12, pad: 14, mac: 14) }
    static func side(slim: Bool) -> CGFloat { slim ? Kit.paneSide : Kit.pick(16, pad: 16, mac: 28) }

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
    private(set) var page: CGFloat = 0
    /// How much of it can lie above the page.
    private var reach = 0.0...0
    var last: String?
    /// Where each of the rows stands that are laid out.
    private(set) var places: [String: FeedRead.Place] = [:]
    /// Something long takes the rest of its room, above the page where nobody sees it.
    private(set) var fills = false
    private(set) var moving = false
    private(set) var sinceOpenMs = 0
    private var laidMs = 0
    private var folds = 0 { didSet { onFold?(folds) } }
    private var led = Date.distantPast
    private var went = Date.distantPast
    private var alone = Date.distantPast
    private var width = FeedWidth()
    private var holding: Task<Void, Never>?
    private var stray: Task<Void, Never>?
    weak var glide: Glide?
    /// The message whose tools show.
    weak var pointed: Pointed?
    let quiet = Quiet()
    let looks = Looks()
    let breaks = Breaks()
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

    private static var now: Double { Date().timeIntervalSinceReferenceDate }

    /// It gets wider or narrower, or has just done so.
    var turns: Bool { width.left(at: Self.now) > 0 }

    private var still: Bool { turns || unfolding || Date().timeIntervalSince(alone) < FeedArrivals.arrives }

    var rests: Bool { FeedLaying.rests(sinceOpenMs: sinceOpenMs, sinceLaidMs: sinceOpenMs - laidMs) }

    var rides: Bool { FeedLaying.rides(ends: ends, moving: moving, still: still, rests: rests) }

    /// It opens, you scroll, its width changes or its rows are on their way: what lies under the pointer is only passing by.
    var flows: Bool { moving || turns || !rests || Date().timeIntervalSince(went) < FeedArrivals.arrives }

    var follows: Bool { FeedLaying.follows(near: near, moving: moving, still: still, sinceOpenMs: sinceOpenMs) }

    /// The app has just brought a row on screen that you asked for.
    private var asked: Bool { Date().timeIntervalSince(led) * 1000 < Double(FeedLaying.strayMs) }

    private var strays: Bool { FeedLaying.strays(near: near, moving: moving, still: still, touched: touched, left: left) }

    /// Where its page stands on it.
    var shown: FeedRead.Page { FeedRead.Page(gone: gone, reach: reach, high: Double(page)) }

    func sees(_ now: FeedGeometry) { (page, reach) = (now.page, now.reach) }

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
        breaks.stops()
        lets()
    }

    func ticks() { sinceOpenMs += FeedLaying.tickMs }

    /// A page finds its end in a few steps as it opens, and a Mac shows its scroll bar for each. You have not scrolled yet.
    /// While the page gets wider or narrower the bar would be at its new place before the page is, even one that `always` shows.
    func bar(shows: Bool, always: Bool = false) {
        #if os(macOS)
            guard let scroll, shows || always || scroll.scrollerStyle == .overlay else { return }
            scroll.verticalScroller?.alphaValue = shows ? 1 : 0
        #endif
    }

    /// One of its rows found its place.
    func lays() { if !rests { laidMs = sinceOpenMs } }

    func finds(_ id: String, _ place: FeedRead.Place?) {
        let was = places[id]
        places[id] = place
        if let was, let place, was != place { breaks.finds(id, was, place, in: self) }
    }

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

    /// One of its rows says how wide the feed is.
    func takes(width: CGFloat) { self.width.takes(Double(width), at: Self.now) }

    /// Its width changes, now and perhaps some more. No state of the feed says so: all of it would be gone through for
    /// each step of an edge that is dragged.
    func holds(_ over: @escaping @MainActor () -> Void) {
        width.turns(at: Self.now)
        guard !holds else { return }
        holds = true
        holding = Task { [weak self] in
            while let left = self?.width.left(at: Self.now), left > 0 {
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
        width.lets()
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
        quiet.moves(moving)
        if moving {
            breaks.frees()
            bar(shows: true)
        }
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
        breaks.frees()
        touched = true
        led = Date()
    }

    /// You go to its end: it opens there once more.
    func goesToItsEnd() {
        breaks.frees()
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

        private var gone: Double { Double(scroll?.contentOffset.y ?? 0) }

        /// The page goes there at once, and to a whole pixel when it `rests` there.
        func goes(to gone: Double, rests: Bool) {
            guard let scroll else { return }
            scroll.contentOffset.y = place(gone, rests ? scroll.traitCollection.displayScale : nil)
        }

        /// Says so at once when anything moves the page.
        func watches(_ moved: @escaping @MainActor () -> Void) -> AnyCancellable? {
            scroll?.publisher(for: \.contentOffset, options: .new).sink { _ in moved() }
        }
    #else
        /// Where the page really is. A Mac's SwiftUI is wrong about that for a while when a feed grew twice in two frames.
        private var isAtItsEnd: Bool { scroll.map { abs(Glide.left(in: $0)) <= 2 } ?? false }

        private var gone: Double { Double(scroll?.contentView.bounds.minY ?? 0) }

        /// The page goes there at once, and to a whole pixel when it `rests` there.
        func goes(to gone: Double, rests: Bool) {
            guard let scroll else { return }
            let clip = scroll.contentView
            clip.scroll(to: NSPoint(x: clip.bounds.minX, y: place(gone, rests ? scroll.window?.backingScaleFactor : nil)))
            scroll.reflectScrolledClipView(clip)
        }

        /// Says so at once when anything moves the page.
        func watches(_ moved: @escaping @MainActor () -> Void) -> AnyCancellable? {
            guard let clip = scroll?.contentView else { return nil }
            clip.postsBoundsChangedNotifications = true
            return NotificationCenter.default.publisher(for: NSView.boundsDidChangeNotification, object: clip).sink { _ in moved() }
        }
    #endif

    private func place(_ gone: Double, _ scale: CGFloat?) -> CGFloat { scale.map { (CGFloat(gone) * $0).rounded() / $0 } ?? CGFloat(gone) }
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
    let top: CGFloat
    let low: CGFloat
    let left: CGFloat
    /// What shows of the feed, down to the message box and up to the top of the screen.
    let page: CGFloat

    init(_ g: ScrollGeometry) {
        high = g.contentSize.height.rounded()
        wide = g.containerSize.width.rounded()
        top = g.contentInsets.top.rounded()
        low = g.contentInsets.bottom.rounded()
        room = g.containerSize.height.rounded()
        left = (g.contentSize.height + g.contentInsets.bottom - g.visibleRect.maxY).rounded()
        page = max(0, g.visibleRect.height - g.contentInsets.bottom).rounded()
    }

    /// How much of the feed can lie above the page, at the start of it and at its end.
    var reach: ClosedRange<Double> { Double(-top)...Double(max(-top, high - page)) }

    func rose(from was: Self) -> Bool {
        left > was.left && high == was.high && wide == was.wide && room == was.room && low == was.low
    }
}

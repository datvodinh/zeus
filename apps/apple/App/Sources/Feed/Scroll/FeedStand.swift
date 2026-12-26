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
    var atEnd = true
    var holds = false
    var touched = false
    var settled = 0
    /// What the feed shows of it. None of these may hold the stand, or a page you left stays in memory for good.
    var onFold: ((Int) -> Void)?
    var onNews: (() -> Void)?
    /// The rows that show only their end until they stand, and how each shows all of itself.
    var whole: [String: () -> Void] = [:]
    var left: CGFloat = 0
    /// How much of the feed the page shows, down to the message box and up to the top of the screen.
    var page: CGFloat = 0
    var last: String?
    /// Something long takes the rest of its room, above the page where nobody sees it.
    private(set) var fills = false
    private(set) var moving = false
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

    var rides: Bool { (!FeedLog.tries("n") || atEnd) && FeedLaying.rides(near: near, moving: moving, still: still, rests: rests) }

    var follows: Bool { FeedLaying.follows(near: near, moving: moving, still: still, sinceOpenMs: sinceOpenMs) }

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
    func ends() {
        near = true
        touched = false
        led = .distantPast
        opens()
    }

    func stands(left: CGFloat, rose: Bool) {
        self.left = left
        let rose = rose && sinceOpenMs >= FeedLaying.settleMs
        if rose { touched = true }
        let asked = Date().timeIntervalSince(led) * 1000 < Double(FeedLaying.strayMs)
        near = FeedLaying.stays(near: near, left: left, taken: moving || unfolding || rose || asked)
        atEnd = left <= 2 || atEnd && !(moving || unfolding || rose || asked)
        if rose { FeedLog.say("rose to \(left)") }
    }

    func returns(_ back: @escaping @MainActor () -> Void) {
        stray?.cancel()
        guard strays else { return }
        stray = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(FeedLaying.strayMs))
            if !Task.isCancelled, self?.strays == true { FeedLog.say("strays, back"); back() }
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
    let low: CGFloat
    let left: CGFloat

    init(_ g: ScrollGeometry) {
        high = g.contentSize.height.rounded()
        wide = g.containerSize.width.rounded()
        low = g.contentInsets.bottom.rounded()
        room = g.containerSize.height.rounded()
        left = (g.contentSize.height + g.contentInsets.bottom - g.visibleRect.maxY).rounded()
    }

    func rose(from was: Self) -> Bool {
        left > was.left && high == was.high && wide == was.wide && room == was.room && low == was.low
    }
}

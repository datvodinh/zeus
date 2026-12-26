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
    var holds = false
    var touched = false
    var settled = 0
    /// What the feed shows of it. Neither may hold the stand, or a page you left stays in memory for good.
    var onFold: ((Int) -> Void)?
    var onNews: (() -> Void)?
    var left: CGFloat = 0
    /// How high the feed is at least, and how far it could still scroll down as something in it began to unfold or fold.
    var least: CGFloat = 0
    private var had: CGFloat = 0
    var last: String?
    private(set) var moving = false
    private(set) var sinceOpenMs = 0
    private var laidMs = 0
    private var folds = 0 { didSet { onFold?(folds) } }
    private var led = Date.distantPast
    private var changed = Date.distantPast
    private var stray: Task<Void, Never>?
    weak var glide: Glide?
    static let film = UserDefaults.standard.string(forKey: "filmRides") ?? ProcessInfo.processInfo.environment["FILM_RIDES"] ?? ""
    /// A picture of the page as it was before what comes in now, and how far that moved it.
    var news: Glide?
    var came: CGFloat = 0
    #if os(iOS)
        weak var scroll: UIScrollView?
        weak var content: UIView?
    #else
        weak var scroll: NSScrollView?
    #endif

    var unfolding: Bool { folds > 0 }

    private var still: Bool { holds || unfolding }

    var rests: Bool { FeedLaying.rests(sinceOpenMs: sinceOpenMs, sinceLaidMs: sinceOpenMs - laidMs) }

    var rides: Bool { news == nil && FeedLaying.rides(near: near, moving: moving, still: still, rests: rests) }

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
            had = left
            folds += 1
        } else {
            Task {
                try? await Task.sleep(for: .milliseconds(120))
                folds -= 1
            }
        }
    }

    /// How far the scroll view takes it down at once, now that a fold made it shorter.
    func drops(_ was: CGFloat, _ now: CGFloat) -> CGFloat {
        let on = UserDefaults.standard.bool(forKey: "filmLands") || ProcessInfo.processInfo.environment["FILM_LANDS"] != nil
        guard unfolding, on else { return 0 }
        defer { had = max(0, had - max(was, least) + max(now, least)) }
        return FeedLaying.drops(was: was, now: now, least: least, left: had)
    }

    /// You are about to open something in it or to bring it back, and its rows are to go all of their way.
    func yours() { changed = Date() }

    /// How far a row slides whose place moved by this much.
    func way(_ by: CGFloat) -> CGFloat {
        Self.film == "full" ? by : FeedLaying.way(by, yours: Date().timeIntervalSince(changed) < 0.2)
    }

    /// There is more or less to read in it than before.
    func grows(_ was: Int, _ now: Int) {
        if FeedLaying.fresh(near: near, was: was, now: now) { onNews?() }
    }

    func moves(_ phase: ScrollPhase) {
        moving = phase == .tracking || phase == .interacting || phase == .decelerating
        if phase == .interacting { touched = true }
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

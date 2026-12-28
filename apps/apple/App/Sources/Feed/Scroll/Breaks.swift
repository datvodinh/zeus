import AppRules
import Combine
import DesignSystem
import SwiftUI

/// The words of a feed get lines of another width all at once, and SwiftUI moves rows and bubbles to their new places. This
/// moves the page in the same step, so that what you read stays where it is (`FeedRead`).
@MainActor
@Observable
final class Breaks {
    private struct Run {
        let read: FeedRead
        let from: CGFloat
        let to: CGFloat
        /// Where the page stood. None at the end of a feed, where SwiftUI keeps it, and once you or the app scroll.
        var starts: Double?
        /// Where it stands by now.
        var stands: Double
        /// The row you read has the place that its new lines give it.
        var found = false
    }

    /// How often one of these movements was over. The words stand by themselves again then.
    private(set) var rested = 0
    @ObservationIgnored private var run: Run?
    @ObservationIgnored private var last: FeedRead?
    @ObservationIgnored private var lines: CGFloat?
    /// How wide the lines are in the picture that is drawn, on their way to the new width.
    @ObservationIgnored private var at: CGFloat = 0
    @ObservationIgnored private var ending: Task<Void, Never>?
    @ObservationIgnored private var watch: AnyCancellable?
    @ObservationIgnored private var mine = false

    var runs: Bool { run != nil }

    /// Which part of a row's words keeps its place while they get lines this wide.
    func part(of row: String?, lines now: CGFloat, in stand: FeedStand) -> CGFloat {
        if now != lines { starts(now, in: stand) }
        // Read here, so the words ask again once it is over.
        _ = rested
        return CGFloat(run?.read.part(of: row) ?? 0)
    }

    private func starts(_ now: CGFloat, in stand: FeedStand) {
        let was = lines
        lines = now
        guard let was, stand.rests else {
            (run, watch) = (nil, nil)
            return
        }
        ending?.cancel()
        let page = stand.shown
        let read = run?.read ?? (stand.ends ? nil : FeedRead(stand.places, on: page, last: last)) ?? .end
        let free = read.row == nil || run.map { $0.starts == nil } ?? false
        if run == nil { at = was }
        run = Run(read: read, from: at, to: now, starts: free ? nil : page.gone, stands: page.gone)
        last = read
        FeedProbe.shared.note("starts lines \(at) to \(now) row \(read.row ?? "end") free \(free) gone \(page.gone) reach \(page.reach) high \(page.high) \(stand.probed)")
        watch = free ? nil : stand.watches { [weak self, weak stand] in if let stand { self?.keeps(stand) } }
        stand.bar(shows: false, always: true)
    }

    /// SwiftUI draws the rows this far on their way.
    func goes(at now: CGFloat, in stand: FeedStand) {
        at = now
        guard let run else { return }
        let there = now == run.to
        if let starts = run.starts, let ends = run.read.gone(stand.places) {
            let way = there || run.from == run.to ? 1 : Double((now - run.from) / (run.to - run.from))
            let was = stand.probed
            puts(stand, at: starts + (ends - starts) * way, rests: there)
            FeedProbe.shared.note("goes lines \(now) way \(way) from \(starts) to \(ends) set \(starts + (ends - starts) * way) was \(was) is \(stand.probed)")
        } else {
            FeedProbe.shared.note("goes lines \(now) alone \(stand.probed)")
        }
        if there { rests(stand) }
    }

    private func puts(_ stand: FeedStand, at gone: Double, rests: Bool = false) {
        run?.stands = gone
        mine = true
        stand.goes(to: gone, rests: rests)
        mine = false
    }

    /// Whatever else moves the page on the way is undone before it is drawn: a scroll view that hears of a shorter feed
    /// goes to its new end at once.
    private func keeps(_ stand: FeedStand) {
        guard !mine, let run, run.starts != nil, abs(stand.shown.gone - run.stands) > 0.5 else { return }
        FeedProbe.shared.note("undone \(stand.probed) back to \(run.stands)")
        puts(stand, at: run.stands)
    }

    /// The row you read has another place. When a lazy stack puts it right once more on the way, it is there at once, and the
    /// page goes along.
    func finds(_ id: String, _ was: FeedRead.Place, _ now: FeedRead.Place, in stand: FeedStand) {
        guard let run, run.read.row == id, let starts = run.starts else { return }
        FeedProbe.shared.note("finds \(id) above \(was.above) to \(now.above) high \(was.high) to \(now.high) again \(run.found)")
        if run.found { self.run?.starts = starts + run.read.at(now) - run.read.at(was) }
        self.run?.found = true
        goes(at: at, in: stand)
    }

    /// You scroll, or the app brings something on screen. The words go the rest of their way without the page.
    func frees() {
        if run?.starts != nil { FeedProbe.shared.note("frees") }
        run?.starts = nil
        watch = nil
    }

    /// The page leaves the screen, perhaps on the way.
    func stops() {
        ending?.cancel()
        watch = nil
        if run != nil { (run, rested) = (nil, rested + 1) }
    }

    private func rests(_ stand: FeedStand) {
        ending?.cancel()
        ending = Task { [weak self, weak stand] in
            try? await Task.sleep(for: .milliseconds(60))
            guard !Task.isCancelled, let self, let stand else { return }
            if let run, run.starts != nil, let ends = run.read.gone(stand.places) { puts(stand, at: ends, rests: true) }
            stops()
            stand.bar(shows: true)
            FeedProbe.shared.note("rests \(stand.probed)")
            FeedProbe.shared.writes()
        }
    }
}

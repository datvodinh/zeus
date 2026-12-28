import AppRules
import Testing

struct FeedLinesTests {
    @Test func theyBreakWhenTheyNoLongerFitOrHaveMuchRoom() {
        var lines = FeedLines()
        lines.follows(700)
        #expect(lines.wide == 700)
        for feed in [760.0, 827, 692] {
            lines.follows(feed)
            #expect(lines.wide == 700)
        }
        lines.follows(691)
        #expect(lines.wide == 627)
        lines.follows(619)
        #expect(lines.wide == 627)
        lines.follows(618)
        #expect(lines.wide == 554)
        lines.follows(681)
        #expect(lines.wide == 554)
        lines.follows(682)
        #expect(lines.wide == 618)
        lines.rests(at: 682)
        #expect(lines.wide == 682)
    }
}

/// While the panel opened, a long message broke its lines anew in 5 to 11 pictures (1.33.1), and while an edge was dragged
/// one message or another did in nearly all of them. However an edge goes, no line is cut off, and between two times that
/// they break it goes a good way.
struct FeedLinesPropertyTests {
    @Test func linesAlwaysFitAndSeldomBreak() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            var feed = Double(300 + rng.next(700))
            var lines = FeedLines(feed)
            var (breaks, way, on) = (0, 0.0, 1.0)
            for step in 0..<200 {
                if rng.next(12) == 0 { on = -on }
                let next = max(1, feed + on * Double(rng.next(rng.pick([3, 20, 120]))))
                way += abs(next - feed)
                feed = next
                let was = lines.wide
                lines.follows(feed)
                if lines.wide != was { breaks += 1 }
                try #require(lines.wide <= feed + FeedLines.over, "seed \(seed), step \(step): lines of \(lines.wide) are cut off at \(feed)")
                try #require(feed - lines.wide < 2 * FeedLines.spare, "seed \(seed), step \(step): lines of \(lines.wide) in \(feed)")
                try #require(Double(breaks - 1) * FeedLines.spare <= way, "seed \(seed), step \(step): broken \(breaks) times on a way of \(way)")
            }
            lines.rests(at: feed)
            try #require(lines.wide == feed, "seed \(seed): at rest they are as wide as they can be")
        }
    }
}

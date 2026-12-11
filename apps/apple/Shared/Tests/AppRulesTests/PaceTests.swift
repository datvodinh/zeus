import AppRules
import Testing

/// `Client.workers` reads `machine.list` again on a worker's change, at most once a second, and never loses a change.
struct PaceTests {
    @Test func theFirstChangeReadsAtOnce() {
        var p = Pace(gap: 1)
        #expect(p.change(at: 10) == 0)
        #expect(p.change(at: 10) == nil, "a change while a read waits joins it")
        p.read(at: 10)
        let wait = p.change(at: 10.4)
        #expect(abs((wait ?? -1) - 0.6) < 1e-9, "the next read waits for the gap to end")
        #expect(p.change(at: 10.5) == nil)
    }

    @Test func aChangeAfterTheGapReadsAtOnce() {
        var p = Pace(gap: 1)
        _ = p.change(at: 0)
        p.read(at: 0)
        #expect(p.change(at: 5) == 0)
    }

    /// For any changes, reads start at least `gap` apart, and each change is followed by a read that starts at or
    /// after it and no later than `gap` after it.
    @Test func property() throws {
        for seed in 1...UInt64(1_000) {
            var rng = Mix(seed)
            var p = Pace(gap: 1)
            var t = 0.0
            var changes: [Double] = []
            var reads: [Double] = []
            var due: Double?
            for _ in 0..<60 {
                t += Double(rng.next(1_500)) / 1_000
                // A read that falls due before this change starts first.
                if let d = due, d <= t {
                    p.read(at: d)
                    reads.append(d)
                    due = nil
                }
                changes.append(t)
                if let wait = p.change(at: t) {
                    try #require(due == nil, "seed \(seed): one read waits at a time")
                    try #require(wait >= 0)
                    due = t + wait
                }
            }
            if let d = due { reads.append(d) }
            for (a, b) in zip(reads, reads.dropFirst()) {
                try #require(b - a >= 1 - 1e-9, "seed \(seed): reads \(a) and \(b) closer than the gap")
            }
            for c in changes {
                let r = try #require(reads.first { $0 >= c }, "seed \(seed): the change at \(c) is never read")
                try #require(r - c <= 1 + 1e-9, "seed \(seed): the change at \(c) waits until \(r)")
            }
        }
    }
}

/// A seeded generator (SplitMix64), so a failing seed replays the same steps.
private struct Mix {
    private var state: UInt64

    init(_ seed: UInt64) { state = seed }

    mutating func next(_ bound: Int) -> Int {
        state &+= 0x9E37_79B9_7F4A_7C15
        var z = state
        z = (z ^ (z >> 30)) &* 0xBF58_476D_1CE4_E5B9
        z = (z ^ (z >> 27)) &* 0x94D0_49BB_1331_11EB
        return Int((z ^ (z >> 31)) % UInt64(bound))
    }
}

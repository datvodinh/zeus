import AppRules
import Testing

/// A long chat read every message's marks again on the way back: once 256 texts were kept, the next one emptied them all.
struct RecentTests {
    @Test func whatWasAskedForLatelyStays() {
        var kept = Recent<Int, String>(3)
        for n in 1...3 { kept[n] = "\(n)" }
        #expect(kept[1] == "1")
        kept[4] = "4"
        kept[5] = "5"
        #expect(kept[1] == "1", "asked for again while the others came")
        #expect(kept[4] == "4" && kept[5] == "5")
    }

    @Test func aNewValueTakesTheOldOnesPlace() {
        var kept = Recent<String, Int>(2)
        kept["a"] = 1
        kept["b"] = 2
        kept["c"] = 3
        kept["a"] = 4
        #expect(kept["a"] == 4)
        kept["a"] = nil
        #expect(kept["a"] == nil)
    }

    /// For any keys asked for: the last `most` different ones are there with their last value, never more than twice as
    /// many are kept, and what is found is always what was put there last.
    @Test func property() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let most = 1 + rng.next(8)
            var kept = Recent<Int, Int>(most)
            var last: [Int: Int] = [:]
            var asked: [Int] = []
            for step in 0..<200 {
                let key = rng.next(4 * most)
                if rng.next(3) == 0 {
                    kept[key] = step
                    last[key] = step
                } else if let found = kept[key] {
                    try #require(found == last[key], "seed \(seed), step \(step): \(key) has an old value")
                } else {
                    try #require(!asked.suffix(most).contains(key), "seed \(seed), step \(step): \(key) is gone though asked for lately")
                    kept[key] = step
                    last[key] = step
                }
                asked.removeAll { $0 == key }
                asked.append(key)
                try #require(kept.count <= 2 * most, "seed \(seed), step \(step): \(kept.count) kept of \(most)")
            }
        }
    }
}

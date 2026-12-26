import AppRules
import Testing

/// Going back to a chat on a Mac built all of it again and took 0.4 seconds.
struct LastPagesTests {
    @Test func whatYouWereInLongestAgoLeaves() {
        var pages = LastPages<String>(most: 3)
        for page in ["a", "b", "c", "a", "d"] { pages.goes(to: page) }
        #expect(pages.keys == ["c", "a", "d"], "a was gone back to, so b leaves")
    }

    @Test func onlyYoursStaysWhenAllAreOld() {
        var pages = LastPages<String>()
        for page in ["a", "b", "c"] { pages.goes(to: page) }
        pages.forgets { _ in true }
        #expect(pages.keys == ["c"])
    }

    /// Wherever you go, and whatever gets old meanwhile: the page you are in is there, and so is each one you left with
    /// fewer than `most` others since, unless it got old. None is there twice, and never more than `most`.
    @Test func property() throws {
        for seed in 1...UInt64(200) {
            var rng = SplitMix(seed)
            let most = 1 + rng.next(9)
            var pages = LastPages<Int>(most: most)
            var visits: [Int] = []
            var old: Set<Int> = []
            for step in 0..<80 {
                let page = rng.next(12)
                if rng.next(5) == 0 {
                    pages.forgets { $0 == page }
                    if page != visits.last { old.insert(page) }
                } else {
                    pages.goes(to: page)
                    visits.append(page)
                    old.remove(page)
                }
                let kept = Set(pages.keys)
                try #require(pages.keys.last == visits.last && kept.count == pages.keys.count && kept.count <= most, "seed \(seed), step \(step): \(pages.keys)")
                for page in Set(visits) {
                    let since = Set(visits.reversed().prefix { $0 != page }).count
                    let stays = !old.contains(page) && since < most
                    try #require(!stays || kept.contains(page), "seed \(seed), step \(step): \(page) is gone after \(since) others of \(most)")
                    try #require(!old.contains(page) || !kept.contains(page), "seed \(seed), step \(step): \(page) got old and is still there")
                }
            }
        }
    }
}

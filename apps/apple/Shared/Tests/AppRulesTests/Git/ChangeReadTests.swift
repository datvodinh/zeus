import Testing

@testable import AppRules

struct ChangeReadTests {
    @Test func aPageWaitsAndThenHasTheFilesOrSaysWhyThereAreNone() {
        var read = ChangeRead<String>()
        #expect(read.stand == .waits)
        let first = read.asks()
        read.fails("GitHub does not answer", for: first)
        #expect(read.stand == .failed("GitHub does not answer"))
        let again = read.asks()
        #expect(read.stand == .waits, "a question is on its way again")
        read.takes([], for: again)
        #expect(read.stand == .has, "a change without files is an answer too")
    }

    @Test func whatIsThereStaysUntilNewerFilesCome() {
        var read = ChangeRead<String>()
        let (old, new) = (read.asks(), read.asks())
        read.takes(["new"], for: new)
        read.takes(["old"], for: old)
        #expect(read.files == ["new"], "the answer to the older question came last")
        let third = read.asks()
        read.fails("GitHub does not answer", for: third)
        #expect(read.stand == .has)
        #expect(read.files == ["new"])
    }

    @Test func theFirstFilesStandThereWhileTheOthersAreRead() {
        var read = ChangeRead<String>()
        let first = read.asks()
        read.takes(some: ["a", "b"])
        #expect(read.files == ["a", "b"])
        #expect(read.stand == .waits, "the others are on their way")
        read.fails("GitHub does not answer", for: first)
        #expect(read.files == ["a", "b"], "what came stays")
        #expect(read.stand == .failed("GitHub does not answer"))
        let again = read.asks()
        read.takes(some: ["a"])
        #expect(read.files == ["a", "b"], "another try shows no fewer")
        read.takes(["a", "c", "d"], for: again)
        #expect(read.stand == .has)
        _ = read.asks()
        read.takes(some: ["a", "c", "d", "e"])
        #expect(read.files == ["a", "c", "d"], "those of the next commit wait until all of them are here")
    }
}

struct ChangeReadPropertyTests {
    @Test func aPageNeverWaitsWithoutAQuestionOnItsWay() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            var read = ChangeRead<Int>()
            var open: [Int] = []
            var newest = 0
            var first: [Int] = []
            var why = ""
            for step in 0..<40 {
                if open.isEmpty || rng.next(3) == 0 {
                    open.append(read.asks())
                } else if rng.next(3) == 0 {
                    let some = Array(repeating: -step, count: 1 + rng.next(5))
                    read.takes(some: some)
                    if newest == 0, some.count > first.count { first = some }
                } else {
                    let question = open.remove(at: rng.next(open.count))
                    if rng.next(2) == 0 {
                        let counts = read.takes([question], for: question)
                        try #require(counts == (question > newest), "seed \(seed), step \(step): an older answer replaced a newer one")
                        newest = max(newest, question)
                    } else {
                        why = "question \(question)"
                        read.fails(why, for: question)
                    }
                }
                let stand: ChangeRead<Int>.Stand = newest > 0 ? .has : open.isEmpty ? .failed(why) : .waits
                try #require(read.stand == stand, "seed \(seed), step \(step)")
                try #require(read.files == (newest > 0 ? [newest] : first), "seed \(seed), step \(step)")
            }
        }
    }
}

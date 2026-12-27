import Testing

@testable import AppRules

struct ReadsTests {
    @Test func aPageReadsWhatWasBuiltBesideIt() {
        var reads = Reads<String, Int>()
        #expect(reads.value("chat") { _ in 1 } == 1)
        #expect(reads.due { key, _ in key == "chat" } == ["chat"])
        #expect(reads.value("chat") { _ in 9 } == 1, "the old one stands until the new one is there")
        reads.take(["chat": 2])
        #expect(reads.value("chat") { _ in 9 } == 2)
    }

    @Test func whatNobodyReadsAgainIsNotBuiltAgain() {
        var reads = Reads<String, Int>()
        _ = reads.value("chat") { _ in 1 }
        #expect(reads.due { _, _ in true } == ["chat"])
        reads.take(["chat": 2])
        #expect(reads.due { _, _ in true }.isEmpty)
        #expect(reads.value("chat") { _ in 9 } == 9, "the one built before the last change is gone")
        #expect(reads.due { _, _ in true } == ["chat"])
    }

    @Test func aChangeElsewhereLeavesTheOthersAsTheyAre() {
        var reads = Reads<String, Int>()
        _ = reads.value("chat") { _ in 1 }
        _ = reads.value("thread") { _ in 1 }
        #expect(reads.due { key, _ in key == "thread" } == ["thread"])
        reads.take(["thread": 2])
        #expect(reads.value("chat") { _ in 9 } == 1)
        #expect(reads.due { key, _ in key == "chat" } == ["chat"])
    }

    @Test func whatWasBuiltSaysWhatItIsBuiltFrom() {
        var reads = Reads<String, Int>()
        _ = reads.value("one") { _ in 1 }
        _ = reads.value("two") { _ in 2 }
        #expect(reads.due { _, built in built == 2 } == ["two"])
    }
}

struct ReadsPropertyTests {
    @Test func aPageNeverReadsAnOldValueAndNeverBuildsTheSameTwice() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            var reads = Reads<Int, Int>()
            var now = Array(repeating: 0, count: 5)
            var told = now
            var changed: Set<Int> = []
            var readSince: Set<Int> = []
            for step in 0..<80 {
                let key = rng.next(now.count)
                switch rng.next(3) {
                case 0:
                    now[key] += 1
                    changed.insert(key)
                case 1:
                    let due = reads.due { key, _ in changed.contains(key) }
                    try #require(due == readSince.intersection(changed), "seed \(seed), step \(step): only what somebody reads is built")
                    reads.take(Dictionary(uniqueKeysWithValues: due.map { ($0, now[$0]) }))
                    readSince.subtract(changed)
                    changed = []
                    told = now
                default:
                    let before = readSince.contains(key)
                    var builds = 0
                    let value = reads.value(key) {
                        builds += 1
                        return now[$0]
                    }
                    try #require(value >= told[key], "seed \(seed), step \(step): it read \(value), \(told[key]) had been told")
                    try #require(builds == 0 || !before, "seed \(seed), step \(step): built again though nothing of it had been told")
                    readSince.insert(key)
                }
            }
        }
    }
}

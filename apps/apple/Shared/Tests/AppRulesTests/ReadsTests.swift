import Testing

@testable import AppRules

struct ReadsTests {
    @Test func aPageReadsWhatWasBuiltBesideIt() {
        var reads = Reads<String, Int>()
        #expect(reads.value("chat") { _ in 1 } == 1)
        #expect(reads.due { $0 == "chat" } == ["chat"])
        #expect(reads.value("chat") { _ in 9 } == 1, "the old one stands until the new one is there")
        reads.take(["chat": 2])
        #expect(reads.value("chat") { _ in 9 } == 2)
    }

    @Test func whatNobodyReadsAgainIsNotBuiltAgain() {
        var reads = Reads<String, Int>()
        _ = reads.value("chat") { _ in 1 }
        #expect(reads.due { _ in true } == ["chat"])
        reads.take(["chat": 2])
        #expect(reads.due { _ in true }.isEmpty)
        _ = reads.value("chat") { _ in 9 }
        #expect(reads.due { _ in true } == ["chat"])
    }

    @Test func aChangeElsewhereLeavesNothingOldBehind() {
        var reads = Reads<String, Int>()
        _ = reads.value("chat") { _ in 1 }
        _ = reads.value("thread") { _ in 1 }
        #expect(reads.due { $0 == "thread" } == ["thread"])
        reads.take(["thread": 2])
        #expect(reads.value("chat") { _ in 3 } == 3)
        #expect(reads.due { $0 == "chat" } == ["chat"])
    }

    @Test func whatAPageAskedForMeanwhileStays() {
        var reads = Reads<String, Int>()
        _ = reads.value("thread") { _ in 1 }
        #expect(reads.due { $0 == "inbox" }.isEmpty)
        reads.take([:])
        #expect(reads.due { $0 == "thread" } == ["thread"])
        #expect(reads.value("thread") { _ in 5 } == 5)
        #expect(reads.value("chat") { _ in 5 } == 5)
        reads.take(["thread": 4])
        #expect(reads.value("thread") { _ in 9 } == 5)
        #expect(reads.value("chat") { _ in 9 } == 5)
    }
}

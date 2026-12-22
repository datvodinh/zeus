import AppRules
import Testing

/// A line in the chat opens its thread on the message it stands for.
struct ThreadTargetTests {
    private let target = ThreadTarget(thread: "t1", kind: .report, message: "m9", ts: 1000)

    @Test func waitsForItsOwnThreadToLoad() {
        #expect(target.step(thread: "t1", loaded: false, candidates: []) == .wait)
        #expect(target.step(thread: "t2", loaded: true, candidates: [.init(id: "m9", ts: 1000)]) == .wait)
    }

    @Test func showsTheMessageWithTheSameId() {
        let candidates: [ThreadTarget.Candidate] = [.init(id: "a", ts: 1001), .init(id: "m9", ts: 5000)]
        #expect(target.step(thread: "t1", loaded: true, candidates: candidates) == .show("m9"))
    }

    @Test func elseTheOneNearestInTime() {
        let candidates: [ThreadTarget.Candidate] = [.init(id: "a", ts: 100), .init(id: "b", ts: 1400), .init(id: "c", ts: 9000)]
        #expect(target.step(thread: "t1", loaded: true, candidates: candidates) == .show("b"))
    }

    @Test func aThreadWithNoSuchMessageStaysAtItsEnd() {
        #expect(target.step(thread: "t1", loaded: true, candidates: []) == .drop)
    }

    @Test func isKeptOnlyForItsThread() {
        #expect(target.kept(opening: "t1"))
        #expect(!target.kept(opening: "t2"))
    }
}

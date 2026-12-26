import AppRules
import Testing

struct AfterStepTests {
    @Test(arguments: [
        ([AfterStep.Kind.work, .yours], true, 1..<2),
        ([.other, .work, .yours, .told, .yours], true, 2..<5),
        ([.work, .yours], false, 0..<0),
        ([.work, .other, .yours], true, 0..<0),
        ([.yours, .work], true, 2..<2),
        ([.yours], true, 0..<0),
        ([], true, 0..<0)
    ])
    func whatYouSentWhileAStepRunsWaitsForItsEnd(_ feed: [AfterStep.Kind], _ inTurn: Bool, _ waits: Range<Int>) {
        #expect(AfterStep.waits(feed, inTurn: inTurn) == waits)
    }
}

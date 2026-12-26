import AppRules
import Testing

struct StepRunsTests {
    private func call(_ category: String, status: String = "completed", exit: Int32 = 0) -> CallWords.Entry {
        .call(CallFact(native: category, category: category, status: status, exitCode: exit))
    }

    private func sizes(_ entries: [CallWords.Entry], inTurn: Bool = false) -> [Int] {
        let runs = StepRuns.of(entries, inTurn: inTurn)
        #expect(runs.flatMap(Array.init) == Array(entries.indices))
        return runs.map(\.count)
    }

    @Test func stepsOfOneKindInARowAreOneLineAndAnotherKindStartsItsOwn() {
        #expect(sizes(Array(repeating: call("read"), count: 5)) == [5])
        #expect(sizes([call("read"), call("read"), call("execute"), call("read")]) == [2, 1, 1])
        #expect(sizes([]).isEmpty)
    }

    @Test func aFailedStepStandsAloneAndEndsTheRunBeforeIt() {
        #expect(sizes([call("execute"), call("execute"), call("execute", exit: 1), call("execute"), call("execute")]) == [2, 1, 2])
    }

    @Test func aStepAtWorkStandsAloneUntilTheTurnIsOver() {
        let steps = [call("execute"), call("execute"), call("execute", status: "in_progress")]
        #expect(sizes(steps, inTurn: true) == [2, 1])
        #expect(sizes(steps) == [3])
    }

    @Test func everyComputerStepStandsAloneForItsPicture() {
        #expect(sizes(Array(repeating: call("computer"), count: 3)) == [1, 1, 1])
    }

    @Test func aThoughtStandsAloneAndEndsTheRunBeforeIt() {
        #expect(sizes([call("read"), .thought(ms: 4000), .thought(ms: 100), call("read"), call("read")]) == [1, 1, 1, 2])
    }
}

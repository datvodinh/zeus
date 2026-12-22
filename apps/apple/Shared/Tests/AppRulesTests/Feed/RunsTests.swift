import AppRules
import Testing

/// Mochi and "Coordinator" start a run of the coordinator's messages; a thread's label starts a run of its posts.
struct RunsTests {
    @Test func onlyTheFirstOfARunCarriesTheLabel() {
        #expect(Runs.continued(["coordinator", "coordinator", "coordinator"]) == [1, 2])
    }

    @Test func anythingElseDrawnBetweenStartsANewRun() {
        #expect(Runs.continued(["coordinator", "", "coordinator", "coordinator"]) == [3])
        #expect(Runs.continued(["", "coordinator", "thread:a", "coordinator"]).isEmpty)
    }

    @Test func aThreadsPostsRunPerThread() {
        #expect(Runs.continued(["thread:a", "thread:a", "thread:b", "thread:a"]) == [1])
    }

    @Test func aTimeMarkStartsANewRun() {
        #expect(Runs.continued(["coordinator", "coordinator", "coordinator"], marked: [1]) == [2])
    }

    @Test func rowsOfNoOneNeverContinue() {
        #expect(Runs.continued(["", "", ""]).isEmpty)
    }
}

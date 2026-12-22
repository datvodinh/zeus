import AppRules
import Testing

/// A thread's report is a line under the coordinator's next answer, never a card in the chat.
struct ReportFoldTests {
    private func report(_ t: String) -> ReportFold.Kind { .report(thread: t) }

    @Test func reportsSinceTheLastAnswerSitUnderTheNextOne() {
        let kinds: [ReportFold.Kind] = [.answer, report("a"), .other, report("b"), .answer]
        let plan = ReportFold.plan(kinds)
        #expect(plan.under == [4: [1, 3]])
        #expect(plan.folded == [1, 3])
    }

    @Test func aThreadReportingTwiceHasOneLineOnItsNewestReport() {
        let kinds: [ReportFold.Kind] = [report("a"), report("b"), report("a"), .answer]
        #expect(ReportFold.plan(kinds).under == [3: [2, 1]])
    }

    @Test func aReportTheCoordinatorNeverAnsweredKeepsItsOwnLine() {
        let kinds: [ReportFold.Kind] = [.answer, report("a"), .other]
        let plan = ReportFold.plan(kinds)
        #expect(plan.under.isEmpty)
        #expect(plan.folded.isEmpty)
    }

    @Test func aReportFromBeforeYourMessageIsNotHeldByTheAnswerToIt() {
        let kinds: [ReportFold.Kind] = [report("a"), .person, report("b"), .answer]
        let plan = ReportFold.plan(kinds)
        #expect(plan.under == [3: [2]])
        #expect(plan.folded == [2])
    }

    @Test func eachAnswerTakesOnlyWhatArrivedSinceThePreviousOne() {
        let kinds: [ReportFold.Kind] = [report("a"), .answer, report("a"), report("b"), .answer, report("c")]
        let plan = ReportFold.plan(kinds)
        #expect(plan.under == [1: [0], 4: [2, 3]])
        #expect(plan.folded == [0, 2, 3])
    }

    @Test func anAnswerWithNothingReportedCarriesNothing() {
        #expect(ReportFold.plan([.answer, .other, .answer]) == ReportFold.Plan())
        #expect(ReportFold.plan([]) == ReportFold.Plan())
    }

    @Test func oldHistoryFollowsTheSameRule() {
        let kinds: [ReportFold.Kind] = [report("a"), report("b"), .other, .answer, .other, report("b"), .answer, report("a")]
        let plan = ReportFold.plan(kinds)
        #expect(plan.under == [3: [0, 1], 6: [5]])
        #expect(!plan.folded.contains(7))
    }

    @Test func eachThreadAppearsOnceWhateverTheOrder() {
        #expect(ReportFold.latest(["a", "b", "a", "c", "b"]) == [2, 4, 3])
        #expect(ReportFold.latest([]).isEmpty)
    }
}

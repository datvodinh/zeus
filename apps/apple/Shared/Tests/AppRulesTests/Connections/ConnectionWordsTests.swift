import AppRules
import Testing

struct ConnectionWordsTests {
    @Test func aRowSaysWhereItIsAllowed() {
        #expect(ConnectionWords.allowed(threads: 0, schedules: 0) == "Nowhere yet")
        #expect(ConnectionWords.allowed(threads: 1, schedules: 0) == "1 thread")
        #expect(ConnectionWords.allowed(threads: 0, schedules: 1) == "1 schedule")
        #expect(ConnectionWords.allowed(threads: 2, schedules: 1) == "2 threads, 1 schedule")
    }

    @Test func aRowShowsTheFirstLineThatHasWords() {
        #expect(ConnectionWords.firstLine("\n  \n  Payments in test mode \nnever live charges") == "Payments in test mode")
        #expect(ConnectionWords.firstLine(" \n ").isEmpty)
    }

    @Test func aUseNamesItsProjectAndSinceWhen() {
        let now = Fmt.nowMs()
        #expect(ConnectionWords.thread(project: "Billing web", sinceMs: now - 2 * 3_600_000, running: false, now: now) == "Billing web, allowed 2 h ago")
        #expect(ConnectionWords.thread(project: "", sinceMs: now - 10_000, running: false, now: now) == "allowed now")
        #expect(ConnectionWords.thread(project: "Billing web", sinceMs: 0, running: true, now: now) == "Billing web, in use")
        #expect(ConnectionWords.schedule(project: "Billing web") == "Billing web, schedule")
    }

    @Test func takingItFromEveryThreadSaysWhoLosesItAndWhoKeepsIt() {
        #expect(ConnectionWords.takeAll("stripe", threads: 2, schedules: 1).words == "2 threads lose it and ask again. Schedules keep it.")
        #expect(ConnectionWords.takeAll("stripe", threads: 1, schedules: 0).words == "1 thread loses it and asks again.")
    }
}

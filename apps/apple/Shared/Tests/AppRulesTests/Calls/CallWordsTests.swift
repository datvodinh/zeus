import AppRules
import Testing

/// The gray line of a run of calls and each call's title, the same cases the web app's words.test.ts checks.
struct CallWordsTests {
    private func cmd(_ command: String, title: String = "", status: String = "completed", exit: Int32 = 0, output: String = "") -> CallFact {
        CallFact(
            title: title, native: "Bash", category: "execute", status: status, exitCode: exit,
            input: "{\"command\":\"\(command)\"}", output: output)
    }

    private func read(_ name: String) -> CallFact { CallFact(title: "Read \(name)", native: "Read", category: "read") }
    private func edit(_ name: String) -> CallFact { CallFact(title: "Edit \(name)", native: "Edit", category: "edit") }
    private var grep: CallFact { CallFact(title: "Search for onPay", native: "Grep", category: "search") }

    private func line(_ calls: [CallFact], inTurn: Bool = false, blocked: Bool = false) -> CallWords.Line? {
        CallWords.line(calls.map { .call($0) }, inTurn: inTurn, blocked: blocked)
    }

    @Test(arguments: [
        ["Run the checkout tests", "Ran the checkout tests", "Running the checkout tests"],
        ["Read CheckoutForm.tsx", "Read CheckoutForm.tsx", "Reading CheckoutForm.tsx"],
        ["Edit CheckoutForm.tsx", "Edited CheckoutForm.tsx", "Editing CheckoutForm.tsx"],
        ["Write useSubmit.ts", "Wrote useSubmit.ts", "Writing useSubmit.ts"],
        ["Search for onPay", "Searched for onPay", "Searching for onPay"],
        ["Find *.test.ts", "Found *.test.ts", "Finding *.test.ts"],
        ["Fetch example.com", "Fetched example.com", "Fetching example.com"],
        ["Look at the screen", "Looked at the screen", "Looking at the screen"],
        ["Click at 300, 230", "Clicked at 300, 230", "Clicking at 300, 230"],
        ["Type hello", "Typed hello", "Typing hello"]
    ])
    func aTitleInThePastAndAsItRuns(_ words: [String]) {
        #expect(CallWords.tense(words[0], now: false) == words[1])
        #expect(CallWords.tense(words[0], now: true) == words[2])
    }

    @Test func aTitleThatStartsWithAnyOtherWordStaysAsWritten() {
        #expect(CallWords.tense("pnpm vitest run", now: false) == "pnpm vitest run")
        #expect(CallWords.tense("Runner setup", now: true) == "Runner setup")
        #expect(CallWords.tense("", now: false).isEmpty)
    }

    @Test func aCallWithoutATitleIsItsVerbAndWhatItActedOn() {
        #expect(CallWords.title(cmd("ls -la"), now: false) == "Ran ls -la")
        #expect(CallWords.title(cmd("ls -la"), now: true) == "Running ls -la")
        #expect(CallWords.title(CallFact(native: "Read", category: "read", path: "src/a/main.ts"), now: false) == "Read main.ts")
        #expect(CallWords.title(CallFact(native: "mcp__x__y", category: "mcp"), now: false) == "mcp__x__y")
    }

    @Test func kindsAreCountedInTheOrderTheyFirstAppear() {
        #expect(CallWords.summary([grep, read("a"), read("b")]) == "Searched the code, read 2 files")
        #expect(CallWords.summary([edit("a"), edit("b"), edit("c"), cmd("x")]) == "Edited 3 files, ran 1 command")
        #expect(CallWords.summary([cmd("a"), cmd("b")]) == "Ran 2 commands")
        #expect(CallWords.summary([grep, grep]) == "Searched the code 2 times")
    }

    @Test func pagesOtherToolsAndComputerActionsHaveTheirOwnWords() {
        let click = CallFact(native: "mcp__agent__computer_click", category: "computer")
        let type = CallFact(native: "mcp__agent__computer_type", category: "computer")
        let look = CallFact(native: "mcp__agent__computer_screenshot", category: "computer")
        #expect(CallWords.summary([look, click, click, type]) == "Looked at the screen, clicked 2 times, typed 1 time")
        #expect(CallWords.summary([CallFact(category: "fetch"), CallFact(category: "mcp"), CallFact(category: "mcp")]) == "Fetched 1 page, used 2 tools")
        #expect(CallWords.summary([CallFact(native: "X", category: "other"), CallFact(native: "Y")]) == "Did 2 steps")
    }

    @Test func oneCallIsItsTitleInThePast() {
        #expect(line([cmd("x", title: "Run the checkout tests")]) == CallWords.Line(words: "Ran the checkout tests"))
    }

    @Test func severalCallsAreCounted() {
        #expect(line([grep, read("a"), read("b")])?.words == "Searched the code, read 2 files")
    }

    @Test func aRunningCallNamesItselfAsItRunsWithTheDots() {
        let l = line([read("a"), cmd("x", title: "Run the checkout tests", status: "in_progress")], inTurn: true)
        #expect(l == CallWords.Line(words: "Running the checkout tests", running: true))
    }

    @Test func aCallTheThreadWaitsOnYouForIsHeld() {
        let l = line([cmd("x", title: "Run it", status: "pending")], inTurn: true, blocked: true)
        #expect(l == CallWords.Line(words: "Running it"))
    }

    @Test func aCallLeftRunningByATurnThatEndedReadsAsDone() {
        #expect(line([cmd("x", title: "Run it", status: "in_progress")]) == CallWords.Line(words: "Ran it"))
    }

    @Test func failedCallsAreCountedAlsoWhileAnotherRuns() {
        let bad = cmd("x", exit: 1)
        #expect(line([edit("a"), bad])?.failed == "1 failed")
        let l = line([bad, CallFact(status: "failed"), cmd("y", status: "in_progress")], inTurn: true)
        #expect(l?.running == true)
        #expect(l?.failed == "2 failed")
    }

    @Test func thoughtsAloneSayHowLongTheyTookTogether() {
        #expect(CallWords.line([.thought(ms: 4000), .thought(ms: 2000)], inTurn: false, blocked: false)?.words == "Thought for 6s")
    }

    @Test func aThoughtStillOpenDrawsNoLineWhileTheTurnRuns() {
        #expect(CallWords.line([.thought(ms: nil)], inTurn: true, blocked: false) == nil)
        #expect(CallWords.line([.thought(ms: nil)], inTurn: false, blocked: false)?.words == "Thought for 1s")
        #expect(CallWords.line([], inTurn: false, blocked: false) == nil)
    }
}

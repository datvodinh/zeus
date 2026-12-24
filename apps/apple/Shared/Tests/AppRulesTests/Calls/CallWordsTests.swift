import AppRules
import Testing

/// The gray line of a run of calls and each call's title, the same cases the web app's words.test.ts checks.
struct CallWordsTests {
    private func cmd(_ command: String, title: String = "", status: String = "completed", exit: Int32 = 0, output: String = "") -> CallFact {
        CallFact(
            title: title, native: "Bash", category: "execute", status: status, exitCode: exit,
            input: "{\"command\":\"\(command)\"}", output: output)
    }

    private func edit(_ name: String) -> CallFact { CallFact(title: "Edit \(name)", native: "Edit", category: "edit") }

    private func line(_ calls: [CallFact], inTurn: Bool = false, counted: Bool = true) -> CallWords.Line? {
        CallWords.line(calls.map { .call($0) }, inTurn: inTurn, counted: counted)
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

    @Test func pagesOtherToolsAndComputerActionsHaveTheirOwnWords() {
        let click = CallFact(native: "mcp__agent__computer_click", category: "computer")
        let type = CallFact(native: "mcp__agent__computer_type", category: "computer")
        let look = CallFact(native: "mcp__agent__computer_screenshot", category: "computer")
        #expect(CallWords.summary([look, click, click, type]) == "Looked at the screen, clicked 2 times, typed 1 time")
        #expect(CallWords.summary([CallFact(category: "fetch"), CallFact(category: "mcp"), CallFact(category: "mcp")]) == "Fetched 1 page, used 2 tools")
        #expect(CallWords.summary([CallFact(native: "X", category: "other"), CallFact(native: "Y")]) == "Did 2 steps")
    }

    @Test func oneStepIsItsTitleAndMoreAreCountedInAThreadAndSummedUpInTheChat() {
        #expect(line([edit("a.ts")]) == CallWords.Line(words: "Edited a.ts"))
        let three = [edit("a"), edit("b"), cmd("x")]
        #expect(line(three)?.words == "Ran 3 steps")
        #expect(line(three, counted: false)?.words == "Edited 2 files, ran 1 command")
    }

    @Test func failedCallsAreCountedAndOneThatStillRunsIsNotInTheLineYet() {
        let bad = cmd("x", exit: 1)
        #expect(line([bad])?.said == "Ran x, failed")
        let runs = cmd("y", status: "in_progress")
        #expect(line([bad, CallFact(status: "failed"), runs], inTurn: true) == CallWords.Line(words: "Ran 2 steps", failed: "2 failed"))
        #expect(line([runs], inTurn: true) == nil)
        #expect(line([runs])?.words == "Ran y")
    }

    @Test func thoughtsAloneSayHowLongTheyTookTogether() {
        #expect(CallWords.line([.thought(ms: 4000), .thought(ms: 2000)], inTurn: false, counted: true)?.words == "Thought for 6 s")
    }

    @Test func aThoughtStillOpenDrawsNoLineWhileTheTurnRuns() {
        #expect(CallWords.line([.thought(ms: nil)], inTurn: true, counted: true) == nil)
        #expect(CallWords.line([.thought(ms: nil)], inTurn: false, counted: true)?.words == "Thought for 1 s")
        #expect(CallWords.line([], inTurn: false, counted: true) == nil)
    }

    @Test func theLinesACallChangedAndWhyItFailed() {
        #expect(CallWords.changed("-old\n+new\n+more") == "+2 \u{2212}1")
        #expect(CallWords.changed("").isEmpty)
        #expect(CallWords.failure(cmd("x", exit: 1, output: "2 failed, 10 passed")) == "2 failed")
        #expect(CallWords.failure(cmd("x", exit: 3)) == "Failed")
        #expect(CallWords.failure(CallFact(status: "failed")) == "Failed")
        #expect(CallWords.failure(cmd("x", output: "0 failed")).isEmpty)
    }
}

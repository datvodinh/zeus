import AppRules
import Testing

/// A group of steps opened in place: rows of one kind merge, and each row ends in words the steps already have.
struct StepRowsTests {
    private func read(_ id: String, _ path: String) -> StepRows.Input {
        .init(id: id, fact: CallFact(title: "Read \(path)", native: "Read", category: "read", input: "{\"file_path\":\"\(path)\"}"))
    }

    private func edit(_ id: String, _ path: String, added: Int = 0, removed: Int = 0) -> StepRows.Input {
        let diff = (["@@"] + Array(repeating: "+x", count: added) + Array(repeating: "-y", count: removed)).joined(separator: "\n")
        return .init(
            id: id, fact: CallFact(title: "Edit \(path)", native: "Edit", category: "edit", path: path, diff: diff))
    }

    private func run(_ id: String, status: String = "completed", exit: Int32 = 0, output: String = "") -> StepRows.Input {
        .init(
            id: id,
            fact: CallFact(
                title: "Run the tests", native: "Bash", category: "execute", status: status, exitCode: exit,
                input: "{\"command\":\"go test\"}", output: output))
    }

    @Test func stepsOfOneKindInARowAreOneRow() {
        let rows = StepRows.merge((1...5).map { read("r\($0)", "src/F\($0).swift") }, inTurn: false)
        #expect(rows.count == 1)
        #expect(rows[0].words == "Read 5 files")
        #expect(rows[0].ids == ["r1", "r2", "r3", "r4", "r5"])
    }

    @Test func aDifferentKindStartsANewRow() {
        let rows = StepRows.merge([read("a", "A.swift"), read("b", "B.swift"), run("c"), read("d", "D.swift")], inTurn: false)
        #expect(rows.map(\.words) == ["Read 2 files", "Ran the tests", "Read D.swift"])
    }

    @Test func editsSumTheirLinesAndCountTheirFilesOnce() {
        let rows = StepRows.merge(
            [edit("a", "A.swift", added: 30, removed: 10), edit("b", "B.swift", added: 8, removed: 2), edit("c", "A.swift", added: 0, removed: 0)],
            inTurn: false)
        #expect(rows[0].words == "Edited 3 files")
        #expect(rows[0].stat == "+38 \u{2212}12")
        #expect(rows[0].files == ["A.swift", "B.swift"])
    }

    @Test func aFailedStepIsARowOfItsOwn() {
        let rows = StepRows.merge([run("a"), run("b", status: "failed", exit: 1), run("c"), run("d")], inTurn: false)
        #expect(rows.map(\.ids) == [["a"], ["b"], ["c", "d"]])
        #expect(rows.map(\.failed) == [false, true, false])
        #expect(rows[2].words == "Ran 2 commands")
    }

    @Test func theRunningStepIsARowOfItsOwnInItsOwnWords() {
        let rows = StepRows.merge([run("a"), run("b", status: "in_progress")], inTurn: true)
        #expect(rows.count == 2)
        #expect(rows[1].running)
        #expect(rows[1].words == "Running the tests")
    }

    @Test func aRunningStepOfAThreadThatStoppedReadsAsDone() {
        let rows = StepRows.merge([run("a"), run("b", status: "in_progress")], inTurn: false)
        #expect(rows.count == 1)
        #expect(!rows[0].running)
    }

    @Test func everyComputerStepIsARowForItsPicture() {
        let steps = (1...3).map { StepRows.Input(id: "s\($0)", fact: CallFact(native: "computer", category: "computer"), computerLabel: "Click Save") }
        #expect(StepRows.merge(steps, inTurn: false).map(\.ids) == [["s1"], ["s2"], ["s3"]])
    }

    @Test func aComputerStepKeepsItsOwnLabel() {
        let shot = StepRows.Input(id: "s", fact: CallFact(native: "computer", category: "computer"), computerLabel: "Click Save")
        let rows = StepRows.merge([shot], inTurn: false)
        #expect(rows[0].words == "Clicked Save")
        #expect(rows[0].group == "computer")
    }

    @Test func theLineCountsStepsAndNamesFailures() {
        let calls = [run("a"), run("b", status: "failed", exit: 1), read("c", "C.swift")].map { CallWords.Entry.call($0.fact) }
        let line = StepRows.line(calls, inTurn: false, blocked: false)
        #expect(line?.words == "Ran 3 steps")
        #expect(line?.failed == "1 failed")
    }

    @Test func theLineOfOneStepSaysStepAndWhileRunningNamesIt() {
        let one = [CallWords.Entry.call(run("a").fact)]
        #expect(StepRows.line(one, inTurn: false, blocked: false)?.words == "Ran 1 step")
        let live = [CallWords.Entry.call(run("a").fact), .call(run("b", status: "in_progress").fact)]
        let line = StepRows.line(live, inTurn: true, blocked: false)
        #expect(line?.words == "Running the tests")
        #expect(line?.running == true)
    }

    @Test func aGroupOfThoughtsKeepsItsOwnLine() {
        #expect(StepRows.line([.thought(ms: 4000)], inTurn: false, blocked: false)?.words == "Thought for 4s")
        #expect(StepRows.line([], inTurn: false, blocked: false) == nil)
    }

    @Test func aCommandSaysWhatItCountedAndHowLongItTook() {
        let fact = run("a", status: "failed", exit: 1, output: "38 passed, 2 failed in 12s").fact
        #expect(StepRows.outcome(fact, tookMs: 12000) == "38 passed, 2 failed. Took 12 seconds.")
        #expect(StepRows.outcome(run("b").fact, tookMs: 1000) == "Took 1 second.")
        #expect(StepRows.outcome(run("c").fact, tookMs: nil).isEmpty)
    }

    @Test func aFailedStepSaysHowLongItRanBeforeItFailed() {
        let fact = run("a", status: "failed", exit: 2).fact
        #expect(StepRows.outcome(fact, tookMs: 4000) == "Failed after 4 seconds")
        #expect(StepRows.outcome(fact, tookMs: nil) == "Failed")
    }

    @Test func durationsAreSpokenInWholeUnits() {
        #expect(StepRows.took(0) == "1 second")
        #expect(StepRows.took(59_400) == "59 seconds")
        #expect(StepRows.took(125_000) == "2 minutes 5 seconds")
        #expect(StepRows.took(120_000) == "2 minutes")
        #expect(StepRows.took(3_900_000) == "1 hour 5 minutes")
    }

    @Test func aReadRowNamesItsFilesAndHowManyMore() {
        #expect(StepRows.names(["a/One.swift"]) == "One.swift")
        #expect(StepRows.names(["a/One.swift", "Two.swift"]) == "One.swift and Two.swift")
        let six = (1...6).map { "dir/F\($0).swift" }
        #expect(StepRows.names(six) == "F1.swift, F2.swift, F3.swift and 3 more")
    }
}

import AppRules
import Testing

struct StepWordsTests {
    @Test func aNewMachineAsksForItsCodeAndAnOldOneOnlyByItsName() {
        let words = StepWords(action: "pair", detail: "Mac mini (darwin arm64)", fingerprint: "7F2A 91C4")
        #expect(words.question == "Does Mac mini show this code?")
        #expect([words.code, words.yes, words.no] == ["7F2A 91C4", "Yes, Add It", "No"])
        #expect([words.allowed, words.denied] == ["Mac mini joined", "Not added"])
        #expect(StepWords(action: "pair", detail: "Mac mini (darwin arm64)").question == "Add Mac mini?")
        #expect(StepWords(action: "pair", detail: "", fingerprint: "7F2A").question == "Does this machine show this code?")
    }

    @Test func aMessageBetweenThreadsNamesBothAndShowsWhatItSays() {
        let words = StepWords(action: "peer_message", detail: "Which schema?", from: "Api", to: "Docs")
        #expect([words.question, words.told, words.command] == ["Let Api write to Docs?", "Which schema?", ""])
    }

    @Test func aScheduleIsAskedByItsNameWithWhatItRunsUnderIt() {
        let named = StepWords(action: "schedule", detail: "Schedule \"Nightly tests\", daily 3:00: pnpm test\nin main")
        #expect([named.question, named.command] == ["Let Nightly tests run on its own?", "daily 3:00: pnpm test\nin main"])
        let bare = StepWords(action: "schedule", detail: "pnpm test")
        #expect([bare.question, bare.command] == ["Let this schedule run?", "pnpm test"])
    }

    @Test func aChangeMadeOutsideTheAppIsKeptOrPutBack() {
        let words = StepWords(action: "repository_change", detail: "+ port 9000")
        #expect([words.yes, words.no, words.allowed, words.denied] == ["Keep It", "Undo It", "Kept", "Undone"])
    }

    @Test(arguments: [
        ("shell", "Don't run this twice", "rm -rf build", "Don\u{2019}t run this twice", "rm -rf build"),
        ("shell", "Clean the build", "Clean the build", "Clean the build", ""),
        ("push", "", "main", "Send this outside the machine?", "main"),
        ("something_new", "", "x", "Allow this step?", "x")
    ])
    func aStepAsksWhyAndShowsWhatItRunsButNeverTheSameWordsTwice(action: String, why: String, detail: String, question: String, command: String) {
        let words = StepWords(action: action, detail: detail, why: why)
        #expect([words.question, words.command] == [question, command])
    }

    @Test func aRowHasTheCodeToCompareOrTheFirstLineOfWhatWouldRunAndNothingElse() {
        #expect(StepWords(action: "pair", detail: "Mac mini (darwin arm64)", fingerprint: "7F2A 91C4").fact == "7F2A 91C4")
        #expect(StepWords(action: "shell", detail: "\n  cd docs\npnpm deploy", why: "Publish the docs").fact == "cd docs")
        #expect(StepWords(action: "shell", detail: "Clean the build", why: "Clean the build").fact.isEmpty)
        #expect(StepWords(action: "peer_message", detail: "Which schema?", from: "Api", to: "Docs").fact.isEmpty)
        #expect(StepWords(action: "pair", detail: "Mac mini (darwin arm64)").fact.isEmpty)
    }

    @Test func aMachineThatJoinsIsNamedOnlyWhereItSaidItsName() {
        #expect(StepWords(action: "pair", detail: "Mac mini (darwin arm64)").machine == "Mac mini")
        #expect(StepWords(action: "pair", detail: "").machine.isEmpty)
        #expect(StepWords(action: "shell", detail: "ls").machine.isEmpty)
    }

    @Test func factsStandInTwoColumnsAndAFactWithoutAValueStandsAlone() {
        #expect(StepWords.facts(["branch main", "to origin and upstream", "force"]) == "branch  main\nto      origin and upstream\nforce")
        #expect(StepWords.facts([]).isEmpty)
    }
}

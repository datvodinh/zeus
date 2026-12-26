import AppRules
import Testing

struct PairStageTests {
    @Test(arguments: [
        ("joining", "", PairStage.joining), ("awaiting_approval", "", .approve), ("approved", "", .approved), ("online", "", .online),
        ("failed", "denied", .failed), ("failed", "code_expired", .waiting), ("waiting", "", .waiting), ("", "", .waiting)
    ])
    func eachWordOfTheBrokerIsOneStage(state: String, failure: String, stage: PairStage) {
        #expect(PairStage.of(state: state, failure: failure, quietMs: 0) == stage)
    }

    @Test func aMinuteWithoutAWordSaysWhatToCheck() {
        #expect(PairStage.of(state: "", failure: "", quietMs: 59_999) == .waiting)
        #expect(PairStage.of(state: "", failure: "", quietMs: 60_000) == .noContact)
        #expect(PairStage.of(state: "joining", failure: "", quietMs: 90_000) == .joining)
    }

    @Test func aCodeThatIsInUseIsNotReplaced() {
        #expect(PairStage.started(state: "joining", failure: ""))
        #expect(PairStage.started(state: "failed", failure: "denied"))
        #expect(!PairStage.started(state: "failed", failure: "code_expired"))
        #expect(!PairStage.started(state: "waiting", failure: ""))
        #expect(!PairStage.started(state: "", failure: ""))
    }

    @Test func aFailureNamesTheMachineWhenItIsKnown() {
        #expect(PairFailure("stopped", machine: "linux-02").title == "linux-02 stopped waiting")
        #expect(PairFailure("stopped", machine: "linux-02").text == "Its command stopped before you answered. Run the new command on linux-02.")
        #expect(PairFailure("approval_timeout", machine: "").text == "No answer came within 15 minutes. Run the new command on it.")
        #expect(PairFailure("denied", machine: "").title == "Your machine was not added")
        #expect(PairFailure("bad_key", machine: "").title == "It couldn\u{2019}t prove its key")
    }
}

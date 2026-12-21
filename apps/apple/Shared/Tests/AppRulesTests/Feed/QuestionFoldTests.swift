import AppRules
import Testing

struct QuestionFoldTests {
    private func line(policy: Bool = false, detail: String = "", header: String = "Database", chosen: [Int], text: String = "") -> QuestionFold.Line {
        QuestionFold.line(
            small: QuestionFold.small(policy: policy, detail: detail, header: header, prompt: "Which database?"), policy: policy,
            options: ["Postgres", "SQLite"], chosen: chosen, text: text)
    }

    @Test func aQuestionFoldsToItsHeaderOrPromptAndTheLabelsYouChose() {
        #expect(line(chosen: [0]) == .init(small: "Database", said: "Postgres", no: false))
        #expect(line(chosen: [1, 0]).said == "SQLite, Postgres")
        #expect(line(chosen: [1], text: "on a volume").said == "SQLite, on a volume")
        #expect(line(header: "", chosen: [9]) == .init(small: "Which database?", said: "", no: false))
        #expect(line(chosen: [], text: "Mongo").said == "Mongo")
    }

    @Test func aConfirmationFoldsToTheCommandAndWhatHappenedToIt() {
        #expect(line(policy: true, detail: "terraform apply", chosen: [0]) == .init(small: "terraform apply", said: "Allowed", no: false))
        #expect(line(policy: true, detail: "terraform apply", chosen: [1]) == .init(small: "terraform apply", said: "Not allowed", no: true))
        #expect(line(policy: true, chosen: [1]).small == "Database")
    }

    @Test func aMachineFoldsToItsNameAndOneOfThreeAnswers() {
        #expect(QuestionFold.machine(name: "box", system: "macOS", choice: 0) == .init(small: "box \u{00B7} macOS", said: "Allowed once", no: false))
        #expect(QuestionFold.machine(name: "box", system: "", choice: 1) == .init(small: "box", said: "Always allowed", no: false))
        #expect(QuestionFold.machine(name: "box", system: "Linux", choice: 2) == .init(small: "box \u{00B7} Linux", said: "Not allowed", no: true))
        #expect(QuestionFold.machineSaid(-1).isEmpty)
        #expect(QuestionFold.machineSaid(3).isEmpty)
    }

    @Test func aClosedQuestionSaysWhoClosedItAndWhere() {
        #expect(QuestionFold.closed(answeredFrom: "", from: "chat") == "Closed")
        #expect(QuestionFold.closed(answeredFrom: "chat", from: "chat") == "Deleted")
        #expect(QuestionFold.closed(answeredFrom: "inbox", from: "chat") == "Deleted in the Inbox")
        #expect(QuestionFold.closed(answeredFrom: "thread", from: "chat") == "Deleted in the thread")
    }
}

struct MachineAccessTests {
    @Test func aProjectMayAlwaysUseItsCoordinatorsMachineAndTheOnesOnItsList() {
        #expect(MachineAccess.of("m1", coordinator: "m1", always: [], once: []) == .always)
        #expect(MachineAccess.of("m2", coordinator: "m1", always: ["m2"], once: ["m2"]) == .always)
        #expect(MachineAccess.of("m3", coordinator: "m1", always: ["m2"], once: ["m3"]) == .once)
        #expect(MachineAccess.of("m4", coordinator: "m1", always: ["m2"], once: ["m3"]) == .ask)
        #expect(MachineAccess.allCases.map(\.words) == ["Always", "This thread", "Ask"])
    }

    @Test func aSaveSendsOnlyWhatChanged() {
        let now: (String) -> MachineAccess = { ["m2": .always, "m3": .once][$0] ?? .ask }
        let c = MachineAccess.changes(["m2": .always, "m3": .always, "m4": .always, "m5": .ask], now: now)
        #expect(c.allow == ["m3", "m4"])
        #expect(c.revoke.isEmpty)
        let back = MachineAccess.changes(["m2": .ask, "m3": .ask], now: now)
        #expect(back.allow.isEmpty)
        #expect(back.revoke == ["m2", "m3"])
    }

    @Test func machinesAreListedAsAPersonSaysThem() {
        #expect(MachineAccess.listed([]).isEmpty)
        #expect(MachineAccess.listed(["box"]) == "box")
        #expect(MachineAccess.listed(["box", "mac"]) == "box and mac")
        #expect(MachineAccess.listed(["box", "mac", "nas"]) == "box, mac and nas")
    }
}

import AppRules
import Testing

struct AnswerRulesTests {
    @Test func oneChoiceReplacesTheLastAndSeveralToggle() {
        #expect(AnswerRules.pick([], 1, multi: false) == [1])
        #expect(AnswerRules.pick([1], 0, multi: false) == [0])
        #expect(AnswerRules.pick([1], 0, multi: true) == [1, 0])
        #expect(AnswerRules.pick([1, 0], 1, multi: true) == [0])
    }

    @Test func anAnswerReadsAsTheLabelsThenYourOwnWords() {
        let options = ["Postgres", "SQLite", ""]
        #expect(AnswerRules.said(options: options, chosen: [0], text: "") == "Postgres")
        #expect(AnswerRules.said(options: options, chosen: [1, 0], text: "") == "SQLite, Postgres")
        #expect(AnswerRules.said(options: options, chosen: [1], text: "on a volume") == "SQLite\non a volume")
        #expect(AnswerRules.said(options: options, chosen: [], text: "Mongo") == "Mongo")
        #expect(AnswerRules.said(options: options, chosen: [2, 9], text: "").isEmpty)
    }

    @Test func theUndoSaysWhatYouDid() {
        #expect(AnswerRules.outcome(.machine, items: 1, chosen: 0) == "Allowed once")
        #expect(AnswerRules.outcome(.machine, items: 1, chosen: 1) == "Always allowed")
        #expect(AnswerRules.outcome(.machine, items: 1, chosen: 2) == "Not allowed")
        #expect(AnswerRules.outcome(.machine, items: 1, chosen: 3) == "Answered")
        #expect(AnswerRules.outcome(.machine, items: 2, chosen: 0) == "Answered")
        #expect(AnswerRules.outcome(.confirm, items: 1, chosen: 0) == "Allowed")
        #expect(AnswerRules.outcome(.confirm, items: 1, chosen: 1) == "Not allowed")
        #expect(AnswerRules.outcome(.confirm, items: 1, chosen: nil) == "Answered")
        #expect(AnswerRules.outcome(.choice, items: 1, chosen: 0) == "Answered")
    }

    @Test func aClosedQuestionSaysWhereItWasDeleted() {
        #expect(AnswerRules.closed("Which database?", answeredFrom: "", from: "chat") == "Which database? Closed")
        #expect(AnswerRules.closed("Database", answeredFrom: "chat", from: "chat") == "Database, deleted")
        #expect(AnswerRules.closed("Database", answeredFrom: "inbox", from: "chat") == "Database, deleted in the Inbox")
        #expect(AnswerRules.closed("Which one?", answeredFrom: "thread", from: "chat") == "Which one? Deleted in the thread")
        #expect(AnswerRules.closed("", answeredFrom: "inbox", from: "chat") == "Deleted in the Inbox")
    }
}

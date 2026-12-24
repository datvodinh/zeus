import AppRules
import Testing

struct KeysTests {
    @Test func keysOneToNinePickThatOption() {
        #expect(AnswerKey.press("1", command: false, inText: false, options: 3) == .option(0))
        #expect(AnswerKey.press("3", command: false, inText: false, options: 3) == .option(2))
        #expect(AnswerKey.press("9", command: false, inText: false, options: 12) == .option(8))
    }

    @Test func refusedInATextFieldPastTheLastOptionAndForOtherKeys() {
        #expect(AnswerKey.press("1", command: false, inText: true, options: 3) == nil, "in a text field the key types the digit")
        #expect(AnswerKey.press("4", command: false, inText: false, options: 3) == nil)
        #expect(AnswerKey.press("0", command: false, inText: false, options: 3) == nil)
        #expect(AnswerKey.press("a", command: false, inText: false, options: 3) == nil)
        #expect(AnswerKey.press("1", command: false, inText: false, options: 0) == nil)
        #expect(AnswerKey.press("1", command: true, inText: false, options: 3) == nil, "Command 1 opens the threads")
    }

    @Test func aStepIsAllowedOrNotWithCommandReturnAndCommandDelete() {
        #expect(AnswerKey.press("\r", command: true, inText: false, options: 0) == .yes)
        #expect(AnswerKey.press("\u{7F}", command: true, inText: false, options: 0) == .no)
        #expect(AnswerKey.press("\r", command: false, inText: false, options: 0) == nil)
        #expect(AnswerKey.press("\r", command: true, inText: true, options: 0) == nil, "in a text field Command Return sends")
        #expect(AnswerKey.press("\r", command: true, inText: false, options: 3) == nil)
    }

    @Test func theKeysAnswerTheNewestOpenQuestionOnScreen() {
        let old = OpenAsk(id: "q1", createdMs: 100, options: 2)
        let new = OpenAsk(id: "q2", createdMs: 200, options: 3)
        #expect(AnswerKey.target([new, old]) == new)
        #expect(AnswerKey.target([old, new]) == new)
        #expect(AnswerKey.target([]) == nil)
    }

    @Test func upEditsOnlyFromAnEmptyBox() {
        #expect(BoxKey.upEdits(text: "", editing: false))
        #expect(BoxKey.upEdits(text: "  \n", editing: false))
        #expect(!BoxKey.upEdits(text: "Fix it", editing: false), "with words Up moves the caret")
        #expect(!BoxKey.upEdits(text: "", editing: true))
    }
}

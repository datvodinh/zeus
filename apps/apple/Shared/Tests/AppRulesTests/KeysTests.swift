import AppRules
import Testing

/// Number keys answer the open question on screen; Up in an empty composer edits your last message.
struct KeysTests {
    @Test func keysOneToNinePickThatOption() {
        #expect(AnswerKey.option("1", inText: false, options: 3) == 0)
        #expect(AnswerKey.option("3", inText: false, options: 3) == 2)
        #expect(AnswerKey.option("9", inText: false, options: 12) == 8)
    }

    @Test func refusedInATextFieldPastTheLastOptionAndForOtherKeys() {
        #expect(AnswerKey.option("1", inText: true, options: 3) == nil, "in the composer the key types the digit")
        #expect(AnswerKey.option("4", inText: false, options: 3) == nil)
        #expect(AnswerKey.option("0", inText: false, options: 3) == nil)
        #expect(AnswerKey.option("a", inText: false, options: 3) == nil)
        #expect(AnswerKey.option("1", inText: false, options: 0) == nil)
    }

    @Test func theKeysAnswerTheNewestOpenQuestionOnScreen() {
        let old = OpenAsk(id: "q1", createdMs: 100, options: 2)
        let new = OpenAsk(id: "q2", createdMs: 200, options: 3)
        #expect(AnswerKey.target([new, old]) == new)
        #expect(AnswerKey.target([old, new]) == new)
        #expect(AnswerKey.target([]) == nil)
    }

    @Test func onlyTheFirstNineShowTheirNumberAndOnlyWithAKeyboard() {
        #expect(AnswerKey.label(0, keyboard: true) == "1")
        #expect(AnswerKey.label(8, keyboard: true) == "9")
        #expect(AnswerKey.label(9, keyboard: true) == nil)
        #expect(AnswerKey.label(0, keyboard: false) == nil)
    }

    @Test func upEditsOnlyFromAnEmptyComposer() {
        #expect(ComposerKey.upEdits(text: "", editing: false, answering: false))
        #expect(ComposerKey.upEdits(text: "  \n", editing: false, answering: false))
        #expect(!ComposerKey.upEdits(text: "Fix it", editing: false, answering: false), "with words Up moves the caret")
        #expect(!ComposerKey.upEdits(text: "", editing: true, answering: false))
        #expect(!ComposerKey.upEdits(text: "", editing: false, answering: true))
    }

    @Test func upPicksYourLastMessageWithWords() {
        let said = [
            Said(id: "a", text: "Fix the currency rounding", mine: true),
            Said(id: "b", text: "On it.", mine: false),
            Said(id: "c", text: "", mine: true),
            Said(id: "d", text: "Done.", mine: false)
        ]
        #expect(ComposerKey.lastMine(said)?.id == "a", "a message of files only has no words to edit")
        #expect(ComposerKey.lastMine(said.filter { !$0.mine }) == nil)
    }
}

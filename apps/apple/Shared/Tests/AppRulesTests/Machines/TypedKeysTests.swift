import Testing

@testable import AppRules

struct TypedKeysTests {
    private func typed(_ steps: [String]) -> [String] {
        var keys = TypedKeys()
        return steps.flatMap { step in
            keys.change(to: String(keys.text.prefix(1)) + step).map { $0.action == "type" ? $0.text : "<\($0.text)>" }
        }
    }

    @Test func eachLetterGoesOnce() {
        #expect(typed(["l", "ls", "ls "]) == ["l", "s", " "])
    }

    @Test func aLetterTakenBackIsABackspace() {
        #expect(typed(["ls", "l", ""]) == ["ls", "<backspace>", "<backspace>"])
    }

    @Test func anAccentReplacesTheLetterUnderIt() {
        #expect(typed(["tie", "ti\u{1EBF}"]) == ["tie", "<backspace>", "\u{1EBF}"])
    }

    @Test func backspaceInAnEmptyFieldStillGoes() {
        var keys = TypedKeys()
        #expect(keys.change(to: "").map(\.text) == ["backspace"])
        #expect(keys.change(to: "").map(\.text) == ["backspace"])
    }

    @Test func aLongLineStartsAgainUnseen() {
        var keys = TypedKeys()
        let long = String(repeating: "a", count: 65)
        #expect(keys.change(to: keys.text + long).map(\.text) == [long])
        #expect(keys == TypedKeys())
    }
}

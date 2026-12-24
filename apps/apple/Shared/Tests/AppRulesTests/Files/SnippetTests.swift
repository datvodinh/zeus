import AppRules
import Testing

@Suite struct SnippetTests {
    @Test func whatMatchedIsCountedInUnicodeScalars() {
        let text = "a \u{1F44B}\u{1F3FD} caf\u{e9} cafe"
        #expect(
            Snippet.pieces(text, [5..<9, 10..<14]) == [
                .init("a \u{1F44B}\u{1F3FD} "), .init("caf\u{e9}", found: true), .init(" "), .init("cafe", found: true)
            ])
    }

    @Test func rangesThatOverlapOrRunOutAreLeftOut() {
        #expect(Snippet.pieces("abcdef", [3..<9, 1..<3, 2..<4]) == [.init("a"), .init("bc", found: true), .init("def")])
    }
}

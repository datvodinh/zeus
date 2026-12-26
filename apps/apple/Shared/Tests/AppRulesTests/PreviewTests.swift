import AppRules
import Foundation
import Testing

struct PreviewTests {
    @Test(arguments: [
        ("Done, see [Fix Safari checkout](thread:t1).", "Done, see Fix Safari checkout."),
        ("# Report\n\n- **34** tests pass\n- `main` is green", "Report 34 tests pass main is green"),
        ("> quoted\n  and   spaced", "quoted and spaced"), ("", "")
    ]) func oneLineWithoutMarks(text: String, line: String) { #expect(Preview.words(text) == line) }

    @Test func aLongMessageIsCutAt140Letters() {
        let cut = Preview.words(String(repeating: "word ", count: 60))
        #expect(cut.count <= 140)
        #expect(cut.hasSuffix("word\u{2026}") || cut.hasSuffix("\u{2026}"))
    }
}

struct PreviewPropertyTests {
    private static let pieces = [
        "word", "a", "\u{e9}t\u{e9}", "\u{1F600}", " ", "  ", "\t", "\n", "\n\n", "\r\n", "**", "__", "`", "```", "# ", "## ", "> ", "- ", "* ", "+ ", "#", ">", "-",
        "[", "]", "(", ")", "[a link](thread:t1)", "[two words](https://a.b/c)", "[not one] (x)", "[](x)", "e\u{301}", "\u{a0}", "."
    ]

    /// Every mark taken out of the whole text, and only then the cut.
    private static func whole(_ text: String) -> String {
        let plain = text.replacing(#/\[([^\]\n]*)\]\([^)\s]*\)/#) { String($0.output.1) }
            .split(separator: "\n", omittingEmptySubsequences: false)
            .map { $0.trimmingCharacters(in: .whitespaces).replacing(#/\*\*|__|`+|^#+\s*|^>\s*|^[-*+]\s+/#, with: "") }
            .joined(separator: " ")
            .split(whereSeparator: \.isWhitespace)
            .joined(separator: " ")
        guard plain.count > 140 else { return plain }
        return plain.prefix(139).trimmingCharacters(in: .whitespaces) + "\u{2026}"
    }

    @Test func itSaysWhatTheWholeTextWould() throws {
        for seed in 1...UInt64(600) {
            var rng = SplitMix(seed)
            let text = (0..<rng.next(140)).map { _ in rng.pick(Self.pieces) }.joined()
            try #require(Preview.words(text) == Self.whole(text), "seed \(seed): \(text.debugDescription)")
        }
    }
}

import AppRules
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

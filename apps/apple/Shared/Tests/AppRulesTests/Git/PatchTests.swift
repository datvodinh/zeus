import AppRules
import Testing

@Suite struct PatchTests {
    private let patch = "@@ -44,4 +44,5 @@ refundTotal(invoice)\n const lines\n-old one\n-old two\n+new one\n\\ No newline at end of file\n total"

    @Test func aLineCarriesItsNumbersBeforeAndAfter() {
        #expect(
            Patch.lines(patch) == [
                PatchLine(kind: .hunk, text: "refundTotal(invoice)"), PatchLine(kind: .same, old: 44, new: 44, text: "const lines"),
                PatchLine(kind: .del, old: 45, text: "old one"), PatchLine(kind: .del, old: 46, text: "old two"),
                PatchLine(kind: .add, new: 45, text: "new one"), PatchLine(kind: .same, old: 47, new: 46, text: "total")
            ])
        #expect(Patch.lines("").isEmpty)
    }

    @Test func aLongPatchStopsAtTheMostLinesShown() {
        let long = "\\ No newline at end of file\n" + String(repeating: "+x\n", count: 5000)
        #expect(Patch.lines(long).count == Patch.most)
        #expect(Patch.lines("+\tx").map(\.text) == ["    x"])
    }

    @Test func sideBySideWhatWentStandsAgainstWhatCame() {
        let pairs = Patch.pairs(Patch.lines(patch))
        #expect(pairs.map { $0.left?.text } == ["refundTotal(invoice)", "const lines", "old one", "old two", "total"])
        #expect(pairs.map { $0.right?.text } == ["refundTotal(invoice)", "const lines", "new one", nil, "total"])
        #expect(pairs.map { $0.hunk != nil } == [true, false, false, false, false])
    }

    @Test func aQuoteIsNumberedAsAfterTheChangeUnlessOnlyRemovedLinesAreHeld() {
        let lines = Patch.lines(patch)
        #expect(Patch.quote(lines) == PatchQuote(side: "new", from: 44, to: 46, text: "const lines\nnew one\ntotal"))
        #expect(Patch.quote(Array(lines[2...3])) == PatchQuote(side: "old", from: 45, to: 46, text: "old one\nold two"))
        #expect(Patch.quote([lines[0]]) == nil)
    }

    @Test func aPointFindsItsRowAndRowsTheirPlace() {
        let ruler = LineRuler([30, 22, 22, 10, 22])
        #expect([-5, 0, 29, 30, 73, 74, 84, 500].map { ruler.row(at: $0) } == [0, 0, 0, 1, 2, 3, 4, 4])
        #expect(ruler.span(1...3) == (30, 54))
        #expect(ruler.span(4...9) == (0, 0))
    }
}

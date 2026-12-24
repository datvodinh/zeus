import AppRules
import Testing

@Suite struct DocPartsTests {
    @Test func aFirstHeadingIsTheTitleAndTheRestIsCutAtBlankLines() {
        let doc = DocParts("# Plan\n\nOne\ntwo\n\n\n## Next\n\nThree\n")
        #expect(doc.title == "Plan")
        #expect(doc.parts.map(\.line) == [3, 7, 9])
        #expect(doc.parts.map(\.text) == ["One\ntwo", "## Next", "Three"])
        #expect(doc.parts.map(\.isHead) == [false, true, false])
    }

    @Test func aBlockOfCodeKeepsItsBlankLines() {
        let doc = DocParts("Run\n\n```sh\na\n\nb\n```\n\nDone")
        #expect(doc.title == nil)
        #expect(doc.parts.map(\.text) == ["Run", "```sh\na\n\nb\n```", "Done"])
    }

    @Test(arguments: [(1, nil), (4, 3), (6, 3), (7, 7), (99, 9)] as [(Int, Int?)])
    func theAskedLineIsInThePartThatHoldsIt(line: Int, part: Int?) {
        #expect(DocParts("# Plan\n\nOne\ntwo\n\n\n## Next\n\nThree\n").part(at: line) == part)
    }
}

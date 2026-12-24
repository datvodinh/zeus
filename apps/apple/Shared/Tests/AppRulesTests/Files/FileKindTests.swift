import AppRules
import Testing

struct FileKindTests {
    @Test(arguments: [
        ("notes.md", "", FileKind.doc), ("a/b/Prices.CSV", "", .table), ("report.pdf", "", .pdf), ("shot.PNG", "", .picture),
        ("shot", "image/png", .picture), ("main.go", "", .text), ("data", "application/json", .text), ("README", "text/plain", .text),
        (".env", "", .other), ("archive.zip", "application/zip", .other)
    ])
    func namesAndTypesTellWhatAFileIs(name: String, mime: String, kind: FileKind) {
        #expect(FileKind(name, mime: mime) == kind)
    }
}

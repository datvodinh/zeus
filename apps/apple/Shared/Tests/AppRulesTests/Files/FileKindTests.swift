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

    @Test(arguments: [
        ("notes.md", "", "doc.text"), ("server.log", "", "doc.text"), ("README", "text/plain", "doc.text"),
        ("prices.csv", "", "tablecells"), ("report.pdf", "", "doc.richtext"), ("shot.png", "", "photo"),
        ("main.go", "", "chevron.left.forwardslash.chevron.right"), ("archive.zip", "", "doc")
    ])
    func everyFileHasAPlainIcon(name: String, mime: String, icon: String) {
        #expect(FileKind.icon(name, mime: mime) == icon)
    }
}

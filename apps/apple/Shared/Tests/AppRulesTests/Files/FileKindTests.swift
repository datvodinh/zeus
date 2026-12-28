import AppRules
import Testing

struct FileKindTests {
    @Test(arguments: [
        ("notes.md", "", FileKind.doc), ("a/b/Prices.CSV", "", .table), ("report.pdf", "", .pdf), ("shot.PNG", "", .picture),
        ("shot", "image/png", .picture), ("main.go", "", .text), ("data", "application/json", .text), ("README", "text/plain", .text),
        (".env", "", .other), ("archive.zip", "application/zip", .archive)
    ])
    func namesAndTypesTellWhatAFileIs(name: String, mime: String, kind: FileKind) {
        #expect(FileKind(name, mime: mime) == kind)
    }

    /// The web app has the same table (`components/files/kind.test.ts`).
    @Test(arguments: [
        ("plan.md", "", KindIcon.doc, "Document"), ("notes.txt", "", .doc, "Text"), ("server.log", "", .doc, "Log"),
        ("LICENSE", "text/plain", .doc, "Text"), ("orders.ts", "", .code, "TypeScript"), ("twice.py", "text/x-python", .code, "Python"),
        ("data.json", "application/json", .code, "JSON"), ("build.gradle", "text/plain", .code, "Text"), ("refunds.csv", "text/csv", .table, "Table"),
        ("report.pdf", "", .pdf, "PDF"), ("shot.PNG", "", .photo, "Picture"), ("photo", "image/heic", .photo, "Picture"),
        ("build.zip", "", .zip, "Archive"), ("logs.tar.gz", "application/gzip", .zip, "Archive"),
        ("contract.docx", "application/zip", .file, "File"), ("Makefile.constructor", "", .file, "File")
    ])
    func everyFileHasAnIconAndAWord(name: String, mime: String, icon: KindIcon, word: String) {
        #expect(FileKind.icon(name, mime: mime) == icon)
        #expect(FileKind.word(name, mime: mime) == word)
    }
}

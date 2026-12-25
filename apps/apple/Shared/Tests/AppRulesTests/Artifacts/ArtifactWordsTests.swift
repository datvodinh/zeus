import AppRules
import Foundation
import Testing

struct ArtifactWordsTests {
    @Test func everyKindHasAWordAndAnIconAndAnUnknownOneIsADocument() {
        #expect(
            ["html", "deck", "table", "chart", "diagram", "media", "md", ""].map(ArtifactWords.kind) == [
                "Page", "Slides", "Table", "Chart", "Diagram", "Pictures", "Document", "Document"
            ])
        #expect(["html", "table", "md"].map(ArtifactWords.icon) == ["macwindow", "tablecells", "doc.text"])
    }

    @Test func aPinCountsItsCommentsAndSaysWhenTheyAreAnswered() {
        #expect(ArtifactWords.pinLabel(count: 1, done: false) == "1 comment")
        #expect(ArtifactWords.pinLabel(count: 1, done: true) == "1 comment, answered")
        #expect(ArtifactWords.pinLabel(count: 3, done: false) == "3 comments")
    }

    @Test func aFilesAddressNamesTheVersionAndThePathOnlyWhenThereIsOne() throws {
        let base = try #require(URL(string: "https://zeus.example.com"))
        #expect(ArtifactWords.raw(base, "p 1", "q4-plan", version: 2)?.absoluteString == "https://zeus.example.com/v1/artifacts/p%201/q4-plan/raw?version=2")
        #expect(
            ArtifactWords.raw(base, "p1", "q4-plan", version: 2, path: "img/a b.png")?.absoluteString
                == "https://zeus.example.com/v1/artifacts/p1/q4-plan/raw?version=2&path=img/a%20b.png")
        #expect(ArtifactWords.open(base, "p1", "board", version: 4)?.absoluteString == "https://zeus.example.com/v1/artifacts/p1/board/open?version=4")
    }

    @Test(arguments: [
        ("index.md", "chart.png", "chart.png"),
        ("index.md", "./img/a b.png", "img/a b.png"),
        ("docs/index.md", "chart.png", "docs/chart.png"),
        ("docs/index.md", "../chart.png", "chart.png"),
        ("index.md", "img/a%20b.png", "img/a b.png"),
        ("index.md", "chart.png?x=1#top", "chart.png")
    ])
    func aPictureBesideTheEntryIsItsOwnFile(entry: String, src: String, want: String) {
        #expect(ArtifactWords.bundlePath(entry: entry, src: src) == want)
    }

    @Test(arguments: [
        "https://x.example/t.png", "//x.example/t.png", "/etc/passwd", "data:image/png;base64,AAAA", "javascript:alert(1)",
        "../outside.png", "#top", ""
    ])
    func anAddressElsewhereIsNoFileOfTheDoc(src: String) {
        #expect(ArtifactWords.bundlePath(entry: "index.md", src: src) == nil)
    }

    @Test func aPageGoesOnlyToItsOwnFiles() throws {
        let home = try #require(URL(string: "https://content.zeus.example.com/c/tok3n/"))
        let to = { (s: String) in URL(string: s).map { ArtifactWords.inside($0, home: home) } ?? false }
        #expect(to("https://content.zeus.example.com/c/tok3n/"))
        #expect(to("https://content.zeus.example.com/c/tok3n/board/next.html?x=1#top"))
        #expect(to("about:blank"))
        #expect(!to("https://content.zeus.example.com/c/tok3n2/"))
        #expect(!to("https://content.zeus.example.com/c/other/"))
        #expect(!to("https://zeus.example.com/v1/projects"))
        #expect(!to("http://content.zeus.example.com/c/tok3n/"))
        #expect(!to("https://example.org/"))
        #expect(!to("data:text/html,hi"))
    }
}

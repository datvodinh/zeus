import AppRules
import Testing

private struct Entry: Filed {
    let path: String
    var isDir = false
    var isFixed = false
    var modifiedMs: Int64 = 0
    var conflictOf = ""
    var name: String { path.split(separator: "/").last.map(String.init) ?? path }
}

@Suite struct FileOrderTests {
    @Test func theTopFoldersStandInTheirOwnOrderAndTheTrashApart() {
        let list = ["memory", "zebra", "uploads", ".trash", "Apps", "outputs"].map { Entry(path: $0, isDir: true) }
        #expect(FileOrder.folders(list).map(\.path) == ["outputs", "uploads", "Apps", "zebra", "memory"])
    }

    @Test func theFourNewestFilesStandOnTopWithoutFoldersOrWhatYouCannotChange() {
        let list = [
            Entry(path: "outputs/a.md", modifiedMs: 3), Entry(path: "memory/rules.md", isFixed: true, modifiedMs: 9), Entry(path: "b.md", modifiedMs: 7),
            Entry(path: "outputs", isDir: true, modifiedMs: 8), Entry(path: "uploads/c.png", modifiedMs: 5), Entry(path: "d.md", modifiedMs: 1),
            Entry(path: "e.md", modifiedMs: 2)
        ]
        #expect(FileOrder.recent(list).map(\.path) == ["b.md", "uploads/c.png", "outputs/a.md", "e.md"])
    }

    @Test func filesAtTheTopGoByName() {
        let list = [Entry(path: "b.md"), Entry(path: "sub", isDir: true), Entry(path: "A.md")]
        #expect(FileOrder.files(list).map(\.path) == ["A.md", "b.md"])
    }

    @Test func insideAFolderTheNewestComesFirstWithItsConflictCopiesRightAfterIt() {
        let list = [
            Entry(path: "d/old.md", modifiedMs: 1), Entry(path: "d/copy.md", modifiedMs: 9, conflictOf: "d/old.md"), Entry(path: "d/new.md", modifiedMs: 5),
            Entry(path: "d/sub", isDir: true), Entry(path: "d/lone.md", modifiedMs: 3, conflictOf: "d/gone.md")
        ]
        #expect(FileOrder.inside(list).map(\.path) == ["d/sub", "d/new.md", "d/lone.md", "d/old.md", "d/copy.md"])
    }

    @Test func aFileMovesToEveryFolderThatHoldsOneButNotToTheMemoryOrTheTrash() {
        let paths = ["a/b/c.md", "Z/x.md", "memory/rules.md", ".trash/9/y.md", "top.md"]
        #expect(FileOrder.places(paths) == ["a", "a/b", "Z"])
    }

    @Test(arguments: [(0, 30), (1, 29), (29, 1), (45, 1)])
    func aDeletedFileSaysHowLongItStays(days: Int64, left: Int) {
        #expect(FileOrder.daysLeft(1_000, now: 1_000 + days * 86_400_000) == left)
    }
}

import AppRules
import Testing

/// What a drop on a chat accepts: files up to the limit, no folders.
struct DropTests {
    private let limit: Int64 = 25 << 20

    @Test func aFileUpToTheLimitAttaches() {
        #expect(FileDrop.verdict(DroppedItem(size: 0, folder: false), limit: limit) == .attach)
        #expect(FileDrop.verdict(DroppedItem(size: limit, folder: false), limit: limit) == .attach)
    }

    @Test func refusedOverTheLimitAndFolders() {
        #expect(FileDrop.verdict(DroppedItem(size: limit + 1, folder: false), limit: limit) == .tooBig)
        #expect(FileDrop.verdict(DroppedItem(size: 0, folder: true), limit: limit) == .folder)
    }

    @Test func theToastNamesWhatWasLeftOut() {
        #expect(FileDrop.refusal([.attach, .attach], tooBig: "Files are up to 25 MB") == nil)
        #expect(FileDrop.refusal([.attach, .tooBig], tooBig: "Files are up to 25 MB") == "Files are up to 25 MB")
        #expect(FileDrop.refusal([.folder], tooBig: "Files are up to 25 MB") == "Folders can\u{2019}t be attached")
        #expect(
            FileDrop.refusal([.folder, .tooBig], tooBig: "Files are up to 25 MB") == "Files are up to 25 MB",
            "one line: the size first")
    }
}

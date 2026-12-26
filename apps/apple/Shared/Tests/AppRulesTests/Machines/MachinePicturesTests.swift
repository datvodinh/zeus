import AppRules
import Testing

struct MachinePicturesTests {
    @Test func aPictureIsKeptOnlyWhenNewer() {
        #expect(PictureRules.accepts(stored: nil, incoming: 10))
        #expect(PictureRules.accepts(stored: 10, incoming: 20))
        #expect(!PictureRules.accepts(stored: 20, incoming: 20))
        #expect(!PictureRules.accepts(stored: 20, incoming: 10))
        #expect(!PictureRules.accepts(stored: nil, incoming: 0))
    }

    @Test func theCopyStaysWhileAMachineIsAwayOrCannotTakeOne() {
        for reason in ["away", "permission", "display"] {
            #expect(!PictureRules.dropCopy(SnapshotFacts(state: "unavailable", reason: reason, stillMs: 5)))
        }
    }

    @Test func theCopyGoesWhenPicturesAreOffOrGone() {
        #expect(PictureRules.dropCopy(SnapshotFacts(state: "off", reason: "", stillMs: 5)))
        #expect(PictureRules.dropCopy(SnapshotFacts(state: "on", reason: "", stillMs: 0)))
        #expect(PictureRules.dropCopy(SnapshotFacts(state: "unavailable", reason: "away", stillMs: 0)))
        #expect(!PictureRules.dropCopy(SnapshotFacts(state: "on", reason: "", stillMs: 5)))
        #expect(!PictureRules.dropCopy(nil))
    }

    @Test func copiesOfMachinesThatAreGoneGo() {
        #expect(PictureRules.stale(stored: ["a", "b", "c"], paired: ["b"]) == ["a", "c"])
        #expect(PictureRules.stale(stored: [], paired: ["b"]).isEmpty)
    }
}

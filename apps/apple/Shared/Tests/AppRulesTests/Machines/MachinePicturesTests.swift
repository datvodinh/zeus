import AppRules
import Testing

/// Which picture a tile shows, what its capsule says, and when the phone's copy goes.
struct MachinePicturesTests {
    private let now: Int64 = 1_800_000_000_000
    private let minute: Int64 = 60_000

    @Test func theNewerOfTheTwoWins() {
        #expect(PictureRules.newest(person: 10, agent: 20) == .agent)
        #expect(PictureRules.newest(person: 30, agent: 20) == .person)
        #expect(PictureRules.newest(person: 20, agent: 20) == .person)
        #expect(PictureRules.newest(person: 5, agent: nil) == .person)
        #expect(PictureRules.newest(person: nil, agent: 5) == .agent)
        #expect(PictureRules.newest(person: nil, agent: nil) == nil)
        #expect(PictureRules.newest(person: 0, agent: 0) == nil)
    }

    @Test func liveWhileFreshAndOnline() {
        #expect(PictureRules.tag(takenMs: now - 20_000, now: now, online: true) == "Live")
        #expect(PictureRules.tag(takenMs: now - 70_000, now: now, online: true) == "Live")
        #expect(PictureRules.tag(takenMs: now - 2 * minute, now: now, online: true) == "2 min ago")
        #expect(PictureRules.tag(takenMs: now - 2 * 60 * minute, now: now, online: true) == "2 h ago")
        #expect(PictureRules.tag(takenMs: now - 3 * 24 * 60 * minute, now: now, online: true) == "3 d ago")
    }

    @Test func anOfflineMachineIsNeverLive() {
        #expect(PictureRules.tag(takenMs: now - 10_000, now: now, online: false) == "Just now")
        #expect(PictureRules.tag(takenMs: now - 5 * minute, now: now, online: false) == "5 min ago")
    }

    @Test func noPictureNoCapsule() {
        #expect(PictureRules.tag(takenMs: 0, now: now, online: true) == nil)
    }

    @Test func mochiFollowsTheMachine() {
        #expect(PictureRules.mochi(online: false, working: 0) == "offline")
        #expect(PictureRules.mochi(online: true, working: 2) == "working")
        #expect(PictureRules.mochi(online: true, working: 0) == "idle")
    }

    @Test func theNewestAgentDesktopIsTheMostRecentlyTouchedThread() {
        let c = [PictureThread(id: "a", updatedMs: 5), PictureThread(id: "b", updatedMs: 9), PictureThread(id: "c", updatedMs: 1)]
        #expect(PictureRules.latestThread(c) == "b")
        #expect(PictureRules.latestThread([]) == nil)
    }

    @Test func aPictureIsKeptOnlyWhenNewer() {
        #expect(PictureRules.accepts(stored: nil, incoming: 10))
        #expect(PictureRules.accepts(stored: 10, incoming: 20))
        #expect(!PictureRules.accepts(stored: 20, incoming: 20))
        #expect(!PictureRules.accepts(stored: 20, incoming: 10))
        #expect(!PictureRules.accepts(stored: nil, incoming: 0))
    }

    @Test func theCopyStaysWhileAComputerIsAwayOrCannotTakeOne() {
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

    @Test func httpDatesBecomeMilliseconds() {
        #expect(HTTPDate.ms("Thu, 01 Jan 1970 00:00:10 GMT") == 10_000)
        #expect(HTTPDate.ms("Wed, 21 Oct 2015 07:28:00 GMT") == 1_445_412_480_000)
        #expect(HTTPDate.ms("not a date") == nil)
    }
}

/// The card that offers or explains pictures of the computer's own screen.
struct ScreenCardTests {
    @Test func offAndOnlineAsksInTheMachinesOwnName() {
        #expect(ScreenCard.of(SnapshotFacts(state: "off", reason: "", stillMs: 0), os: "darwin", online: true) == .ask(owner: "Mac"))
        #expect(ScreenCard.of(SnapshotFacts(state: "off", reason: "", stillMs: 0), os: "macos", online: true) == .ask(owner: "Mac"))
        #expect(ScreenCard.of(SnapshotFacts(state: "off", reason: "", stillMs: 0), os: "windows", online: true) == .ask(owner: "PC"))
        #expect(ScreenCard.of(SnapshotFacts(state: "off", reason: "", stillMs: 0), os: "linux", online: true) == .ask(owner: "computer"))
    }

    @Test func nothingToAskWhenOnOrOfflineOrUnsaid() {
        #expect(ScreenCard.of(SnapshotFacts(state: "on", reason: "", stillMs: 1), os: "darwin", online: true) == .none)
        #expect(ScreenCard.of(SnapshotFacts(state: "off", reason: "", stillMs: 0), os: "darwin", online: false) == .none)
        #expect(ScreenCard.of(nil, os: "darwin", online: true) == .none)
    }

    @Test func unavailableSaysWhyPlainly() {
        func why(_ r: String, os: String = "darwin") -> ScreenCard {
            ScreenCard.of(SnapshotFacts(state: "unavailable", reason: r, stillMs: 0), os: os, online: true)
        }
        #expect(why("display") == .why("No screen is attached", hint: ""))
        #expect(why("wayland", os: "linux") == .why("This computer uses Wayland, which can't be pictured yet", hint: ""))
        #expect(
            why("permission")
                == .why(
                    "Waiting for Screen Recording on this Mac",
                    hint: "Allow it in System Settings \u{203A} Privacy & Security \u{203A} Screen Recording."))
        #expect(why("platform") == .why("This computer can't be pictured yet", hint: ""))
        #expect(why("away") == .why("This computer is away right now", hint: ""))
        #expect(why("") == .why("This computer can't be pictured yet", hint: ""))
    }

    @Test func theAskNamesWhereThePictureStays() {
        #expect(ScreenCard.title(owner: "Mac") == "Show this Mac's screen?")
        #expect(ScreenCard.title(owner: "PC") == "Show this PC's screen?")
        #expect(ScreenCard.title(owner: "computer") == "Show this computer's screen?")
        #expect(ScreenCard.keptLine(device: "iPhone") == "Only the newest picture is kept, and only on your iPhone.")
        #expect(ScreenCard.keptLine(device: "iPad") == "Only the newest picture is kept, and only on your iPad.")
    }
}

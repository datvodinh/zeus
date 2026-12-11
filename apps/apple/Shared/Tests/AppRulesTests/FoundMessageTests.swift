import AppRules
import Testing

/// A message found by search opens its project's chat at the message.
struct FoundMessageTests {
    let found = FoundMessage(project: "p1", message: "m2")

    @Test func itsOwnChatShowsItOnceLoaded() {
        #expect(found.step(chat: "p1", loaded: true, ids: ["m1", "m2", "m3"]) == .show("m2"))
    }

    @Test func itWaitsForTheChatToLoad() {
        #expect(found.step(chat: "p1", loaded: false, ids: []) == .wait)
        #expect(found.step(chat: "p1", loaded: false, ids: ["m2"]) == .wait)
    }

    @Test func anotherChatLeavesItForItsOwn() {
        #expect(found.step(chat: "p2", loaded: true, ids: ["m2"]) == .wait)
    }

    @Test func aMessageGoneFromItsLoadedChatIsDropped() {
        #expect(found.step(chat: "p1", loaded: true, ids: ["m1", "m3"]) == .drop)
        #expect(found.step(chat: "p1", loaded: true, ids: []) == .drop)
    }

    @Test func theChatOfAnotherProjectLetsItGo() {
        #expect(found.kept(opening: "p1"))
        #expect(!found.kept(opening: "p2"))
    }
}

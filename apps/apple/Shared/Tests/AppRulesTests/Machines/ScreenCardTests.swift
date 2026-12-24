import AppRules
import Testing

struct ScreenCardTests {
    private func card(_ state: String, _ reason: String = "", os: String = "darwin", online: Bool = true) -> ScreenCard {
        ScreenCard.of(SnapshotFacts(state: state, reason: reason, stillMs: 0), os: os, online: online)
    }

    @Test func offAndOnlineAsksInTheMachinesOwnName() {
        #expect(card("off", os: "darwin") == .ask(owner: "Mac"))
        #expect(card("off", os: "macos") == .ask(owner: "Mac"))
        #expect(card("off", os: "windows") == .ask(owner: "PC"))
        #expect(card("off", os: "linux") == .ask(owner: "machine"))
    }

    @Test func nothingToAskWhenOnOrOfflineOrUnsaid() {
        #expect(card("on") == .none)
        #expect(card("off", online: false) == .none)
        #expect(ScreenCard.of(nil, os: "darwin", online: true) == .none)
    }

    @Test func unavailableSaysWhyPlainly() {
        #expect(card("unavailable", "display") == .why("No screen is attached", hint: ""))
        #expect(card("unavailable", "wayland", os: "linux") == .why("This machine uses Wayland, which can\u{2019}t be pictured yet", hint: ""))
        #expect(
            card("unavailable", "permission")
                == .why(
                    "Waiting for Screen Recording on this Mac",
                    hint: "Allow it in System Settings \u{203A} Privacy & Security \u{203A} Screen Recording."))
        #expect(card("unavailable", "away", os: "linux") == .why("This machine is away right now", hint: ""))
        #expect(card("unavailable", "platform", os: "windows") == .why("This PC can\u{2019}t be pictured yet", hint: ""))
        #expect(card("unavailable") == .why("This Mac can\u{2019}t be pictured yet", hint: ""))
    }

    @Test func theAskNamesWhereThePictureStays() {
        #expect(ScreenCard.title(owner: "Mac") == "Show this Mac\u{2019}s screen?")
        #expect(ScreenCard.keptLine(device: "iPhone") == "Only the newest picture is kept, and only on your iPhone.")
    }
}

import AppRules
import Testing

struct ScreenInputEventTests {
    @Test func aHeldKeyGoesWithOnePressAndALockedOneStays() {
        var keys = HeldKeys()
        keys.tap("cmd")
        keys.lock("shift")
        let first = ScreenInputEvent(action: "key", text: "left").with(&keys)
        #expect(first.mods == ["cmd", "shift"])
        #expect(ScreenInputEvent(action: "click").with(&keys).mods == ["shift"])
        keys.tap("shift")
        #expect(keys.on.isEmpty)
    }

    @Test func aSecondTapLetsAHeldKeyGo() {
        var keys = HeldKeys()
        keys.tap("ctrl")
        #expect(keys.on == ["ctrl"])
        keys.tap("ctrl")
        #expect(keys.on.isEmpty)
    }

    @Test func oneTypedLetterWithAKeyHeldIsAShortcut() {
        var keys = HeldKeys()
        #expect(ScreenInputEvent(action: "type", text: "c").with(&keys).action == "type")
        keys.tap("cmd")
        let copy = ScreenInputEvent(action: "type", text: "c").with(&keys)
        #expect(copy.action == "key")
        #expect(copy.mods == ["cmd"])
        keys.tap("cmd")
        let words = ScreenInputEvent(action: "type", text: "hello").with(&keys)
        #expect(words.action == "type")
        #expect(words.mods.isEmpty)
        #expect(keys.on == ["cmd"])
    }

    @Test func movingAndScrollingKeepTheHeldKey() {
        var keys = HeldKeys()
        keys.tap("option")
        #expect(ScreenInputEvent(action: "move", x: 4, y: 5).with(&keys).mods.isEmpty)
        #expect(ScreenInputEvent(action: "scroll", dy: 2).with(&keys).mods.isEmpty)
        #expect(keys.on == ["option"])
    }

    @Test func theTrackpadIsFasterThanTheFingerAndStopsAtTheEdges() {
        let screen = (width: 1280.0, height: 800.0)
        let moved = Trackpad.moved((x: 640, y: 400), by: (x: 40, y: -10), pad: 400, screen: screen)
        #expect(moved.x == 640 + 40 * 1.6 * 3.2)
        #expect(moved.y == 400 - 10 * 1.6 * 3.2)
        #expect(Trackpad.moved((x: 5, y: 795), by: (x: -90, y: 90), pad: 400, screen: screen) == (x: 0, y: 800))
    }
}

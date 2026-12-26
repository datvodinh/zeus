import XCTest

/// iPhone: while the keyboard comes and goes a chat goes straight to its new place, whether it fits on the page, only
/// without the keyboard, or not at all. One that fits flew off the top of the screen, as its page changed its height in the
/// same step. The app's probe (DEBUG) notes from where to where the feed went and how far it got on the way.
final class KeyboardRideTests: AppCase {
    private struct Ride {
        let up: Bool
        let from: Int
        let to: Int
        let low: Int
        let high: Int
    }

    private func rides() -> [Ride] {
        noted("ride").compactMap { line in
            let words = line.split(separator: " ")
            guard words.count == 7 else { return nil }
            let at = words[3...].compactMap { Int($0) }
            return at.count == 4 ? Ride(up: words[2] == "up", from: at[0], to: at[1], low: at[2], high: at[3]) : nil
        }
    }

    private func goesStraight(_ rides: some Sequence<Ride>, _ chat: String) {
        for ride in rides {
            let way = "\(chat), \(ride.up ? "up" : "down") from \(ride.from) to \(ride.to), between \(ride.low) and \(ride.high)"
            XCTAssertTrue(ride.up ? ride.to < ride.from - 100 : ride.to > ride.from + 100, "the chat stayed where it was: \(way)")
            XCTAssertGreaterThanOrEqual(ride.low, min(ride.from, ride.to) - 30, "the chat flew past its place: \(way)")
            XCTAssertLessThanOrEqual(ride.high, max(ride.from, ride.to) + 30, "the chat fell past its place: \(way)")
        }
    }

    private func showsAKeyboard() throws {
        tap("composer")
        try XCTSkipUnless(app.keyboards.firstMatch.waitForExistence(timeout: 6), "this simulator shows no software keyboard")
        skipKeyboardIntro()
    }

    func testAChatGoesStraightToItsPlaceWithTheKeyboard() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.chat(billing, "Note 1: a short one.")
        try await launch()
        openChat("Billing web")
        see(said("Noted."), 30)
        try await openedAtItsEnd("a chat of two lines")
        try showsAKeyboard()
        keyboardAway()

        for notes in [1, 4, 12] {
            for i in 1...notes where !said("Note \(i):").exists {
                try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
                try await Task.sleep(for: .milliseconds(300))
            }
            see(said("Note \(notes):"), 30)
            gone(el("tail"), 30)
            try await Task.sleep(for: .seconds(1.5))
            let (before, stood) = (rides().count, said("Note \(notes):").frame.maxY)
            tap("composer")
            try await eventually("the keyboard comes up", 6) { self.keyboardUp }
            try await Task.sleep(for: .seconds(1.5))
            keyboardAway()
            try await eventually("both ways are noted", 10) { self.rides().count >= before + 2 }
            goesStraight(rides().dropFirst(before), "\(notes) notes")
            XCTAssertEqual(said("Note \(notes):").frame.maxY, stood, accuracy: 2, "\(notes) notes stand elsewhere than before the keyboard")
        }
    }

    /// The first message of a new chat makes its feed while the keyboard is up, so that feed never stood on the page
    /// without it. A finger that pulls the chat down puts the keyboard away too, and the chat comes back to its place.
    func testANewChatGoesStraightToItsPlaceWithTheKeyboard() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.silent)
        try await launch()
        openChat("Billing web")
        try showsAKeyboard()
        type("composer", "Hello there")
        tap("send")
        see(said("Hello there"), 30)
        _ = el("tail").waitForExistence(timeout: 5)
        gone(el("tail"), 40)
        try await Task.sleep(for: .seconds(1.5))
        let before = rides().count
        keyboardAway()
        try await eventually("the way down is noted", 10) { self.rides().count > before }
        goesStraight(rides().dropFirst(before), "the first message")

        try await Task.sleep(for: .seconds(1))
        let stood = said("Hello there").frame.maxY
        tap("composer")
        try await eventually("the keyboard comes up", 6) { self.keyboardUp }
        try await Task.sleep(for: .seconds(1.5))
        let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.25))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: 90)))
        try await eventually("the finger puts the keyboard away", 6) { !self.keyboardUp }
        try await eventually("the message is back at \(stood) and not at \(self.said("Hello there").frame.maxY)", 6) {
            abs(self.said("Hello there").frame.maxY - stood) < 2
        }
    }
}

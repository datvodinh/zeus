import XCTest

/// iPhone: while the keyboard comes and goes a chat goes straight to its new place, whether it fits on the page, only
/// without the keyboard, or not at all. SwiftUI moves one that fits by itself. Moved a second time by the app it flew off
/// the top of the screen. The app's probe (DEBUG) notes from where to where the feed went and how far it got on the way.
final class KeyboardRideTests: AppCase {
    private struct Ride {
        let up: Bool
        let from: Int
        let to: Int
        let low: Int
        let high: Int
    }

    private func rides() -> [Ride] {
        el("chrome-log").label.split(separator: ";").compactMap { part in
            let words = part.split(separator: " ")
            guard words.count == 7, words[1] == "ride" else { return nil }
            let at = words[3...].compactMap { Int($0) }
            return at.count == 4 ? Ride(up: words[2] == "up", from: at[0], to: at[1], low: at[2], high: at[3]) : nil
        }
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
        tap("composer")
        try XCTSkipUnless(app.keyboards.firstMatch.waitForExistence(timeout: 6), "this simulator shows no software keyboard")
        keyboardAway()

        for notes in [1, 4, 12] {
            for i in 1...notes where !said("Note \(i):").exists {
                try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
                try await Task.sleep(for: .milliseconds(300))
            }
            see(said("Note \(notes):"), 30)
            gone(el("tail"), 30)
            try await Task.sleep(for: .seconds(1.5))
            let before = rides().count
            tap("composer")
            try await eventually("the keyboard comes up", 6) { self.keyboardUp }
            try await Task.sleep(for: .seconds(1.5))
            keyboardAway()
            try await eventually("both ways are noted", 10) { self.rides().count >= before + 2 }
            for ride in rides().dropFirst(before) {
                let way = "\(notes) notes, \(ride.up ? "up" : "down") from \(ride.from) to \(ride.to), between \(ride.low) and \(ride.high)"
                XCTAssertTrue(ride.up ? ride.to < ride.from - 100 : ride.to > ride.from + 100, "the chat stayed where it was: \(way)")
                XCTAssertGreaterThanOrEqual(ride.low, min(ride.from, ride.to) - 30, "the chat flew past its place: \(way)")
                XCTAssertLessThanOrEqual(ride.high, max(ride.from, ride.to) + 30, "the chat fell past its place: \(way)")
            }
        }
    }
}

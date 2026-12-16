import XCTest

/// iPhone: the top of a chat (design system, Layout). The messages run up under the title capsule and the buttons with
/// only the system's soft edge over them, the status line is there only while it has something to say, and a long
/// chat opens at its end with no arrow back to it.
final class ChatTopEdgeTests: ShotCase {
    func testAQuietChatHasNoStatusRowInDark() async throws {
        try await top("Dark", appearance: "dark")
    }

    func testAQuietChatHasNoStatusRowInLight() async throws {
        try await top("Light", appearance: "light")
    }

    private func top(_ look: String, appearance: String) async throws {
        try XCTSkipIf(wide)
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        for i in 1...10 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
            try await Task.sleep(for: .milliseconds(250))
        }
        try await launch(appearance: appearance, accent: "default")
        openChat("Billing web")
        see(text("Note 10"), 30)
        shot("ChatTopQuiet" + look)
        let quiet = el("chat-status").exists ? el("chat-status").label : ""
        let arrow = el("scroll-to-bottom").exists

        send("which account")
        see(el("question"), 60)
        hideKeyboard()
        shot("ChatTopNeedsYou" + look)
        XCTAssertEqual(quiet, "", "a quiet chat keeps a status row")
        XCTAssertFalse(arrow, "a long chat opened at its end with the arrow up")
        XCTAssertFalse(el("scroll-to-bottom").exists, "the arrow is up over a chat at its end")
        see(all("chat-status").matching(NSPredicate(format: "label CONTAINS %@", "needs you")).firstMatch, 30)
    }
}

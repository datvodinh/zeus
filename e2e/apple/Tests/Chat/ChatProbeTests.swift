import XCTest

final class ChatProbeTests: ShotCase {
    func testProbe() async throws {
        try XCTSkipIf(wide)
        let billing = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        for i in 1...10 {
            try await broker.chat(billing, "Note \(i): the refund export needs the charge id, the credit note and the amount on one line.")
            try await Task.sleep(for: .milliseconds(250))
        }
        var notes: [String] = []
        for kind in ["new", "edgeHidden", "row", "far2"] {
            try await launch(top: kind)
            openChat("Billing web")
            see(text("Note 10"), 30)
            try await Task.sleep(for: .seconds(4))
            shot("Probe-" + kind)
            notes.append("\(kind): arrow=\(el("scroll-to-bottom").exists) \(el("feed-probe").label)")
            app.swipeUp(velocity: .slow)
            try await Task.sleep(for: .seconds(2))
            shot("Probe-" + kind + "-swiped")
            notes.append("\(kind) swiped: arrow=\(el("scroll-to-bottom").exists) \(el("feed-probe").label)")
            app.terminate()
        }
        XCTFail(notes.joined(separator: " | "))
    }
}

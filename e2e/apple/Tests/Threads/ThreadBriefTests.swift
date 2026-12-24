import XCTest

/// A thread's start: a long brief from the coordinator shows six lines and More, Less folds it again, and a short one
/// is whole with no button. A long note the coordinator sends later folds the same.
final class ThreadBriefTests: AppCase {
    private static var coordinator: String {
        let goal = (1...14).map { "Step \($0): read what the checkout does on Safari and write down each place it differs." }
            .joined(separator: "\\n\\n")
        let note = (1...14).map { "Check \($0): drag with one finger, pinch with two, and write down what the orbits did." }
            .joined(separator: "\\n\\n")
        let start = #"{"mcp":"post_message","args":{"text":"On it."}},{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":""#
        let tell = #"{"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":""#
        return """
            {"rules":[
             {"match":["chat.message","start: note"],"steps":[\(start){{env.text}}","needs":{"kind":"code"}}},\(tell)\(note)"}}]},
             {"match":["chat.message","start: long"],"steps":[\(start)\(goal)","needs":{"kind":"code"}}}]},
             {"match":["chat.message","start:"],"steps":[\(start){{env.text}}","needs":{"kind":"code"}}}]},
             {"match":["thread.idle"],"steps":[{"mcp":"post_message","args":{"text":"{{env.name}} is done."}}]},
             {"match":["New event"],"steps":[{"sleep_ms":1}]}
            ]}
            """
    }

    private static let worker = #"{"rules":[{"match":["Check 1:"],"steps":[{"text":"Checked."}]},{"match":["start:"],"steps":[{"text":"Read it. Nothing differs."}]}]}"#

    private func open(_ message: String) async throws {
        send(message)
        see(said("\(message) is done."), 120)
        openThread(all("thread-chip").matching(NSPredicate(format: "label CONTAINS %@", message)).firstMatch)
    }

    /// Six lines and More, then every line and Less, then six lines again. The height is read from the bubble's top to
    /// the button: the bubble's own frame takes in the words cut away.
    private func folds(_ id: String, _ button: String, last: String) async throws {
        see(el(id), 30)
        see(el(button))
        let high = { self.el(button).frame.minY - self.el(id).frame.minY }
        let folded = high()
        XCTAssertEqual(el(button).label, "More")
        XCTAssertLessThan(folded, 240, "a long one is cut to six lines")
        tap(button)
        try await eventually("More opens all of it") { high() > folded + 200 }
        XCTAssertEqual(el(button).label, "Less")
        see(said(last))
        XCTAssertGreaterThan(el(id).frame.minY, feedBand().lowerBound - 2, "More leaves the first line in sight")
        for _ in 0..<4 where !el(button).isHittable { app.swipeUp() }
        tap(button)
        try await eventually("Less folds it again") { abs(high() - folded) < 2 }
    }

    func testALongBriefFoldsAndAShortOneIsWhole() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        try await open("start: long brief")
        try await folds("thread-brief", "brief-more", last: "Step 14")
        leave()
        try await open("start: short")
        see(el("thread-brief"), 30)
        XCTAssertFalse(el("brief-more").exists, "a brief that fits has no More")
    }

    func testALongNoteFromTheCoordinatorFolds() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        try await open("start: note")
        try await folds("coordinator-note", "note-more", last: "Check 14")
    }
}

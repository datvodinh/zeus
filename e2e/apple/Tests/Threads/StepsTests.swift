import XCTest

/// The steps of a thread: one line in the thread opens them as rows, and steps of one kind in a row are one of them,
/// which opens onto each. Tapping a screen step (contract 15) opens it in place, with the screen as it was and why the
/// step was taken.
final class StepsTests: AppCase {
    private static let reader = #"""
        {"rules":[{"match":["start:"],"steps":[
          {"tool":"Bash","input":{"command":"echo one > a.md; echo two > b.md","description":"Make two notes"}},
          {"tool":"Read","input":{"file_path":"a.md"}},
          {"tool":"Read","input":{"file_path":"b.md"}},
          {"text":"Read both."}]}]}
        """#

    func testStepsOfOneKindAreOneRowThatOpensOntoThem() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", scenario: Self.reader)
        try await launch()
        openChat("Billing web")
        send("start: read them")
        openThread(el("thread-chip"))
        see(said("Read both."), 60)
        try await opensByGliding()
        let both = all("call-group").matching(NSPredicate(format: "label CONTAINS %@", "Read 2 files")).firstMatch
        see(both)
        let one = all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "a.md")).firstMatch
        XCTAssertFalse(one.exists, "the two files stand behind their line")
        press(both)
        see(one)
        press(one)
        see(el("call-page"))
        press(both)
        gone(one)
    }

    /// A thread that fits on the page stands at its end, so what is above the steps makes room for them. The app's probe
    /// (DEBUG) counts the places it stands in on the way: a thread that jumps there has none.
    private func opensByGliding() async throws {
        let (end, last) = (said("Read both."), noted("fold").count)
        let stood = end.frame.maxY
        for (turn, what) in ["the steps open", "the steps close", "the steps open again"].enumerated() {
            tap("calls-line")
            try await eventually("the app's probe noted how \(what)", 10) { self.noted("fold").count > last + turn }
            let at = (noted("fold").last ?? "").split(separator: " ").compactMap { Int($0) }
            XCTAssertEqual(at.count, 4, "the probe said \(noted("fold"))")
            guard at.count == 4 else { return }
            XCTAssertGreaterThan(abs(at[2] - at[1]), 40, "\(what), and what is above did not move")
            XCTAssertGreaterThanOrEqual(at[3], 2, "\(what), and what is above jumped from \(at[1]) to \(at[2])")
            XCTAssertEqual(end.frame.maxY, stood, accuracy: 2, "\(what), and what is under it moved")
        }
    }

    func testTappingAStepOpensTheScreenAsItWasInItsRow() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen steps")
        openThread(el("thread-chip"))
        see(el("open-screen"), 150)
        let click = all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "Clicked at 300, 230")).firstMatch
        let line = el("calls-line")
        see(line, 60)
        if !click.waitForExistence(timeout: 5) { press(line) }
        see(click, 60)
        see(all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "Looked at the screen")).firstMatch)
        press(click)
        see(el("call-page"))
        see(el("step-picture"), 30)
        see(said("focus the field"))
        press(click)
        gone(el("call-page"))
    }
}

import XCTest

/// A thread's steps on the iPhone (design system 66): "Ran N steps" unfolds under its own line as one card, a tap on a
/// row opens it in place, and Full Output pushes the step's own page.
final class StepsInPlaceTests: AppCase {
    private func threadWithSteps() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        openThread(el("thread-chip"))
        see(text("Patched: listen to pointerup only."), 60)
    }

    func testTheLineUnfoldsInPlaceAndFoldsAgain() async throws {
        try await threadWithSteps()
        let line = all("calls-line").matching(NSPredicate(format: "label CONTAINS %@", "Ran 3 steps")).firstMatch
        see(line)
        XCTAssertFalse(el("steps-card").exists, "a line is folded until it is tapped")
        press(line)
        see(el("steps-card"))
        XCTAssertFalse(el("calls-sheet").exists, "no sheet: the steps are under their line")
        XCTAssertGreaterThanOrEqual(el("steps-card").frame.minY, line.frame.maxY - 1, "the card hangs under the line")
        XCTAssertGreaterThanOrEqual(all("call-row").count, 2)
        press(line)
        gone(el("steps-card"))
    }

    func testARowOpensInPlaceAndFullOutputPushesThePage() async throws {
        try await threadWithSteps()
        press(all("calls-line").firstMatch)
        let wrote = all("call-row").matching(NSPredicate(format: "label CONTAINS %@", "pay.ts")).firstMatch
        see(wrote)
        XCTAssertFalse(el("step-detail").exists)
        press(wrote)
        see(el("step-detail"))
        XCTAssertEqual(all("step-detail").count, 1, "one row is open at a time")
        see(el("step-file"))
        let other = all("call-row").element(boundBy: 0)
        if other.label != wrote.label {
            press(other)
            try await eventually("the first row takes the open place") { self.all("step-detail").count == 1 && !self.el("step-file").exists }
            press(wrote)
        }
        tap("step-full-output")
        see(el("call-page"), 30)
        XCTAssertFalse(el("calls-sheet").exists)
        app.navigationBars.buttons.firstMatch.tap()
        see(el("thread-feed"))
        see(el("steps-card"))
    }
}

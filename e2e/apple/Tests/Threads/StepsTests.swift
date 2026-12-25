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
        tap("calls-line")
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

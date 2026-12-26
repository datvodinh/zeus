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

    private static let many: String = {
        let read = #"{"tool":"Read","input":{"file_path":"README.md"}}"#
        let parts = (1...14).map { #"{"text":"I am done with part \#($0) and go on."},"# + read }.joined(separator: ",")
        let runs = #"{"tool":"Bash","input":{"command":"sleep 900","description":"Run every test"}}"#
        return #"{"rules":[{"match":["start:"],"steps":[\#(parts),{"text":"Now all of it."},\#(read),\#(read),\#(runs)]}]}"#
    }()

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
        let end = said("Read both.")
        let stood = end.frame.maxY
        for what in ["the steps open", "the steps close", "the steps open again"] {
            guard let way = try await folds("calls-line", what) else { return }
            XCTAssertGreaterThan(abs(way.to - way.from), 40, "\(what), and what is above did not move")
            XCTAssertGreaterThanOrEqual(way.between, 2, "\(what), and what is above jumped from \(way.from) to \(way.to)")
            XCTAssertEqual(end.frame.maxY, stood, accuracy: 2, "\(what), and what is under it moved")
        }
    }

    /// Presses a line that opens steps. From where to where the top of the feed goes, and in how many places between.
    private func folds(_ id: String, _ what: String) async throws -> (from: Int, to: Int, between: Int)? {
        let last = noted("fold").count
        tap(id)
        try await eventually("the app's probe noted how \(what)", 10) { self.noted("fold").count > last }
        let at = (noted("fold").last ?? "").split(separator: " ").compactMap { Int($0) }
        XCTAssertEqual(at.count, 4, "the probe said \(noted("fold"))")
        return at.count == 4 ? (at[1], at[2], at[3]) : nil
    }

    /// In a thread longer than the page Mochi's line opens the steps above it and stays where it is: the page has its new
    /// height at once and only its rows move. They do from the first time on, though a thread as long as this one lays out
    /// its rows as you scroll.
    func testMochisLineOpensTheStepsOfALongThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", scenario: Self.many)
        try await launch()
        openChat("Billing web")
        send("start: read them")
        openThread(el("thread-chip"))
        see(said("Now all of it."), 90)
        leave()
        openThread(el("thread-chip"))
        let line = el("tail")
        settled(line)
        try await Task.sleep(for: .seconds(2))
        let (stood, leapt) = (line.frame.maxY, noted("leapt").count)
        for what in ["the steps open", "the steps close"] {
            guard let way = try await folds("tail", what) else { return }
            XCTAssertGreaterThan(abs(way.to - way.from), 40, "\(what), and the page did not make room")
            XCTAssertEqual(way.between, 0, "\(what), and the page went from \(way.from) to \(way.to) beside its rows")
            XCTAssertEqual(line.frame.maxY, stood, accuracy: 2, "\(what), and the line moved")
        }
        XCTAssertEqual(noted("leapt").count, leapt, "rows jumped to their place: \(noted("leapt"))")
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

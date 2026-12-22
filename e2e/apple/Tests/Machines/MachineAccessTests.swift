import XCTest

/// A project asks before it uses a machine (docs/product/agents/approvals.md, A project asks to use a machine):
/// the ask has its own Inbox page with three answers, and the card in the thread folds to the one you gave.
final class MachineAccessTests: AppCase {
    private func access(_ project: String) async throws -> (always: [String], once: [String]) {
        let row = try await broker.projectList().first { $0["id"] as? String == project } ?? [:]
        return (row["machines"] as? [String] ?? [], row["machinesOnce"] as? [String] ?? [])
    }

    private func asks() async throws -> Int {
        (((try await broker.do(["questionList": [:]])["questions"] as? JSON)?["questions"] as? [JSON]) ?? []).count
    }

    /// Whether an element leaves the screen in time. Not async: XCTWaiter's wait is not for asynchronous code.
    private func leaves(_ e: XCUIElement, _ timeout: TimeInterval) -> Bool {
        let left = XCTNSPredicateExpectation(predicate: NSPredicate(format: "exists == false"), object: e)
        return XCTWaiter.wait(for: [left], timeout: timeout) == .completed
    }

    /// A thread that waits for the machine it was placed on; returns the project and the machine.
    private func asking() async throws -> (project: String, machine: String) {
        broker.asksFirst = true
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        let box = try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: tidy the tests")
        try await eventually("the thread asks for linux-02", 60) { try await asks() == 1 }
        return (p, box)
    }

    func testDontAllowOnTheInboxPageIsTakenBackWithUndo() async throws {
        try XCTSkipIf(wide)
        _ = try await asking()
        openInbox()
        let row = el("inbox-question")
        see(row, 30)
        see(text("Use linux-02?"))
        row.tap()
        see(el("machine-page"))
        see(text("Let Billing web use linux-02?"))
        see(el("machine-status"))

        // Undo inside the hold: the ask is back and nothing was sent.
        tap("machine-deny")
        tap("toast-action")
        see(el("inbox-question"))
        let pending = try await asks()
        XCTAssertEqual(pending, 1)
    }

    func testAllowOnceOnTheInboxPageRunsTheThreadAndTheCardFolds() async throws {
        try XCTSkipIf(wide)
        let (p, box) = try await asking()
        openInbox()
        let row = el("inbox-question")
        see(row, 30)
        row.tap()
        let page = el("machine-page")
        see(page)
        see(el("machine-status"))
        tap("machine-once")
        // A touch made while the page still slides in misses the button. The page leaves when the answer is taken, which
        // takes over 5 seconds on a slow runner: a second tap then looks for a button that is gone.
        if !leaves(page, 20) { tap("machine-once") }
        try await eventually("the project has linux-02 for this thread", 30) {
            let now = try await access(p)
            return now.always.isEmpty && now.once == [box]
        }
        gone(el("inbox-question"), 20)

        // The thread runs, and its card is one line with a chevron that shows the three answers again.
        tab("Projects")
        if !el("composer").exists { openChat("Billing web") }
        openThread(threadLink(), 30)
        see(text("Okay."), 60)
        see(el("question-answered"))
        see(text("Allowed once"))
        XCTAssertFalse(el("question-option").exists)
        tap("question-fold")
        see(el("question-machine"))
        XCTAssertEqual(all("question-option").count, 3)
    }

    func testAlwaysAllowOnTheInboxPageKeepsTheMachineForTheProject() async throws {
        try XCTSkipIf(wide)
        let (p, box) = try await asking()
        openInbox()
        let row = el("inbox-question")
        see(row, 30)
        row.tap()
        see(el("machine-page"))
        // The test's passkey lives in the stack, not in the simulator: the stack confirms it for the app.
        try await broker.stepUp()
        tap("machine-always")
        try await eventually("the project always has linux-02", 20) {
            let now = try await access(p)
            return now.always == [box] && now.once.isEmpty
        }
        gone(el("inbox-question"), 20)
        XCTAssertFalse(el("toast-action").exists, "Always Allow is confirmed with the passkey and has no Undo")
    }
}

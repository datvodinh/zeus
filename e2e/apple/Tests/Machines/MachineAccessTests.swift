import XCTest

/// A project asks before it uses a machine (docs/product/agents/approvals.md, A project asks to use a machine): the
/// question stands in the Inbox with three answers, and the one in the thread folds to the one you gave.
final class MachineAccessTests: AppCase {
    private func access(_ project: String) async throws -> (always: [String], once: [String]) {
        let row = try await broker.projectList().first { $0["id"] as? String == project } ?? [:]
        return (row["machines"] as? [String] ?? [], row["machinesOnce"] as? [String] ?? [])
    }

    private func asks() async throws -> Int {
        (((try await broker.do(["questionList": [:]])["questions"] as? JSON)?["questions"] as? [JSON]) ?? []).count
    }

    /// A thread that waits for the machine it was placed on, open in the Inbox; returns the project and the machine.
    private func waiting() async throws -> (project: String, machine: String) {
        broker.asksFirst = true
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        let box = try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: tidy the tests")
        try await eventually("the thread asks for linux-02", 60) { try await asks() == 1 }
        openInbox()
        see(el("approval-detail"), 30)
        see(text("Use linux-02 for this project?"))
        see(el("question-machine"))
        XCTAssertEqual(all("question-option").count, 3)
        return (p, box)
    }

    func testDontAllowInTheInboxIsTakenBackWithUndo() async throws {
        try XCTSkipIf(wide)
        _ = try await waiting()
        press(option("Don"))
        see(text("Not allowed"))
        tap("toast-action")
        see(el("approval-detail"))
        let pending = try await asks()
        XCTAssertEqual(pending, 1, "Undo inside the hold: nothing was sent")
    }

    func testAllowOnceInTheInboxRunsTheThreadAndItsQuestionFolds() async throws {
        try XCTSkipIf(wide)
        let (p, box) = try await waiting()
        press(option("Allow Once"))
        see(text("Allowed once"))
        see(el("inbox-clear"))
        try await eventually("the project has linux-02 for this thread", 40) {
            let now = try await access(p)
            return now.always.isEmpty && now.once == [box]
        }

        // The thread runs, and its question is what you answered; a touch shows the three answers again.
        tab("Projects")
        openChat("Billing web")
        openThread(threadLink(), 30)
        see(text("Okay."), 60)
        see(el("question-answered"))
        XCTAssertFalse(el("question-option").exists)
        tap("question-fold")
        see(text("Always Allow"))
    }

    func testAlwaysAllowInTheInboxKeepsTheMachineForTheProject() async throws {
        try XCTSkipIf(wide)
        let (p, box) = try await waiting()
        // Always is confirmed with Face ID before it is held for Undo.
        try await deviceKey()
        press(option("Always Allow"))
        see(text("Always allowed"))
        see(el("inbox-clear"))
        try await eventually("the project always has linux-02", 40) {
            let now = try await access(p)
            return now.always == [box] && now.once.isEmpty
        }
    }
}

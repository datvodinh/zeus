import XCTest

/// A project on its way to another computer (contract 20): the Coordinator page's state line and the chat's status
/// line read "Moving to mac-studio", Move To is off, and the line gives way once the project lands.
final class CoordinatorStateTests: AppCase {
    func testAMovingProjectReadsMovingTo() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let first = try await broker.machine("linux-01")
        let studio = try await broker.machine("mac-studio")
        // A project of its own opens mac-studio's records, which are then held up: the move waits on them.
        _ = try await broker.project("Other", on: studio)
        _ = try await broker.project("Billing web", on: first)
        try await broker.hold("mac-studio", "on")
        try await launch()
        openChat("Billing web")
        openOverview("settings")
        tap("project-coordinator")
        see(el("coordinator-page"))
        let rows = all("coordinator-move")
        rows.matching(NSPredicate(format: "label CONTAINS %@", "mac-studio")).firstMatch.tap()
        see(text("Moving to mac-studio"))
        XCTAssertFalse(rows.matching(NSPredicate(format: "label CONTAINS %@", "linux-01")).firstMatch.isEnabled)
        tab("Projects")
        openChat("Billing web")
        see(el("coordinator-moving"))

        try await broker.hold("mac-studio", "off")
        gone(el("coordinator-moving"), 40)
        try await eventually("the project is on mac-studio") {
            let row = try await broker.projectList().first { $0["name"] as? String == "Billing web" }
            return row?["coordinatorMachine"] as? String == studio && row?["coordinatorState"] as? String == "ready"
        }
    }
}

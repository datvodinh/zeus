import XCTest

/// A project on its way to another machine (contract 20): its Runs on page and the chat's last line say where to, the
/// other machines are off meanwhile, and the line gives way once the project lands.
final class CoordinatorStateTests: AppCase {
    func testAMovingProjectReadsMovingTo() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let first = try await broker.machine("linux-01")
        let studio = try await broker.machine("mac-studio")
        // A project of its own opens mac-studio's records, which are then held up: the move waits on them.
        _ = try await broker.project("Other", on: studio)
        _ = try await broker.project("Billing web", on: first)
        try await launch()
        openChat("Billing web")
        send("hello")
        see(text("hello"))
        try await broker.hold("mac-studio", "on")
        openOverview("settings")
        tap("project-coordinator")
        see(el("coordinator-page"))
        let rows = all("coordinator-move")
        rows.matching(NSPredicate(format: "label CONTAINS %@", "mac-studio")).firstMatch.tap()
        try await eventually("the page says where it goes") { (self.el("coordinator-now").value as? String ?? "") == "Moving to mac-studio" }
        XCTAssertFalse(rows.matching(NSPredicate(format: "label CONTAINS %@", "linux-01")).firstMatch.isEnabled)
        tab("Projects")
        openChat("Billing web")
        let line = all("tail").matching(NSPredicate(format: "label CONTAINS %@", "Moving to mac-studio")).firstMatch
        see(line)

        try await broker.hold("mac-studio", "off")
        gone(line, 40)
        try await eventually("the project is on mac-studio") {
            let row = try await broker.projectList().first { $0["name"] as? String == "Billing web" }
            return row?["coordinatorMachine"] as? String == studio && row?["coordinatorState"] as? String == "ready"
        }
    }
}

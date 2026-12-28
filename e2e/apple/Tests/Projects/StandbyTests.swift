import XCTest

/// Project settings > Machines: nobody takes over until you choose one of your other machines that can run a project,
/// and the broker has the choice.
final class StandbyTests: AppCase {
    func testChoosingAStandby() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let first = try await broker.machine("linux-01")
        let second = try await broker.machine("mac-studio")
        _ = try await broker.project("Billing web", on: first)
        try await launch()
        openChat("Billing web")
        openOverview("settings")
        tap("project-machines")
        see(el("project-access"))
        see(el("coordinator-standby"))
        XCTAssertEqual(el("coordinator-standby").value as? String, "It waits")
        pick("coordinator-standby", "Use mac-studio")
        try await eventually("the broker has the standby") {
            try await broker.projectList().first { $0["name"] as? String == "Billing web" }?["coordinatorStandby"] as? String == second
        }
        try await eventually("the row shows the choice") { self.el("coordinator-standby").value as? String == "Use mac-studio" }
    }
}

import XCTest

/// Project settings > Coordinator (component 54): the Standby row is Off until you choose one of your other
/// computers that can run a coordinator, and the broker has the choice.
final class StandbyTests: AppCase {
    func testChoosingAStandby() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let first = try await broker.machine("linux-01")
        let second = try await broker.machine("mac-studio")
        _ = try await broker.do(["projectCreate": ["name": "Billing web", "coordinatorMachine": first]])
        try await launch()
        openChat("Billing web")
        openOverview("settings")
        tap("project-coordinator")
        see(el("coordinator-page"))
        see(el("coordinator-standby-row"))
        tap("coordinator-standby")
        // The menu's row is the one button that says only the computer's name; its Move To row says its system too.
        let item = app.buttons.matching(NSPredicate(format: "label == %@", "mac-studio")).firstMatch
        see(item)
        item.tap()
        try await eventually("the broker has the standby") {
            try await broker.projectList().first { $0["name"] as? String == "Billing web" }?["coordinatorStandby"] as? String == second
        }
    }
}

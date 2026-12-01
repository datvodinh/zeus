import XCTest

/// iPhone: hold a project's row for its menu (Pin, Mute, Archive) over a preview of its chat. The preview is drawn
/// outside the screen, so it must be handed what it reads: without that, holding a row ends the app.
final class ProjectHoldTests: AppCase {
    func testHoldingAProjectShowsItsMenuAndPins() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        _ = try await broker.project("Docs")
        try await broker.coordinator(Scenarios.coordinator)
        try await launch()
        openChat("Billing web")
        send("hello")
        see(text("Noted."), 30)
        tab("Projects")

        // A project with messages: the preview draws them.
        let billing = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Billing web")).firstMatch
        see(billing)
        billing.press(forDuration: 1.2)
        see(el("hold-mute-project"))
        see(el("project-preview"))
        XCTAssertEqual(app.state, .runningForeground)
        tap("hold-mute-project")
        try await eventually("Billing web is muted") {
            try await broker.projectList().first { $0["name"] as? String == "Billing web" }?["muted"] as? Bool == true
        }

        // A project with no messages yet.
        let docs = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", "Docs")).firstMatch
        see(docs)
        docs.press(forDuration: 1.2)
        see(el("hold-pin-project"))
        XCTAssertEqual(app.state, .runningForeground)
        tap("hold-pin-project")
        try await eventually("Docs is pinned") { try await broker.projectList().first?["name"] as? String == "Docs" }
    }
}

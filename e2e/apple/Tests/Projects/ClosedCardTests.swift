import XCTest

/// A card that suggests something can be closed. It stays closed on every device, and the project's settings still
/// offer what it did.
final class ClosedCardTests: AppCase {
    override var codeHost: Bool { true }

    private func row(_ project: String) async throws -> JSON? {
        try await broker.projectList().first { $0["id"] as? String == project }
    }

    func testAClosedCardStaysAwayAndTheSettingsStillChoose() async throws {
        landscape()
        let project = try await broker.project("Storefront")
        try await broker.oldProject(project)
        try await launch()
        openChat("Storefront", until: "choose-repository")
        tap("choose-repository-close")
        gone(el("choose-repository"))
        try await eventually("every device hears that it is closed") {
            try await self.row(project)?["closed"] as? [String] == ["repository"]
        }

        app.terminate()
        try await launch()
        openChat("Storefront", until: "composer")
        XCTAssertFalse(el("choose-repository").exists)
        openOverview("settings")
        tap("project-code")
        let web = all("repo").matching(NSPredicate(format: "label CONTAINS %@", "acme/web")).firstMatch
        if see(web) { press(web) }
        tap("sheet-primary")
        try await eventually("the project has its repository") {
            try await self.row(project)?["repository"] as? String == "acme/web"
        }
        try await eventually("the settings name it; they say \(el("project-code").label)") {
            self.el("project-code").label.contains("acme/web")
        }
    }
}

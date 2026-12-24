import XCTest

/// New Project and a project's new chat on iPhone.
final class NewProjectTests: AppCase {
    private func repo(_ name: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "identifier == 'repo' AND label CONTAINS %@", "acme/\(name)")).firstMatch
    }

    private func openPage() {
        tap("new-project-phone")
        see(el("new-project-sheet"))
    }

    /// Picks a repository under Code; the page is back with it.
    private func choose(_ name: String) {
        tap("project-code")
        see(repo(name))
        repo(name).tap()
        gone(el("code-sheet"))
    }

    private func value(_ id: String) -> String { "\(el(id).label) \(el(id).value ?? "")" }

    private func row(_ name: String) async throws -> JSON? {
        try await broker.projectList().first { $0["name"] as? String == name }
    }

    func testARepositoryNamesTheProjectAndItsFirstMessage() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Ledger")
        for name in ["pricing-study", "billing-web", "docs-site", "checkout"] { try await broker.repository(name) }
        try await broker.machine("linux-01", repos: ["acme/pricing-study", "acme/billing-web", "acme/docs-site"])
        let studio = try await broker.machine("mac-studio", repos: ["acme/billing-web", "acme/checkout"])
        try await launch()
        openPage()
        XCTAssertFalse(el("create-project").isEnabled, "a project needs a name")
        tap("project-look")
        see(el("look-sheet"))
        tap("tint-rose")
        tap("sheet-close")
        gone(el("look-sheet"))

        // A repository fills the name in and moves the project to a machine that has it. It is one choice: another
        // replaces it.
        tap("project-code")
        see(repo("billing-web"))
        XCTAssertTrue(repo("billing-web").label.contains("linux-01, mac-studio"), repo("billing-web").label)
        repo("checkout").tap()
        gone(el("code-sheet"))
        XCTAssertEqual(el("project-name").value as? String, "Checkout")
        try await eventually("it runs on mac-studio") { self.value("project-coordinator").contains("mac-studio") }
        choose("pricing-study")
        XCTAssertEqual(el("project-name").value as? String, "Pricing study")
        XCTAssertTrue(value("project-code").contains("acme/pricing-study"), value("project-code"))
        try await eventually("it runs on linux-01") { self.value("project-coordinator").contains("linux-01") }

        // The machine you choose stays, whatever you pick after it.
        pick("project-coordinator", "mac-studio")
        try await eventually("it runs on mac-studio") { self.value("project-coordinator").contains("mac-studio") }
        choose("docs-site")
        XCTAssertTrue(value("project-coordinator").contains("mac-studio"), "your choice stays")
        XCTAssertEqual(el("project-name").value as? String, "Docs site", "another repository replaces the name it filled")

        try await startProject()
        see(el("new-chat-name"))
        XCTAssertEqual(el("new-chat-name").label, "Docs site")
        XCTAssertEqual(all("first-message").count, 3)
        let made = try await row("Docs site")
        XCTAssertEqual(made?["coordinatorMachine"] as? String, studio)
        XCTAssertEqual(made?["repository"] as? String, "acme/docs-site")
        XCTAssertTrue((made?["avatar"] as? String ?? "").contains(".rose"), "\(made?["avatar"] ?? "")")

        // Until there is a message the row says its repository, and it is first.
        leave()
        let top = all("project-row").firstMatch
        see(top)
        XCTAssertTrue(top.label.contains("Docs site") && top.label.contains("acme/docs-site"), top.label)
        top.tap()

        // Your own words: the lines stay while you type.
        see(el("new-chat-name"))
        type("composer", "Check")
        XCTAssertEqual(all("first-message").count, 3)
        el("composer").typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 5))
        app.buttons.matching(NSPredicate(format: "identifier == 'first-message' AND label BEGINSWITH 'Run the tests'")).firstMatch.tap()
        see(el("you-message"))
        gone(el("first-message"))
        XCTAssertFalse(el("new-chat-name").exists)
    }

    func testANameAndANewRepository() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let host = try await broker.machine("linux-01")
        try await launch()
        tap("new-project-zero")
        see(el("new-project-sheet"))
        see(el("coordinator-row"))
        XCTAssertFalse(el("project-coordinator").exists, "one machine is not a choice")
        type("project-name", "Market notes")
        try await eventually("the new repository has its name") { self.value("project-code").contains("acme/market-notes") }
        XCTAssertTrue(el("create-project").isHittable, "Start Project rides above the keyboard")
        XCTAssertTrue(el("project-name").isHittable)
        XCTAssertLessThanOrEqual(el("coordinator-row").frame.maxY, el("create-project").frame.minY, "the rows are whole")
        try await eventually("the project can start") { self.el("create-project").isEnabled }
        el("project-name").typeText("\n")
        see(el("new-chat-name"))
        let made = try await row("Market notes")
        XCTAssertEqual(made?["coordinatorMachine"] as? String, host)
        XCTAssertEqual(made?["repository"] as? String, "acme/market-notes", "the GitHub App made it")
    }

    func testYourNameStaysWhateverRepositoryYouFind() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Ledger")
        let names = ["pricing-study", "billing-web", "docs-site", "checkout", "mobile-ci", "landing", "infra"]
        for name in names { try await broker.repository(name) }
        try await broker.machine("linux-01", repos: names.map { "acme/\($0)" })
        try await launch()
        openPage()
        type("project-name", "Trials")
        tap("project-code")
        see(repo("checkout"))
        type("repo-search", "infra")
        see(repo("infra"))
        gone(repo("checkout"))
        repo("infra").tap()
        gone(el("code-sheet"))
        XCTAssertEqual(el("project-name").value as? String, "Trials", "your name stays")
        XCTAssertTrue(value("project-code").contains("acme/infra"), value("project-code"))
        try await eventually("the project can start") { self.el("create-project").isEnabled }
    }

    func testNoMachineThenAddingOne() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        // No project yet: once there is one, a machine holds it.
        try await launch()
        openPage()
        type("project-name", "Website")
        XCTAssertFalse(el("create-project").isEnabled, "a project needs a machine")
        tap("coordinator-add")
        see(el("add-machine-sheet"))
        tap("sheet-close")
        gone(el("add-machine-sheet"))
        try await broker.machine("linux-01")
        see(el("coordinator-row"))
        try await eventually("the project can start") { self.el("create-project").isEnabled }
    }

    func testCreatingAndWhatCouldNotBeCreated() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Billing web")
        try await broker.repository("pricing-study")
        try await broker.machine("linux-01", repos: ["acme/pricing-study"])
        try await launch(state: "failing")
        openPage()
        choose("pricing-study")
        tap("create-project")
        see(el("create-failed"))
        XCTAssertEqual(el("project-name").value as? String, "Pricing study", "nothing you entered is lost")
        XCTAssertTrue(el("create-project").isEnabled, "it can be tried again")

        app.terminate()
        try await launch(state: "slow", slow: 6)
        tap("new-project-phone")
        see(el("new-project-sheet"), 60)
        tap("project-code")
        see(repo("pricing-study"), 60)
        repo("pricing-study").tap()
        gone(el("code-sheet"))
        tap("create-project")
        try await eventually("it says it is starting", 4) { self.el("create-project").label == "Starting" }
        see(el("new-chat-name"), 60)
    }
}

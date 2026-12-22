import XCTest

/// New Project and a project's new chat (component 54) on iPhone.
final class NewProjectTests: ShotCase {
    private func picture(_ board: String) { if shots { shot(board) } }

    private func repo(_ name: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "identifier == 'repo' AND label BEGINSWITH %@", name)).firstMatch
    }

    private func openSheet() {
        tap("new-project-phone")
        see(el("new-project-sheet"))
        see(el("mochi-row"))
    }

    private func row(_ name: String) async throws -> JSON? {
        try await broker.projectList().first { $0["name"] as? String == name }
    }

    func testARepositoryNamesTheProjectAndItsFirstMessage() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Ledger")
        for name in ["pricing-study", "billing-web", "docs-site", "checkout", "mobile-ci"] { try await broker.repository(name) }
        let first = try await broker.machine("linux-01", repos: ["acme/pricing-study", "acme/billing-web", "acme/docs-site"])
        let studio = try await broker.machine("mac-studio", repos: ["acme/billing-web", "acme/checkout", "acme/mobile-ci"])
        try await launch()
        openSheet()
        see(repo("checkout"))
        XCTAssertFalse(el("create-project").isEnabled, "a project needs a name and a repository")
        XCTAssertTrue(repo("billing-web").label.contains("linux-01 \u{00B7} mac-studio"), repo("billing-web").label)
        XCTAssertEqual(app.keyboards.count, 0, "no keyboard until you ask for it")
        picture("NewProject")
        print("SIZE row \(el("mochi-row").frame) name \(el("project-name").frame) create \(el("create-project").frame) screen \(app.frame)")

        XCTAssertEqual(el("mochi-row").value as? String, el("mascot-fill-2").value as? String, "the project's face is in the middle")

        // Another Mochi: the row moves, and its three fills are its own.
        let face = el("mochi-row").value as? String ?? "", mochi = el("mochi-row").frame
        el("mochi-row").swipeLeft()
        try await eventually("another Mochi is in the middle") { (self.el("mochi-row").value as? String ?? "") != face }
        tap("mascot-fill-3")
        XCTAssertEqual(el("mochi-row").value as? String, el("mascot-fill-2").value as? String)
        picture("NewProjectLook")

        // A repository fills the name in, moves the coordinator to a computer that has it, and lets go of both. It is
        // one choice: another replaces it.
        repo("checkout").tap()
        XCTAssertEqual(el("project-name").value as? String, "Checkout")
        XCTAssertTrue(el("project-coordinator").label.contains("mac-studio"), el("project-coordinator").label)
        XCTAssertTrue(el("create-project").isEnabled)
        repo("checkout").tap()
        XCTAssertFalse(el("create-project").isEnabled)
        repo("pricing-study").tap()
        XCTAssertEqual(el("project-name").value as? String, "Pricing study")
        XCTAssertTrue(el("project-coordinator").label.contains("linux-01"), el("project-coordinator").label)
        XCTAssertEqual(el("mochi-row").frame, mochi, "only the repositories scroll")
        picture("NewProjectPicked")

        // The computer you choose stays, whatever you pick after it.
        tap("project-coordinator")
        let other = app.buttons["mac-studio"].firstMatch
        see(other)
        picture("NewProjectHost")
        other.tap()
        try await eventually("the coordinator is on mac-studio") { self.el("project-coordinator").label.contains("mac-studio") }
        repo("docs-site").tap()
        XCTAssertTrue(el("project-coordinator").label.contains("mac-studio"), "your choice stays")
        XCTAssertEqual(el("project-name").value as? String, "Docs site", "another repository replaces the name it filled")
        repo("pricing-study").tap()
        XCTAssertFalse(repo("docs-site").isSelected)

        tap("create-project")
        see(el("new-chat-name"))
        XCTAssertEqual(el("new-chat-name").label, "Pricing study")
        XCTAssertTrue(el("new-chat-line").label.contains("pricing-study") && el("new-chat-line").label.contains("mac-studio"), el("new-chat-line").label)
        XCTAssertEqual(all("first-message").count, 3)
        picture("NewChat")
        let made = try await row("Pricing study")
        XCTAssertEqual(made?["coordinatorMachine"] as? String, studio)
        XCTAssertEqual(made?["repository"] as? String, "acme/pricing-study")
        XCTAssertEqual(made?["repos"] as? [String], ["acme/pricing-study"])
        XCTAssertEqual((made?["avatar"] as? String)?.suffix(2), "-3")
        XCTAssertNotEqual(first, studio)

        // Until there is a message the row says its repository, and it is first.
        backFrom("Pricing study")
        let top = all("project-row").firstMatch
        see(top)
        XCTAssertTrue(top.label.contains("Pricing study") && top.label.contains("pricing-study"), top.label)
        picture("NewProjectRow")
        top.tap()

        // Your own words: the lines stay while you type.
        see(el("new-chat-name"))
        type("composer", "Check March prices")
        XCTAssertEqual(all("first-message").count, 3)
        picture("NewChatTyped")
        el("composer").typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 18))
        app.buttons.matching(NSPredicate(format: "identifier == 'first-message' AND label BEGINSWITH 'Run the tests'")).firstMatch.tap()
        see(el("you-message"))
        gone(el("first-message"))
        XCTAssertFalse(el("new-chat-name").exists)
        picture("NewChatSent")
    }

    func testANameAndANewRepository() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let host = try await broker.machine("linux-01")
        try await launch()
        tap("new-project-zero")
        see(el("new-project-sheet"))
        see(el("coordinator-row"))
        XCTAssertFalse(el("project-coordinator").exists, "one computer is not a choice")
        see(el("make-repository"))
        tap("make-repository")
        picture("NewProjectNoRepos")
        type("project-name", "Market notes")
        XCTAssertTrue(el("create-project").isHittable, "Create rides above the keyboard")
        XCTAssertTrue(el("project-name").isHittable)
        XCTAssertLessThanOrEqual(el("coordinator-row").frame.maxY, el("create-project").frame.minY, "the Coordinator row is whole")
        picture("NewProjectTyped")
        el("project-name").typeText("\n")
        see(el("new-chat-name"))
        XCTAssertTrue(el("new-chat-line").label.contains("linux-01"), el("new-chat-line").label)
        picture("NewChatNoRepos")
        let made = try await row("Market notes")
        XCTAssertEqual(made?["coordinatorMachine"] as? String, host)
        XCTAssertEqual(made?["repository"] as? String, "acme/market-notes", "the GitHub App made it")
    }

    /// The keyboard never holds the sheet: Done, a touch outside the name and the start of a scroll each put it away,
    /// and every repository is in reach after it.
    func testTheKeyboardGoesAndTheFormStaysInReach() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Ledger")
        let names = ["pricing-study", "billing-web", "docs-site", "checkout", "mobile-ci", "landing", "infra"]
        for name in names { try await broker.repository(name) }
        try await broker.machine("linux-01", repos: names.map { "acme/\($0)" })
        try await launch()
        openSheet()
        see(repo("checkout"))
        let up = { self.app.keyboards.count > 0 }, down = { self.app.keyboards.count == 0 }

        type("project-name", "Trials")
        XCTAssertTrue(up())
        XCTAssertTrue(el("create-project").isHittable, "Create rides above the keyboard")
        picture("NewProjectKeyboard")
        let done = app.keyboards.buttons.matching(NSPredicate(format: "identifier ==[c] 'done' OR label ==[c] 'done'")).firstMatch
        see(done)
        done.tap()
        try await eventually("Done puts the keyboard away") { down() }
        see(el("new-project-sheet"))
        XCTAssertFalse(el("create-project").isEnabled, "a name alone creates nothing")
        XCTAssertEqual(el("project-name").value as? String, "Trials")

        el("project-name").tap()
        try await eventually("the keyboard is back") { up() }
        app.staticTexts["New Project"].firstMatch.tap()
        try await eventually("a touch outside the name puts the keyboard away") { down() }
        see(el("new-project-sheet"))

        el("project-name").tap()
        try await eventually("the keyboard is back") { up() }
        let from = el("coordinator-row").coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -160)))
        try await eventually("the start of a scroll puts the keyboard away") { down() }
        picture("NewProjectKeyboardGone")

        // A row touched with the keyboard up is still chosen.
        el("project-name").tap()
        try await eventually("the keyboard is back") { up() }
        let top = repo("pricing-study")
        top.tap()
        try await eventually("the keyboard is away") { down() }
        XCTAssertTrue(top.isSelected, "what is touched still acts")
        repo("infra").tap()
        XCTAssertTrue(repo("infra").isSelected, "the last repository is in reach")
        XCTAssertEqual(el("project-name").value as? String, "Trials", "your name stays")
        XCTAssertTrue(el("create-project").isEnabled)
    }

    func testNoComputerThenAddingOne() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        // No project yet: once there is one, a computer holds it.
        try await launch()
        openSheet()
        type("project-name", "Website")
        hideKeyboard()
        XCTAssertFalse(el("create-project").isEnabled, "a coordinator needs a computer")
        picture("NewProjectNoHost")
        tap("coordinator-add")
        see(el("add-machine-sheet"))
        tap("add-machine-close")
        gone(el("add-machine-sheet"))
        try await broker.repository("pricing-study")
        try await broker.machine("linux-01", repos: ["acme/pricing-study"])
        see(el("coordinator-row"))
        XCTAssertFalse(el("create-project").isEnabled, "a project needs a repository")
        tap("make-repository")
        try await eventually("Create is on") { self.el("create-project").isEnabled }
    }

    func testCreatingAndWhatCouldNotBeCreated() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Billing web")
        try await broker.repository("pricing-study")
        try await broker.machine("linux-01", repos: ["acme/pricing-study"])
        try await launch(state: "failing")
        openSheet()
        see(repo("pricing-study"))
        repo("pricing-study").tap()
        let at = el("create-project").frame
        tap("create-project")
        see(el("create-failed"))
        try await eventually("Create is where it was: the line was already there", 4) { self.el("create-project").frame == at }
        XCTAssertEqual(el("project-name").value as? String, "Pricing study", "nothing you entered is lost")
        picture("NewProjectFailed")

        app.terminate()
        try await launch(state: "slow", slow: 6)
        openSheet()
        see(repo("pricing-study"), 60)
        repo("pricing-study").tap()
        tap("create-project")
        try await eventually("it says it is creating", 4) { self.el("create-project").label == "Creating" }
        // A button just tapped is still springing back to its size.
        try await eventually("Create is where it was", 4) { self.el("create-project").frame == at }
        picture("NewProjectCreating")
        see(el("new-chat-name"), 60)
    }

    /// The sheet and the new chat at the largest Text size, for the design review.
    func testLargestText() async throws {
        try XCTSkipIf(wide || ProcessInfo.processInfo.environment["E2E_SHOTS"] != "1")
        try await broker.onboarded()
        _ = try await broker.project("Billing web")
        try await broker.repository("pricing-study")
        try await broker.machine("linux-01", repos: ["acme/pricing-study", "acme/billing-web"])
        try await launch(textSize: 4)
        openSheet()
        see(el("project-name"))
        // At this size the last row is under the list's own fold: drag from inside the part of the list that shows.
        let list = el("coordinator-row").coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 1)).withOffset(CGVector(dx: 0, dy: 140))
        for _ in 0..<4 where !el("make-repository").isHittable {
            list.press(forDuration: 0.05, thenDragTo: list.withOffset(CGVector(dx: 0, dy: -220)))
        }
        tap("make-repository")
        XCTAssertTrue(el("make-repository").isSelected)
        XCTAssertEqual(el("mochi-row").value as? String, el("mascot-fill-2").value as? String)
        picture("NewProjectLarge")
        // Not the name of the repository there already: the App would be asked to make it again.
        type("project-name", "Pricing notes")
        picture("NewProjectLargeTyped")
        el("project-name").typeText("\n")
        see(el("new-chat-name"))
        picture("NewChatLarge")
    }
}

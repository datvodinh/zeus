import XCTest

// The scenarios are JSON kept on one line a rule, as in Stack.swift.
// swiftlint:disable line_length

/// Artifacts (docs/product/artifacts.md): a thread's doc and page open from the coordinator's cards and from the
/// project's files, which mark the one not opened yet. The page's script runs in a web view of its own with no cookie,
/// and a link to another page of its host goes nowhere. Your edit of a doc is its next version.
final class ArtifactsTests: AppCase {
    override func setUp() async throws {
        try await super.setUp()
        ArtifactScenarios.readPagesInTheRunner(true)
    }

    override func tearDown() async throws {
        ArtifactScenarios.readPagesInTheRunner(false)
        try await super.tearDown()
    }

    func testADocAndAPageAThreadPublished() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        try await seed(["start: plan", "start: board"])
        see(card("Release board"), 60)
        card("Q4 plan").tap()
        see(el("artifact-doc"))
        see(said("Ship on Friday."))
        leave()
        see(el("chat-feed"))

        openOverview("files")
        see(made("Open Q4 plan"))
        let board = made("Open Release board, updated")
        see(board)
        board.tap()
        tap("artifact-more")
        tap("artifact-sandbox")
        see(el("artifact-about"))
        see(text("No internet"))
        leave()
        gone(el("artifact-about"))
        leave()
        let opened = made("Open Release board")
        see(opened)
        XCTAssertFalse(made("Open Release board, updated").exists, "the board was opened")

        // Reading and tapping inside the page come last: on the CI simulator the app soon stops taking taps after them.
        opened.tap()
        see(el("artifact-viewer"))
        let page = app.webViews.firstMatch
        see(page.staticTexts["42"], 60)
        see(page.staticTexts["no cookie"])
        let away = page.links["Elsewhere"]
        see(away)
        away.tap()
        try await Task.sleep(for: .seconds(3))
        XCTAssertTrue(page.staticTexts["42"].waitForExistence(timeout: 60), "the page left its own files: \(screen())")
    }

    /// The desk: a card opens the page beside the chat, where its script runs; Full Screen gives it the whole window.
    /// Escape is not pressed: on GitHub's iPad simulator a key pressed outside a text field never reaches the app.
    func testOnTheDeskACardOpensThePageBesideTheChatAndFullScreen() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        landscape()
        try await seed(["start: board"])
        let board = card("Release board")
        see(board, 60)
        board.tap()
        see(el("pane"))
        see(app.webViews.firstMatch, 60)
        XCTAssertTrue(el("composer").isHittable, "the chat stays beside the page")

        tap("artifact-window")
        see(el("page-close"))
        let window = app.windows.firstMatch.frame.width
        try await eventually("the page fills the window") { self.widestPage() > window * 0.9 }
        tap("page-close")
        gone(el("page-close"))
        XCTAssertLessThan(widestPage(), window * 0.6, "the page went back beside the chat")
        XCTAssertTrue(projectRow("Billing web").isHittable)
        // Reading inside the page comes last: on the CI simulator the app soon stops taking taps after it.
        see(app.webViews.firstMatch.staticTexts["42"], 60)
    }

    /// Your edit of a doc is its next version: Edit opens its file, Save as v2 makes it, and the page moves to it.
    func testYourEditOfADocIsItsNextVersion() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        try await seed(["start: plan"])
        see(card("Q4 plan"), 60)
        card("Q4 plan").tap()
        see(said("Ship on Friday."))

        tap("artifact-more")
        tap("artifact-edit-open")
        see(el("artifact-edit"))
        let box = el("artifact-edit-text")
        try await eventually("the file is in the editor") { (box.value as? String ?? "").contains("Ship on Friday.") }
        XCTAssertEqual(el("artifact-edit-save").label, "Save as v2")
        XCTAssertFalse(el("artifact-edit-save").isEnabled, "Save waits for a change")
        type("artifact-edit-text", " Then rest.")
        tap("artifact-edit-save")
        gone(el("artifact-edit"))
        see(said("Then rest."))
        XCTAssertFalse(el("artifact-updated").exists, "the page moved to your version itself")
    }

    private func card(_ title: String) -> XCUIElement {
        all("artifact-card").matching(NSPredicate(format: "label CONTAINS %@", title)).firstMatch
    }

    private func made(_ label: String) -> XCUIElement {
        all("artifact-open").matching(NSPredicate(format: "label == %@", label)).firstMatch
    }

    /// The widest page on screen: the pane's, or the one filling the window over it.
    private func widestPage() -> CGFloat {
        (0..<app.webViews.count).map { app.webViews.element(boundBy: $0).frame.width }.max() ?? 0
    }

    /// Billing web's chat, open; the threads of these messages have each published and ended their turn.
    private func seed(_ starts: [String]) async throws {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        for start in starts {
            try await broker.chat(p, start)
            _ = try await ArtifactScenarios.ended(broker, p, start, test: self)
        }
        try await launch()
        openChat("Billing web")
    }
}

@MainActor
enum ArtifactScenarios {
    /// Has the test runner evaluate every query, as WebDriverAgent does: evaluated in the app on iOS 27, the first query
    /// to reach into a page's web view after its text came up stalled for 30 s and failed the test.
    static func readPagesInTheRunner(_ on: Bool) {
        if on {
            UserDefaults.standard.set(true, forKey: "XCTDisableRemoteQueryEvaluation")
        } else {
            UserDefaults.standard.removeObject(forKey: "XCTDisableRemoteQueryEvaluation")
        }
    }

    /// Waits until the thread a "start: …" message started has ended its turn; returns its id.
    static func ended(_ broker: Broker, _ project: String, _ title: String, test: AppCase) async throws -> String {
        var id = ""
        try await test.eventually("\(title) ends its turn", 120) {
            let ts = ((try await broker.do(["threadList": ["project": project]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
            let t = ts.first { $0["title"] as? String == title }
            id = t?["id"] as? String ?? ""
            return t != nil && !(t?["active"] as? Bool ?? false) && !(t?["latest"] as? String ?? "").isEmpty
        }
        return id
    }

    /// Starts a thread for "start: …", then posts each artifact the thread published on a card.
    static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start: "],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
         {"match":["thread.idle","Published the plan"],"steps":[{"mcp":"post_message","args":{"text":"The plan is up.","artifacts":["q4-plan"]}}]},
         {"match":["thread.idle","Published the board"],"steps":[{"mcp":"post_message","args":{"text":"The board is up.","artifacts":["board"]}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    /// "start: plan" publishes a doc; "start: board" a page whose script writes 42, tries the cookie and links away.
    static let worker = #"""
        {"rules":[
         {"match":["start: plan"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '%s\\n' '# Q4 plan\n\nShip on Friday.' > artifacts/q4-plan/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","title":"Q4 plan"}},{"text":"Published the plan."}]},
         {"match":["start: board"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/board && printf '%s\\n' '<!doctype html><meta name=viewport content=\"width=device-width\"><title>Board</title><p id=n>0</p><p id=c>?</p><p><a href=\"/c/other/\">Elsewhere</a></p><script src=app.js></script>' > artifacts/board/index.html && printf '%s\\n' 'document.getElementById(\"n\").textContent = 42;\ntry { document.cookie; document.getElementById(\"c\").textContent = \"cookie\"; }\ncatch { document.getElementById(\"c\").textContent = \"no cookie\"; }' > artifacts/board/app.js","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/board","kind":"html","title":"Release board"}},{"text":"Published the board."}]}
        ]}
        """#
}

// swiftlint:enable line_length

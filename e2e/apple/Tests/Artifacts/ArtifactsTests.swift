import XCTest

// The scenarios are JSON kept on one line a rule, as in Stack.swift.
// swiftlint:disable line_length

/// Artifacts on iPhone (docs/product/artifacts.md): a thread's doc and page open from the coordinator's cards, the
/// Overview's row and chips, and See all, which marks the one not opened yet. The page's script runs in a web view of
/// its own with no cookie, and a link to another page of its host goes nowhere. Your edit of a doc is its next version.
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
        try await seed(ArtifactScenarios.worker)
        try await launch()
        openChat("Billing web")

        let plan = card("Q4 plan")
        see(plan, 60)
        XCTAssertTrue(plan.label.contains("Doc"), plan.label)
        see(card("Release board"), 60)
        plan.tap()
        see(el("artifact-doc"))
        see(text("Ship on Friday."))
        XCTAssertEqual(el("artifact-title").label, "Q4 plan")
        XCTAssertEqual(el("artifact-version").label, "v1")
        XCTAssertTrue(el("artifact-thread").label.contains("start: plan"), el("artifact-thread").label)
        XCTAssertFalse(el("artifact-sandbox").exists, "a doc has no sandbox line")
        tap("thread-back")
        see(el("composer"))

        openOverview()
        let fold = el("artifacts-fold")
        see(fold)
        XCTAssertTrue(fold.label.contains("Artifacts") && fold.label.contains("2"), fold.label)
        see(all("artifact-chip").matching(NSPredicate(format: "label == %@", "Q4 plan")).firstMatch)
        see(all("artifact-chip").matching(NSPredicate(format: "label == %@", "Release board")).firstMatch)

        tap("artifacts-all")
        see(el("artifacts-screen"))
        see(preview("Open Q4 plan"))
        let board = preview("Open Release board, updated")
        see(board)
        board.tap()

        tap("artifact-sandbox")
        see(el("artifact-about"))
        see(text("No internet"))
        ArtifactScenarios.closeAbout(app)
        gone(el("artifact-about"))
        tap("thread-back")
        let opened = preview("Open Release board")
        see(opened)
        XCTAssertFalse(preview("Open Release board, updated").exists, "the board was opened")

        // Reading and tapping inside the page come last: on the CI simulator the app soon stops taking taps after them.
        opened.tap()
        let page = app.webViews.matching(identifier: "artifact-frame").firstMatch
        see(page.staticTexts["42"], 60)
        see(page.staticTexts["no cookie"])
        let away = page.links["Elsewhere"]
        see(away)
        away.tap()
        try await Task.sleep(for: .seconds(3))
        XCTAssertTrue(page.staticTexts["42"].waitForExistence(timeout: 60), "the page left its own files: \(screen())")
    }

    /// A thread that published five docs: its row shows the chips that fit, then "+N", and the Overview stays as wide
    /// as the screen, so See all is on it.
    func testAThreadWithManyArtifactsKeepsTheOverviewOnScreen() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        try await broker.chat(p, "start: notes")
        _ = try await ArtifactScenarios.ended(broker, p, "start: notes", test: self)
        try await launch()
        openChat("Billing web")

        openOverview()
        let fold = el("artifacts-fold")
        see(fold, 60)
        XCTAssertTrue(fold.label.contains("5"), fold.label)
        see(el("overview-more-chips"))
        let seeAll = el("artifacts-all")
        see(seeAll)
        XCTAssertTrue(seeAll.isHittable, "See all is off the screen: \(screen())")
        XCTAssertLessThanOrEqual(seeAll.frame.maxX, app.windows.firstMatch.frame.maxX)
        seeAll.tap()
        see(el("artifacts-screen"))
    }

    /// The desk: a card opens the page in the pane beside the chat, and its script runs there. Its name puts it first
    /// of this class's desk tests, so it is the one that takes the iPad simulator's slow first launch.
    func testOnTheDeskACardOpensThePageInThePane() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()
        XCTAssertTrue(el("composer").isHittable, "the chat stays beside the pane")
        // Reading inside the page comes last: on the CI simulator the app soon stops taking taps after it.
        see(app.webViews.matching(identifier: "artifact-frame").firstMatch.staticTexts["42"], 60)
    }

    /// The desk: the page fills the window over the sidebar and the chat, and goes back to the pane by its button.
    /// Escape is not pressed: on GitHub's iPad simulator a key pressed outside a text field never reaches the app.
    func testOnTheDeskAPageFillsTheWindow() async throws {
        try XCTSkipUnless(wide)
        executionTimeAllowance = 300
        try await openBoard()

        // What the filled page covers stays in the tree the runner reads, so the page's width says it fills the window.
        tap("artifact-fill")
        let back = button("Back to the Pane")
        see(back)
        let window = app.windows.firstMatch.frame.width
        try await eventually("the page fills the window") { self.widestPage() > window * 0.9 }
        back.tap()
        gone(back)
        XCTAssertLessThan(widestPage(), window * 0.6, "the page went back to the pane")
        XCTAssertTrue(el("side-inbox").isHittable)
        XCTAssertTrue(el("pane").exists)
    }

    /// Billing web's board, opened from its card into the pane beside the chat.
    private func openBoard() async throws {
        #if os(iOS)
            XCUIDevice.shared.orientation = .landscapeLeft
        #endif
        try await seed(ArtifactScenarios.worker, plan: false)
        try await launch()
        openChat("Billing web")
        let board = card("Release board")
        see(board, 60)
        board.tap()
        see(el("pane"))
        see(el("artifact-frame"))
        XCTAssertTrue(el("side-inbox").isHittable)
    }

    private func card(_ title: String) -> XCUIElement {
        all("artifact-card").matching(NSPredicate(format: "label CONTAINS %@", title)).firstMatch
    }

    /// The widest page on screen: the pane's, or the one filling the window over it.
    private func widestPage() -> CGFloat {
        let pages = app.webViews.matching(identifier: "artifact-frame")
        return (0..<pages.count).map { pages.element(boundBy: $0).frame.width }.max() ?? 0
    }

    /// Your edit of a doc is its next version: Edit opens its file, Save as v2 makes it, and the viewer moves to it.
    func testYourEditOfADocIsItsNextVersion() async throws {
        try XCTSkipIf(wide)
        executionTimeAllowance = 300
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.worker)
        try await broker.chat(p, "start: plan")
        _ = try await ArtifactScenarios.ended(broker, p, "start: plan", test: self)
        try await launch()
        openChat("Billing web")
        let plan = card("Q4 plan")
        see(plan, 60)
        plan.tap()
        see(text("Ship on Friday."))

        tap("artifact-edit-open")
        see(el("artifact-edit"))
        let box = el("artifact-edit-text")
        try await eventually("the file is in the editor") { (box.value as? String ?? "").contains("Ship on Friday.") }
        XCTAssertFalse(el("artifact-edit-save").isEnabled, "Save waits for a change")
        type("artifact-edit-text", " Then rest.")
        tap("artifact-edit-save")
        gone(el("artifact-edit"))
        try await eventually("the viewer moves to v2") { el("artifact-version").label == "v2" }
        see(text("Then rest."))
        XCTAssertFalse(el("artifact-updated").exists, "the viewer moved to your version itself")
    }

    private func preview(_ label: String) -> XCUIElement {
        all("artifact-preview").matching(NSPredicate(format: "label == %@", label)).firstMatch
    }

    /// Billing web, whose plan thread and then board thread have each published and ended their turn.
    private func seed(_ worker: String, plan: Bool = true) async throws {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: worker)
        for start in plan ? ["start: plan", "start: board"] : ["start: board"] {
            try await broker.chat(p, start)
            _ = try await ArtifactScenarios.ended(broker, p, start, test: self)
        }
    }
}

/// The artifacts' design boards, iPhone and iPad (P… and D…): the cards in the chat, the Overview's row, See all, a
/// doc and its newer version waiting, a page and what its sandbox keeps, then the same in light. On the iPad the page
/// also fills the window.
final class ArtifactsShotsTests: ShotCase {
    override func setUp() async throws {
        try await super.setUp()
        ArtifactScenarios.readPagesInTheRunner(true)
    }

    override func tearDown() async throws {
        ArtifactScenarios.readPagesInTheRunner(false)
        try await super.tearDown()
    }

    func testArtifactsBoards() async throws {
        try XCTSkipUnless(shots)
        landscape()
        let p = try await broker.project("Billing web")
        try await broker.coordinator(ArtifactScenarios.coordinator)
        try await broker.machine("linux-01", scenario: ArtifactScenarios.boards)
        var plan = ""
        for start in ["start: plan", "start: board"] {
            try await broker.chat(p, start)
            let id = try await ArtifactScenarios.ended(broker, p, start, test: self)
            if start == "start: plan" { plan = id }
        }
        try await launch()
        openChat("Billing web")
        see(all("artifact-card").element(boundBy: 1), 60)
        hideKeyboard()
        shot("ArtifactsInChat")

        overview()
        see(el("artifacts-row"))
        shot("ArtifactsOverview")
        tap("artifacts-all")
        see(el("artifacts-screen"))
        shot("ArtifactsAll")

        open("Open Q4 plan")
        see(el("artifact-doc"))
        _ = try await broker.do(["threadSend": ["thread": plan, "text": "revise: move the dates"]])
        see(el("artifact-updated"), 120)
        shot("ArtifactUpdated")
        tap("artifact-updated")
        see(text("Dec 17"))
        shot("ArtifactDoc")
        tap("thread-back")

        open("Open Release board")
        see(app.webViews.matching(identifier: "artifact-frame").firstMatch.staticTexts["2 of 4 done"], 60)
        shot("ArtifactPage")
        tap("artifact-sandbox")
        see(el("artifact-about"))
        shot("ArtifactAbout")
        ArtifactScenarios.closeAbout(app)
        gone(el("artifact-about"))
        if wide {
            tap("artifact-fill")
            see(button("Back to the Pane"))
            shot("ArtifactFilled")
        }

        app.terminate()
        try await launch(appearance: "light")
        openChat("Billing web")
        overview()
        see(el("artifacts-row"))
        shot("ArtifactsOverviewLight")
        tap("artifacts-all")
        open("Open Release board")
        see(app.webViews.matching(identifier: "artifact-frame").firstMatch.staticTexts["2 of 4 done"], 60)
        shot("ArtifactPageLight")
        tap("thread-back")
        open("Open Q4 plan")
        see(el("artifact-doc"))
        shot("ArtifactDocLight")
    }

    /// The Overview: pushed from the chat on iPhone, the pane beside it on the iPad.
    private func overview() {
        if wide {
            if !el("overview").exists { tap("open-threads") }
            see(el("overview"))
        } else {
            openOverview()
        }
    }

    private func open(_ label: String) {
        let p = all("artifact-preview").matching(NSPredicate(format: "label BEGINSWITH %@", label)).firstMatch
        see(p)
        p.tap()
        see(el("artifact-viewer"))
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

    /// Drags a page's About sheet down from its first row. A swipe of the app starts at the middle of a phone's screen,
    /// right at a half-height sheet's top edge, and the sheet's marker is a dot in its corner: neither reliably closes it.
    static func closeAbout(_ app: XCUIApplication) {
        let row = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", "No internet")).firstMatch
        row.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            .press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.98)))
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

    /// "start: plan" publishes a doc; "start: board" a page whose script writes 42, tries the cookie and links away;
    /// "start: notes" five docs.
    static let worker = #"""
        {"rules":[
         {"match":["start: notes"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/release-notes && printf '%s\\n' '# Release notes' > artifacts/release-notes/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/release-notes","kind":"doc","title":"Release notes"}},{"tool":"Bash","input":{"command":"mkdir -p artifacts/risks && printf '%s\\n' '# Risks' > artifacts/risks/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/risks","kind":"doc","title":"Risks"}},{"tool":"Bash","input":{"command":"mkdir -p artifacts/dates && printf '%s\\n' '# Dates' > artifacts/dates/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/dates","kind":"doc","title":"Dates"}},{"tool":"Bash","input":{"command":"mkdir -p artifacts/budget && printf '%s\\n' '# Budget' > artifacts/budget/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/budget","kind":"doc","title":"Budget"}},{"tool":"Bash","input":{"command":"mkdir -p artifacts/owners && printf '%s\\n' '# Owners' > artifacts/owners/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/owners","kind":"doc","title":"Owners"}},{"text":"Published the notes."}]},
         {"match":["start: plan"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '%s\\n' '# Q4 plan\n\nShip on Friday.' > artifacts/q4-plan/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","title":"Q4 plan"}},{"text":"Published the plan."}]},
         {"match":["start: board"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/board && printf '%s\\n' '<!doctype html><meta name=viewport content=\"width=device-width\"><title>Board</title><p id=n>0</p><p id=c>?</p><p><a href=\"/c/other/\">Elsewhere</a></p><script src=app.js></script>' > artifacts/board/index.html && printf '%s\\n' 'document.getElementById(\"n\").textContent = 42;\ntry { document.cookie; document.getElementById(\"c\").textContent = \"cookie\"; }\ncatch { document.getElementById(\"c\").textContent = \"no cookie\"; }' > artifacts/board/app.js","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/board","kind":"html","title":"Release board"}},{"text":"Published the board."}]}
        ]}
        """#

    /// The pictures' plan and board, and "revise", which publishes the plan's second version.
    static let boards = #"""
        {"rules":[
         {"match":["revise"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '%s\\n' '# Q4 plan\n\nShip the billing fixes before the holiday freeze, then move EU customers to an account of their own.\n\n## Goals\n\n- Refund the three October invoices\n- Reissue them in EUR\n- Check the currency on every new invoice\n\n## Dates\n\n| Step | Team | Date |\n| --- | --- | --- |\n| Refunds | Billing | Dec 17 |\n| Reissue | Billing | Dec 18 |\n| Currency check | Platform | Dec 19 |\n\n> The freeze starts on Dec 23. Anything not merged by then waits for January.' > artifacts/q4-plan/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","artifact":"q4-plan","base":1,"note":"Moved the dates earlier"}},{"text":"Moved the dates."}]},
         {"match":["start: plan"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/q4-plan && printf '%s\\n' '# Q4 plan\n\nShip the billing fixes before the holiday freeze, then move EU customers to an account of their own.\n\n## Goals\n\n- Refund the three October invoices\n- Reissue them in EUR\n- Check the currency on every new invoice\n\n## Dates\n\n| Step | Team | Date |\n| --- | --- | --- |\n| Refunds | Billing | Dec 18 |\n| Reissue | Billing | Dec 19 |\n| Currency check | Platform | Dec 22 |\n\n> The freeze starts on Dec 23. Anything not merged by then waits for January.' > artifacts/q4-plan/index.md","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/q4-plan","kind":"doc","title":"Q4 plan"}},{"text":"Published the plan."}]},
         {"match":["start: board"],"steps":[{"tool":"Bash","input":{"command":"mkdir -p artifacts/board && printf '%s\\n' '<!doctype html><meta name=viewport content=\"width=device-width,initial-scale=1\"><title>Release board</title><style>:root{color-scheme:light dark;--bg:#f5f5f3;--card:#fff;--ink:#1c1c1e;--mute:#6b6b70;--line:#e4e4e0;--ok:#2f7d4f}@media (prefers-color-scheme:dark){:root{--bg:#161618;--card:#222225;--ink:#f2f2f2;--mute:#9a9aa0;--line:#333337;--ok:#5ec48a}}body{margin:0;padding:24px 20px;font:15px/1.4 -apple-system,system-ui,sans-serif;background:var(--bg);color:var(--ink)}h1{font-size:24px;margin:0}.sub{color:var(--mute);margin:4px 0 16px}.bar{height:8px;border-radius:4px;background:var(--line);overflow:hidden;margin-bottom:20px}.bar i{display:block;height:100%;width:0;background:var(--ok)}.cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}.col{background:var(--card);border-radius:14px;padding:14px}.col h2{font-size:12px;text-transform:uppercase;letter-spacing:.05em;color:var(--mute);margin:0 0 4px}.card{border:1px solid var(--line);border-radius:10px;padding:10px 12px;margin-top:8px}</style><h1>Release 1.6</h1><p class=sub id=n>Loading</p><div class=bar><i id=b></i></div><div class=cols><div class=col><h2>To do</h2><div class=card>Currency check</div></div><div class=col><h2>Doing</h2><div class=card>Reissue in EUR</div></div><div class=col><h2>Done</h2><div class=card>Refunds</div><div class=card>Totals fixed</div></div></div><script src=app.js></script>' > artifacts/board/index.html && printf '%s\\n' 'var done = 2, all = 4;\ndocument.getElementById(\"n\").textContent = done + \" of \" + all + \" done\";\ndocument.getElementById(\"b\").style.width = (100 * done / all) + \"%\";' > artifacts/board/app.js","description":"Draft"}},{"mcp":"artifact_publish","args":{"path":"artifacts/board","kind":"html","title":"Release board"}},{"text":"Published the board."}]}
        ]}
        """#
}

// swiftlint:enable line_length

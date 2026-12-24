import XCTest

/// Git in the chat (contract 21) on iPhone, against a stand-in GitHub.
final class GitTests: AppCase {
    override var codeHost: Bool { true }

    private func link(_ id: String) -> XCUIElement { app.links.matching(identifier: id).firstMatch }

    private func openProject() async throws {
        try XCTSkipIf(wide)
        try await broker.gitProject()
        try await launch()
        openChat("Billing web")
    }

    func testPullRequestChecksLinesAndMerge() async throws {
        try await openProject()
        send("start: fix the rounding")
        openThread(threadLink())
        let pull = el("pull-row")
        see(pull, 90)
        XCTAssertTrue(pull.label.contains("#1, open"), pull.label)
        XCTAssertFalse(el("changes-chip").exists, "the pull request stands for the work")
        XCTAssertFalse(el("output-chip").exists)

        // A check fails: the page says which by itself, and cannot merge.
        try await broker.pull(
            "acme/web#1",
            GitScenarios.refund(["runs": [GitScenarios.check("lint", "success"), GitScenarios.check("e2e", "failure", "2 tests failed")]]))
        pull.tap()
        try await eventually("one check failed") { self.el("checks-row").exists && self.el("checks-row").label == "1 check failed" }
        XCTAssertEqual(el("change-title").label, "Refund in the invoice currency")
        see(text("2 tests failed"))
        XCTAssertFalse(el("merge").isEnabled)

        // It passes.
        try await broker.pull("acme/web#1", GitScenarios.refund())
        try await eventually("both checks passed") { self.el("checks-row").label == "2 checks passed" }
        XCTAssertTrue(el("merge").isEnabled)
        XCTAssertEqual(el("change-counts").label, "3 files +8 \u{2212}5")
        let first = el("file-head")
        XCTAssertTrue(first.label.contains("refunds.ts") && first.label.contains("+7 \u{2212}4"), first.label)

        // Hold lines and ask the thread about them.
        hold(from: "total += l.amount * l.rate", to: "total = round(total, invoice.currency)")
        tap("ask-thread")
        see(el("composer"))
        XCTAssertEqual(el("quote-chip").label, "refunds.ts lines 47\u{2013}49")
        type("composer", "Why not round each line?")
        tap("send")
        see(text("Each line would lose a cent."), 60)
        gone(el("quote-drop"))
        XCTAssertEqual(el("quote-chip").label, "refunds.ts lines 47\u{2013}49", "the message keeps the lines it is about")
        keyboardAway()

        // Merge waits a moment, as an answer does: its button is Undo until it goes.
        pull.tap()
        tap("merge")
        try await eventually("Merge waits for Undo") { self.el("merge").label == "Undo" }
        tap("merge")
        try await eventually("Undo took it back") { self.el("merge").label == "Merge" }
        tap("merge")
        try await eventually("merged; the page says \(el("change-state").label)", 40) { self.el("change-state").label.contains("Merged just now") }
        gone(el("merge"))
        leave()
        try await eventually("the thread's row says merged") { pull.label.contains("#1, merged") }
    }

    func testPullRequestsInASentence() async throws {
        try await broker.pull("acme/web#142", GitScenarios.refund())
        try await broker.pull("acme/web#139", GitScenarios.refund(["merged": true, "sha": "s139"]))
        try await broker.pull("acme/web#143", GitScenarios.refund(["draft": true, "sha": "s143"]))
        try await broker.pull("acme/web#137", GitScenarios.refund(["closed": true, "sha": "s137"]))
        try await openProject()
        send("what is open")
        for n in [142, 139, 143, 137] { see(link("pr:acme/web#\(n)"), 60) }
        see(link("https://github.com/acme/web/commit/a1b2c3d4e5"))

        // A pull request no thread opened: nobody to ask, only Copy; a draft cannot be merged.
        // Asked for alone, and tapped on its number at the start of the line.
        send("which draft")
        see(said("is the one"), 60)
        said("is the one").coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 26, dy: 12)).tap()
        try await eventually("the draft's page") { self.el("change-state").exists && self.el("change-state").label.hasPrefix("#143 into main. A draft") }
        XCTAssertFalse(el("merge").isEnabled)
        hold(from: "let total = 0", to: "let total = 0")
        see(el("copy-lines"))
        XCTAssertFalse(el("ask-thread").exists)
        tap("copy-lines")
        gone(el("copy-lines"))

        // The title lists the files and goes to one.
        app.buttons.matching(NSPredicate(format: "label ENDSWITH %@", "3 files")).firstMatch.tap()
        let logo = all("change-file").matching(NSPredicate(format: "label CONTAINS %@", "logo.png")).firstMatch
        see(logo)
        logo.tap()
        see(text("Binary file"))
    }

    func testWorkBeforeItIsAPullRequest() async throws {
        try await openProject()
        send("start: draft the fix")
        openThread(threadLink())
        let chip = el("changes-chip")
        see(chip, 90)
        XCTAssertTrue(chip.label.contains("What changed") && chip.label.contains("2 files") && chip.label.contains("+3"), chip.label)
        XCTAssertFalse(el("pull-row").exists)
        chip.tap()
        let state = el("change-state")
        see(state)
        XCTAssertTrue(state.label.contains("not pushed yet"), state.label)
        see(text("export const fee = 1;"))
        XCTAssertEqual(all("file-head").count, 2)
        XCTAssertFalse(el("merge").exists)
        leave()
        see(chip)

        try await broker.turnOff("linux-01")
        try await eventually("the machine is off", 60) {
            chip.tap()
            let off = state.waitForExistence(timeout: 5) && state.label.hasPrefix("linux-01 is offline. As of")
            if !off {
                self.leave()
                self.see(chip)
            }
            return off
        }
        XCTAssertEqual(all("file-head").count, 2, "what it kept is still there")
    }

    /// Holds a diff's lines: a long press on one, dragged to another. Near their start: a long line runs off the screen.
    private func hold(from: String, to: String) {
        func at(_ words: String) -> XCUICoordinate? {
            let line = all("diff-line").matching(NSPredicate(format: "label CONTAINS %@", words)).allElementsBoundByIndex.last ?? el("diff-line")
            return see(line) ? line.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.5)).withOffset(CGVector(dx: 90, dy: 0)) : nil
        }
        guard let start = at(from), let end = at(to) else { return }
        start.press(forDuration: 0.9, thenDragTo: end)
    }
}

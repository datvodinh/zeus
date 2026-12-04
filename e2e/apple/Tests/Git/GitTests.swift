import XCTest

/// Git in the chat (contract 21, design system 55) on iPhone, against a stand-in GitHub.
final class GitTests: ShotCase {
    override var codeHost: Bool { true }

    private func picture(_ board: String) { if shots { shot(board) } }

    private func link(_ id: String) -> XCUIElement { app.links.matching(identifier: id).firstMatch }

    /// Starts a thread from the chat and opens its page.
    private func startThread(_ message: String) {
        openChat("Billing web")
        send(message)
        let chip = el("thread-chip")
        see(chip, 60)
        hideKeyboard()
        chip.tap()
        see(el("thread-feed"))
    }

    func testPullRequestChecksLinesAndMerge() async throws {
        try XCTSkipIf(wide)
        try await broker.gitProject()
        try await launch()
        startThread("start: fix the rounding")
        let pull = el("pull-chip")
        see(pull, 90)
        XCTAssertTrue(pull.label.contains("#1"), pull.label)
        see(el("changes-chip"), 60)
        XCTAssertEqual(el("changes-chip").label, "2 files +3 \u{2212}0")
        XCTAssertFalse(el("output-chip").exists)

        // A check fails: the page says which by itself, and cannot merge.
        try await broker.pull(
            "acme/web#1",
            GitScenarios.refund(["runs": [GitScenarios.check("lint", "success"), GitScenarios.check("e2e", "failure", "2 tests failed")]]))
        picture("gthread")
        pull.tap()
        see(text("Refund in the invoice currency"))
        see(el("checks-row"))
        try await eventually("one check failed") { self.el("checks-row").label.contains("1 failed") }
        see(text("2 tests failed"))
        XCTAssertEqual(el("change-branch").label, "fix-rounding into main")
        XCTAssertFalse(el("merge").isEnabled)
        picture("gprfail")

        // It passes.
        try await broker.pull("acme/web#1", GitScenarios.refund())
        try await eventually("both checks passed") { self.el("checks-row").label.contains("2 passed") }
        XCTAssertTrue(el("merge").isEnabled)
        XCTAssertEqual(all("changed-file").count, 3)
        let logo = all("changed-file").matching(NSPredicate(format: "label CONTAINS %@", "logo.png")).firstMatch
        XCTAssertFalse(logo.label.contains("+"), logo.label)
        XCTAssertTrue(el("change-counts").label.contains("+8 \u{2212}5"), el("change-counts").label)
        picture("gpr")

        // One file a page; hold lines and ask the thread about them.
        all("changed-file").firstMatch.tap()
        see(el("diff-page"))
        XCTAssertEqual(el("file-step").label, "1/3")
        picture("gdiff")
        hold(from: "total += l.amount * l.rate", to: "total = round(total, invoice.currency)")
        see(el("ask-thread"))
        picture("ghold")
        el("ask-thread").tap()
        see(el("composer"))
        XCTAssertEqual(el("quote-chip").label, "refunds.ts 47\u{2013}49")
        type("composer", "Why not round each line?")
        picture("gasked")
        tap("send")
        see(text("Each line would lose a cent."), 60)
        gone(el("quote-drop"))
        XCTAssertEqual(el("quote-chip").label, "refunds.ts 47\u{2013}49")
        hideKeyboard()
        picture("gsent")

        // Merge asks once; a tap outside backs out.
        el("pull-chip").tap()
        tap("merge")
        see(el("merge-confirm"))
        picture("gconfirm")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
        gone(el("merge-confirm"))
        tap("merge")
        tap("merge-confirm")
        try await eventually("merged") { self.el("change-state").label == "Merged" }
        gone(el("merge"))
        picture("gmerged")
        // Back on the thread, the chip says so too.
        el("thread-back").exists ? el("thread-back").tap() : app.navigationBars.buttons.firstMatch.tap()
        see(el("pull-chip"))
        try await eventually("the chip is merged") { self.el("pull-chip").label.contains("Merged") }
    }

    func testChipsInTheSentence() async throws {
        try XCTSkipIf(wide)
        try await broker.gitProject()
        try await broker.pull("acme/web#142", GitScenarios.refund())
        try await broker.pull("acme/web#139", GitScenarios.refund(["merged": true, "sha": "s139"]))
        try await broker.pull("acme/web#143", GitScenarios.refund(["draft": true, "sha": "s143"]))
        try await broker.pull("acme/web#137", GitScenarios.refund(["closed": true, "sha": "s137"]))
        try await launch()
        openChat("Billing web")
        send("what is open")
        see(link("pr:acme/web#142"), 60)
        for n in [139, 143, 137] { see(link("pr:acme/web#\(n)")) }
        see(link("https://github.com/acme/web/commit/a1b2c3d4e5"))
        hideKeyboard()
        picture("gchat")

        // The chip follows the code host.
        try await broker.pull("acme/web#142", GitScenarios.refund(["merged": true]))
        try await Task.sleep(for: .seconds(3))
        picture("gchatm")

        // A pull request no thread opened: nobody to ask, only Copy; a draft cannot be merged.
        // Asked for alone, and tapped where it is drawn: a link's accessibility frame counts the mark's label before it.
        send("which draft")
        see(text("is the one"), 60)
        hideKeyboard()
        text("is the one").coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 45, dy: 13)).tap()
        try await eventually("the draft's page") { self.el("change-state").exists && self.el("change-state").label == "Draft" }
        XCTAssertFalse(el("merge").isEnabled)
        XCTAssertFalse(el("change-thread").exists)
        see(el("changed-file"))
        all("changed-file").firstMatch.tap()
        see(el("diff-page"))
        hold(from: "let total = 0", to: "let total = 0")
        see(el("copy-lines"))
        XCTAssertFalse(el("ask-thread").exists)
        el("copy-lines").tap()
        gone(el("copy-lines"))
        tap("file-next")
        see(text("digits('USD')"))
        XCTAssertEqual(el("file-step").label, "2/3")
        tap("file-next")
        see(text("Binary file"))
        XCTAssertFalse(el("file-next").isEnabled)
        tap("file-prev")
        see(text("digits('USD')"))
    }

    func testWorkBeforeItIsAPullRequest() async throws {
        try XCTSkipIf(wide)
        try await broker.gitProject()
        try await launch()
        startThread("start: draft the fix")
        let chip = el("changes-chip")
        see(chip, 90)
        XCTAssertFalse(el("pull-chip").exists)
        chip.tap()
        see(el("change-branch"))
        XCTAssertTrue(el("change-branch").label.contains("not pushed yet"), el("change-branch").label)
        XCTAssertEqual(all("changed-file").count, 2)
        XCTAssertFalse(el("merge").exists)
        picture("gchanges")
        all("changed-file").matching(NSPredicate(format: "label CONTAINS %@", "fee.ts")).firstMatch.tap()
        see(text("export const fee = 1;"))
        app.navigationBars.buttons.firstMatch.tap()
        see(el("change-branch"))
        app.navigationBars.buttons.firstMatch.tap()
        see(chip)

        try await broker.turnOff("linux-01")
        try await eventually("the computer is off", 60) {
            chip.tap()
            let state = self.el("change-state")
            let off = state.waitForExistence(timeout: 5) && state.label.contains("linux-01 is offline")
            if !off {
                self.app.navigationBars.buttons.firstMatch.tap()
                self.see(chip)
            }
            return off
        }
        XCTAssertTrue(el("change-branch").label.contains("as of"), el("change-branch").label)
        XCTAssertEqual(all("changed-file").count, 2)
        picture("gchangesoff")
    }

    /// Holds a diff's lines: a long press on one, dragged to another.
    private func hold(from: String, to: String) {
        func line(_ s: String) -> XCUIElement {
            all("diff-line").matching(NSPredicate(format: "label CONTAINS %@", s)).allElementsBoundByIndex.last ?? el("diff-line")
        }
        see(line(from))
        line(from).press(forDuration: 0.9, thenDragTo: line(to))
    }
}

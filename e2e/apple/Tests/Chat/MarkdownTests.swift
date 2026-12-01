import XCTest

/// Markdown in a chat message (design system 58): a heading, lists, tasks, code, a quote and a table are drawn as
/// blocks, and none of the Markdown's own signs are left on screen. With shots on it takes the pictures in dark and
/// in light.
final class MarkdownTests: ShotCase {
    private static let text =
        "## Refund plan\\nTwo accounts hold refunds. **acct_1Nx** is the main one, and `pay.ts` reads it.\\n"
        + "The second line of the same paragraph stays right under the first.\\n\\n"
        + "1. Move the EU refunds\\n2. Check the totals\\n   - by day\\n   - by currency\\n\\n"
        + "- [x] Export October\\n- [ ] Tell finance\\n\\n"
        + "```ts\\nconst total = refunds.reduce((sum, r) => sum + r.amount, 0);\\n```\\n\\n"
        + "> Refunds older than 90 days need a manual review.\\n\\n"
        + "| Account | Region | Refunds |\\n| --- | :-: | --: |\\n| acct_1Nx | US | 128 |\\n| acct_9Qa | EU | 41 |\\n\\n"
        + "---\\nSee [the Stripe docs](https://stripe.com/docs/refunds) for the rest."

    private static let coordinator =
        #"{"rules":[{"match":["chat.message","plan"],"steps":[{"mcp":"post_message","args":{"text":""#
        + text.replacingOccurrences(of: "\"", with: "\\\"") + #""}}]}]}"#

    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    func testAMessagesMarkdownIsDrawnInBlocks() async throws {
        try await show(appearance: "dark")
        shot("MarkdownDark")
    }

    func testMarkdownInLight() async throws {
        try XCTSkipUnless(shots)
        try await show(appearance: "light")
        shot("MarkdownLight")
    }

    private func show(appearance: String) async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02")
        try await launch(appearance: appearance)
        openChat("Billing web")
        send("plan the refunds")
        see(app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "Refund plan")).firstMatch, 60)
        hideKeyboard()
        // "More" opens a long post; the blocks under the fold are then on the page.
        if el("post-more").waitForExistence(timeout: 3) { el("post-more").tap() }
        see(el("markdown-code"))
        see(el("markdown-list"))
        see(el("markdown-quote"))
        see(el("markdown-table"))
        for word in ["Refund plan", "Move the EU refunds", "by currency", "Tell finance", "Region", "acct_9Qa"] {
            let found = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", word)).firstMatch
            XCTAssertTrue(found.waitForExistence(timeout: 5), "\(word) is not on screen")
        }
        // No sign of the Markdown itself is left.
        for sign in ["##", "**", "```", "| ---", "- [", "> Refunds"] {
            let left = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", sign)).count
            XCTAssertEqual(left, 0, "the sign \(sign) is still on screen")
        }
    }
}

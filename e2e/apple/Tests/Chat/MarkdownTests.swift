import XCTest

/// Markdown in a chat message (design system 58): a heading, lists, tasks, code, a quote and a table are drawn as
/// blocks, and none of the Markdown's own signs are left on screen.
final class MarkdownTests: AppCase {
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

    func testAMessagesMarkdownIsDrawnInBlocks() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await launch()
        openChat("Billing web")
        send("plan the refunds")
        see(said("Refund plan"), 60)
        for block in ["code", "list", "quote", "table"] { see(el("markdown-\(block)")) }
        for word in ["Move the EU refunds", "by currency", "Tell finance", "Region", "acct_9Qa"] {
            XCTAssertTrue(said(word).waitForExistence(timeout: 5), "\(word) is not on screen")
        }
        for sign in ["##", "**", "```", "| ---", "- [", "> Refunds"] {
            XCTAssertFalse(said(sign).exists, "the sign \(sign) is still on screen")
        }
    }
}

import XCTest

#if os(iOS)

/// How smoothly a long chat scrolls on iPhone (docs/performance.md): the app's CPU time, and the scroll hitches,
/// over the same swipes through eighty messages. It runs only when it is asked for by name
/// (`-f only=AppUITests/ScrollSpeedTests`), never in the full suite.
final class ScrollSpeedTests: AppCase {
    // swiftlint:disable line_length
    /// Every message gets a long answer with bold words, a link and a thread tag, so a post is cut at six lines.
    private static let coordinator = #"""
    {"rules":[
     {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"About **{{env.text}}**: the refund batch ran for the three October invoices and two of them went through. The third is held by the bank until Monday, so [the refund thread](thread:th_none) stays open and I will check it again then. The totals are in [the sheet](https://example.com/sheet), and nothing else needs you today."}}]},
     {"match":["New event"],"steps":[{"sleep_ms":1}]}
    ]}
    """#
    // swiftlint:enable line_length

    /// A reply of eight hundred words that streams for about eighty seconds, three words at a time.
    private static var streaming: String {
        let words = Array(repeating: "the refund batch ran for the three October invoices and two went through", count: 62).joined(separator: " ")
        return #"""
        {"rules":[
         {"match":["chat.message","Tell me"],"steps":[{"text":"\#(words)","chunk_ms":300}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#
    }

    /// What the app spends while a reply streams and nothing else happens: four seconds of it, three times over.
    func testAStreamingReplyCPU() async throws {
        try XCTSkipUnless(ProcessInfo.processInfo.environment["E2E_SPEED"] == "1")
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.streaming)
        try await launch()
        openChat("Billing web")
        send("Tell me everything")
        see(text("the refund batch"), 60)
        let began = Date()
        let opts = XCTMeasureOptions()
        opts.iterationCount = 3
        measure(metrics: [XCTCPUMetric(application: app)], options: opts) { Thread.sleep(forTimeInterval: 4) }
        // The reply streams for about eighty seconds: the repeats must all have ended inside it.
        XCTAssertLessThan(Date().timeIntervalSince(began), 70, "the reply may have finished before the measuring did")
    }

    func testScrollingALongChatCPU() async throws {
        let feed = try await longChat()
        let opts = XCTMeasureOptions()
        opts.iterationCount = 3
        measure(metrics: [XCTCPUMetric(application: app), XCTClockMetric()], options: opts) { swipes(feed) }
    }

    func testScrollingALongChatHitches() async throws {
        let feed = try await longChat()
        let opts = XCTMeasureOptions()
        opts.iterationCount = 3
        measure(metrics: [XCTOSSignpostMetric.scrollingAndDecelerationMetric], options: opts) { swipes(feed) }
    }

    /// Four fast swipes back through the chat, then four to the newest message again.
    private func swipes(_ feed: XCUIElement) {
        for _ in 0..<4 { feed.swipeDown(velocity: .fast) }
        for _ in 0..<4 { feed.swipeUp(velocity: .fast) }
    }

    private func longChat() async throws -> XCUIElement {
        try XCTSkipUnless(ProcessInfo.processInfo.environment["E2E_SPEED"] == "1")
        try XCTSkipIf(wide)
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        for i in 1...40 {
            try await broker.chat(p, "Refund note \(i)")
            try await Task.sleep(for: .milliseconds(300))
        }
        try await launch()
        openChat("Billing web")
        see(text("Refund note 40"), 60)
        let feed = app.scrollViews.firstMatch
        see(feed)
        return feed
    }
}
#endif

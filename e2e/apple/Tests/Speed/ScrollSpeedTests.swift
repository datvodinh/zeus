import XCTest

#if os(iOS)

    /// How smoothly a long chat scrolls on iPhone (docs/engineering/performance.md): the app's CPU time, and the scroll hitches,
    /// over the same swipes through eighty messages, and the CPU time again at the end of a chat of two thousand items. It runs only when it is asked for by name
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

        /// The same swipes at the end of a chat of two thousand items: what a feed costs must not grow with its length.
        func testScrollingAVeryLongChatCPU() async throws {
            let feed = try await longChat(1000, gapMs: 60)
            let opts = XCTMeasureOptions()
            opts.iterationCount = 3
            measure(metrics: [XCTCPUMetric(application: app), XCTClockMetric()], options: opts) { swipes(feed) }
        }

        /// Four fast swipes back through the chat, then four to the newest message again.
        private func swipes(_ feed: XCUIElement) {
            for _ in 0..<4 { feed.swipeDown(velocity: .fast) }
            for _ in 0..<4 { feed.swipeUp(velocity: .fast) }
        }

        private func longChat(_ count: Int = 40, gapMs: Int = 300) async throws -> XCUIElement {
            try XCTSkipUnless(ProcessInfo.processInfo.environment["E2E_SPEED"] == "1")
            try XCTSkipIf(wide)
            let p = try await broker.project("Billing web")
            try await broker.coordinator(Self.coordinator)
            for i in 1...count {
                try await broker.chat(p, "Refund note \(i)")
                try await Task.sleep(for: .milliseconds(gapMs))
            }
            try await Task.sleep(for: .seconds(count > 100 ? 20 : 0))
            try await launch()
            openChat("Billing web")
            see(text("Refund note \(count)"), 120)
            let feed = app.scrollViews.firstMatch
            see(feed)
            return feed
        }
    }
#endif

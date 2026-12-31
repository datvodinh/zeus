import XCTest

// swiftlint:disable line_length - the scripted coordinator is JSON on single lines

/// iPhone: a thread opens from its name in the chat wherever that is when you go for it: pushed up by the words the
/// coordinator is still writing, above the feed, or behind the bar over it (`AppCase.openThread`).
final class ThreadChipTests: AppCase {
    /// Starts the thread first, then writes for about fifteen seconds, so the chip moves up a line at a time.
    static let writer = #"""
        {"rules":[
         {"match":["chat.message","start:"],"steps":[
           {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}},
           {"text":"One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty. One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty. One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty. One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty. One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty. One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.","chunk_ms":400}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    /// A worker that stays at work, so nothing else lands in the chat.
    static let busy = #"{"rules":[{"match":[""],"steps":[{"sleep_ms":240000},{"text":"Okay."}]}]}"#

    private func chip(_ title: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "identifier == 'thread-chip' AND label CONTAINS %@", title)).firstMatch
    }

    /// Drags the feed until the chip's middle is at this height. A drag moves the feed a little less than the finger
    /// (the first points only start it), so each try adds what the last one fell short by.
    private func park(_ chip: XCUIElement, at y: CGFloat) {
        var short: CGFloat = 0
        for _ in 0..<8 where !Stop.on {
            let before = chip.frame.midY
            let want = y - before
            if abs(want) <= 6 { return }
            let drag = want + (want < 0 ? -short : short)
            dragFeed(by: drag)
            short = max(0, min(40, abs(drag) - abs(chip.frame.midY - before)))
        }
    }

    private func backToChat() {
        leave()
        gone(el("thread-capsule"))
        see(el("chat-feed"))
    }

    func testAThreadOpensWhileTheCoordinatorIsStillWriting() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.writer)
        try await broker.machine("linux-02", scenario: Self.busy)
        try await launch()
        openChat("Billing web")
        send("start: stream it")
        let chip = el("thread-chip")
        for _ in 0..<3 {
            openThread(chip)
            backToChat()
        }
    }

    func testAThreadOpensFromAChipAboveTheFeedAndBehindTheBar() async throws {
        try XCTSkipIf(wide)
        let pid = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", scenario: Self.busy)
        try await launch()
        openChat("Billing web")
        let titles = ["alpha", "bravo", "charlie", "delta", "echo", "foxtrot"]
        for t in titles {
            try await broker.chat(pid, "start: \(t) and some more words")
            // On a slow Mac the next message would come before this answer, and less would stand below the first chip.
            see(chip(t), 60)
        }

        // Six threads fill more than the feed: the first chip is above it.
        let first = chip("alpha")
        see(first)
        let top = feedBand().lowerBound
        XCTAssertLessThan(first.frame.maxY, top, "the first chip starts above the feed")
        openThread(first)
        backToChat()

        // Behind the bar XCTest calls a chip hittable, and a tap on its centre reaches the bar.
        park(first, at: top - 12)
        XCTAssertLessThan(first.frame.midY, top, "the chip sits behind the bar")
        XCTAssertGreaterThan(first.frame.maxY, top - 24)
        openThread(first)
        backToChat()

        openThread(chip("foxtrot"))
    }
}

// swiftlint:enable line_length

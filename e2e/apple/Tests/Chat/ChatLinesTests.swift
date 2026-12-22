import XCTest

/// The project chat on the iPhone (design system 62 and 73): the coordinator's answer is one bubble as wide as the
/// column, a thread's report is a "From" line under it, and what the coordinator sent a thread is a "Sent to" line.
/// A tap on a line opens that thread, on that message.
final class ChatLinesTests: AppCase {
    private static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start:"],"steps":[
           {"mcp":"post_message","args":{"text":"On it."}},
           {"mcp":"start_thread","args":{"title":"Fix currency","goal":"start: currency","needs":{"kind":"code"}}},
           {"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":"Please fix the rounding in euros."}}]},
         {"match":["thread.idle"],"steps":[{"mcp":"post_message","args":{"text":"{{env.name}} is done."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    private static let worker = #"""
        {"rules":[{"match":["start:"],"steps":[{"mcp":"message_coordinator","args":{"text":"The rounding is fixed."}},{"text":"Done."}]}]}
        """#

    private func chatWithAReport() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        send("start: report")
        see(text("is done."), 120)
        keyboardAway()
    }

    func testTheCoordinatorAnswersInOneBubbleAsWideAsTheColumn() async throws {
        try XCTSkipIf(wide)
        try await chatWithAReport()
        let answers = all("coordinator-message")
        see(answers.firstMatch)
        let answer = answers.element(boundBy: answers.count - 1)
        XCTAssertGreaterThan(answer.frame.width, app.frame.width - 40, "the bubble spans the column")
        XCTAssertFalse(el("bubble-label").exists, "the coordinator's bubble has no name on it")
        let mine = all("you-message").firstMatch
        XCTAssertLessThanOrEqual(mine.frame.width, 312, "your bubble stops at its own width")
        XCTAssertGreaterThan(mine.frame.maxX, app.frame.width - 24, "and sits on the right")
    }

    func testAThreadsReportIsALineUnderTheAnswerThatOpensTheThreadAtIt() async throws {
        try XCTSkipIf(wide)
        try await chatWithAReport()
        let from = el("from-line")
        see(from)
        XCTAssertEqual(all("from-line").count, 1, "one line for the thread")
        XCTAssertEqual(from.label, "From Fix currency")
        XCTAssertFalse(text("The rounding is fixed.").exists, "the report's words are in the thread, not the chat")
        XCTAssertFalse(el("thread-post").exists, "no card for the report")
        from.tap()
        see(el("thread-feed"), 30)
        let sent = el("relay-sent")
        see(sent, 30)
        XCTAssertTrue(sent.label.contains("The rounding is fixed."), sent.label)
        XCTAssertTrue(sent.isHittable, "the thread opens on that message")
        XCTAssertTrue(text("Sent to the coordinator").exists)
    }

    func testWhatTheCoordinatorSentAThreadIsALineThatOpensItsNote() async throws {
        try XCTSkipIf(wide)
        try await chatWithAReport()
        let sent = el("sent-line")
        see(sent)
        XCTAssertEqual(sent.label, "Sent to Fix currency")
        XCTAssertFalse(el("relay-capsule").exists, "no capsule and no panel")
        XCTAssertFalse(text("Please fix the rounding").exists, "what was sent shows in the thread only")
        sent.tap()
        see(el("coordinator-note"), 30)
        XCTAssertTrue(el("coordinator-note").isHittable)
        XCTAssertEqual(el("bubble-label").label, "Coordinator", "the thread says who told it, under the bubble")
        XCTAssertTrue(text("Please fix the rounding in euros.").exists)
    }
}

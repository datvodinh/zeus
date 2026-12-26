import XCTest

/// The project chat on the iPhone: a thread's report is a card with the thread's name, which opens the thread at it;
/// what the coordinator told a thread is one quiet line that opens its words, and from them the thread.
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

    func testAReportAndWhatAThreadWasToldOpenTheThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Self.coordinator)
        try await broker.machine("linux-02", scenario: Self.worker)
        try await launch()
        openChat("Billing web")
        send("start: report")
        see(said("is done."), 120)

        let told = all("relay-sent").matching(NSPredicate(format: "label BEGINSWITH %@", "Told Fix currency")).firstMatch
        see(told)
        XCTAssertFalse(said("Please fix the rounding").exists, "what was told is folded")
        told.tap()
        see(said("Please fix the rounding in euros."))
        tap("relay-open")
        see(el("thread-feed"), 30)
        let note = el("coordinator-note")
        see(note, 30)
        XCTAssertTrue(said("Please fix the rounding in euros.").isHittable, "the thread opens on that message")
        leave()

        let report = said("The rounding is fixed.")
        see(report)
        let from = el("connector")
        XCTAssertEqual(from.label, "Fix currency", "the report says which thread it is from")
        from.tap()
        see(el("thread-feed"), 30)
        see(all("relay-sent").matching(NSPredicate(format: "label BEGINSWITH %@", "Told the coordinator")).firstMatch, 30)
    }
}

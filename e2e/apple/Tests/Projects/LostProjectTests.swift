import XCTest

/// A project lost with its removed computer (contract 20, D5): the chat says "Its computer was removed", the reason
/// and Archive replace the composer, the Coordinator page names the computer as Removed with no Move To, and Archive
/// takes the project out of the list.
final class LostProjectTests: AppCase {
    func testALostProjectIsReadOnlyAndArchived() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let linux = try await broker.machine("linux-02")
        let p = try await broker.project("Storefront", on: linux)
        _ = try await broker.do(["machineDecide": ["machine": linux, "decision": "revoke"]])
        try await eventually("the project is lost with linux-02") {
            try await broker.projectList().first { $0["id"] as? String == p }?["lostWith"] as? String == "linux-02"
        }
        try await launch()
        openChat("Storefront", until: "chat-lost")
        see(text("Its computer was removed"))
        see(el("chat-lost"))
        openOverview("settings")
        tap("project-coordinator")
        see(el("coordinator-page"))
        see(text("Removed"))
        XCTAssertFalse(el("coordinator-move").exists)
        tab("Projects")
        openChat("Storefront", until: "chat-lost")
        tap("chat-lost-archive")
        try await eventually("the project is archived") {
            try await !broker.projectList().contains { $0["id"] as? String == p }
        }
    }
}

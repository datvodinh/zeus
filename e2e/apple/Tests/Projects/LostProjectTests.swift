import XCTest

/// A project lost with its removed machine (contract 20, D5): the reason and Archive stand in the message box's place,
/// its Machines page names the machine as removed with nowhere to move, and Archive takes it out of the list.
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
        see(text("linux-02 was removed"))
        XCTAssertFalse(el("composer").exists)
        openOverview("settings")
        tap("project-machines")
        see(el("project-access"))
        see(el("coordinator-now"))
        let now = el("coordinator-now")
        XCTAssertTrue("\(now.label) \(now.value ?? "")".contains("Removed"), now.label)
        tab("Projects")
        openChat("Storefront", until: "chat-lost")
        tap("chat-lost-archive")
        try await eventually("the project is archived") {
            try await !broker.projectList().contains { $0["id"] as? String == p }
        }
    }
}

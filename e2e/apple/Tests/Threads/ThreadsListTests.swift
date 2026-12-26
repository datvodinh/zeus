import XCTest

/// A project's threads list (docs/product/apps.md, Threads, files and schedules): a thread that goes on while another
/// page lies over the list stands in its new group with its own words.
final class ThreadsListTests: AppCase {
    private func latest(_ title: String, _ project: String) async throws -> String {
        let threads = ((try await broker.do(["threadList": ["project": project]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
        return threads.first { ($0["title"] as? String ?? "").contains(title) }?["latest"] as? String ?? ""
    }

    private func stands(_ row: XCUIElement, _ group: String, _ words: String = "") async throws {
        try await eventually("\(group) \(words): the row says \(row.value ?? ""), \(row.label)", 60) {
            row.value as? String == group && (words.isEmpty || row.label.contains(words))
        }
    }

    func testAThreadThatEndsUnderAnotherPageSaysSo() async throws {
        try XCTSkipIf(wide)
        let project = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        for words in ["start: fix the button", "start: push the branch"] { try await broker.chat(project, words) }
        try await launch()
        openChat("Billing web")
        openOverview()
        let push = threadRow("start: push")
        let fix = threadRow("start: fix")
        see(push, 60)
        try await stands(push, "Needs you", "Waits for you")
        try await stands(fix, "Done")
        settled(fix)
        fix.tap()
        see(el("thread-feed"))

        let step = try await broker.approvals().first?["id"] as? String ?? ""
        try await broker.do(["approvalResolve": ["id": step, "decision": "allow", "scope": "once"]])
        try await eventually("the thread goes on to its end", 60) { try await latest("start: push", project) == "Pushed." }
        leave()
        see(el("threads-grid"))
        try await stands(push, "Done", "Pushed.")
    }
}

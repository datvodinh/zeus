import XCTest

final class ZZInboxShots: ShotCase {
    func testInboxBoards() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let p = try await broker.project("Billing web")
        let d = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        _ = try await broker.machine("linux-02", repos: ["acme/billing-web", "acme/docs"])
        try await broker.chat(d, "which account for refunds?")
        try await broker.chat(p, "start: push the branch")
        try await eventually("an approval waits", 60) { try await !broker.approvals().isEmpty }
        try await launch()
        openInbox()
        see(el("inbox-question"))
        try await Task.sleep(for: .seconds(4))
        shot("ZInbox")
        if !el("question").exists {
            all("inbox-question").matching(NSPredicate(format: "label CONTAINS %@", "Billing")).firstMatch.tap()
            see(el("item-head"))
            shot("ZStep")
            back()
            see(el("inbox-question"))
            all("inbox-question").matching(NSPredicate(format: "label CONTAINS %@", "Docs")).firstMatch.tap()
            see(el("item-head"))
            shot("ZQuestion")
            back()
            see(el("inbox-question"))
            try await Task.sleep(for: .seconds(1))
        }
        let rows = all("inbox-question")
        let row = rows.element(boundBy: rows.count - 1)
        row.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5))
            .press(forDuration: 0.05, thenDragTo: row.coordinate(withNormalizedOffset: CGVector(dx: 0.6, dy: 0.5)))
        try await Task.sleep(for: .seconds(1))
        shot("ZSwipe")
        let del = el("delete-question")
        if del.exists {
            del.tap()
            try await Task.sleep(for: .milliseconds(600))
            shot("ZDeleted")
        }
        try await Task.sleep(for: .seconds(8))
    }
}

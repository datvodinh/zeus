import XCTest

/// iPhone: Projects ends with Archived and its count; the Archived list unarchives a project, and deletes one for
/// good once Face ID (the device key) confirms. The deleted project leaves every list with a toast.
final class ArchivedProjectsTests: AppCase {
    func testArchivedListUnarchivesAndDeletesWithFaceID() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        _ = try await broker.project("Billing web")
        let kept = try await broker.project("Old landing")
        let gone = try await broker.project("Test project")
        for id in [kept, gone] { try await broker.do(["projectFlags": ["id": id, "archived": true]]) }
        try await launch()

        let entry = el("archived-entry")
        see(entry)
        XCTAssertTrue(entry.label.contains("2"), "the Archived row counts two: \(entry.label)")
        entry.tap()
        let rows = all("archived-row")
        try await eventually("the list has both archived projects") { rows.count == 2 }

        rows.matching(NSPredicate(format: "label CONTAINS %@", "Old landing")).firstMatch.press(forDuration: 1.2)
        tap("hold-unarchive-project")
        try await eventually("Old landing is back in Projects") { try await broker.projectNames().contains("Old landing") }
        try await eventually("one archived project is left") { rows.count == 1 }

        try await eventually("the app enrolled its device key for the session") { try await self.broker.authState()["deviceKey"] as? Bool == true }
        rows.firstMatch.press(forDuration: 1.2)
        tap("hold-delete-project")
        see(el("delete-title"))
        XCTAssertEqual(el("delete-title").label, "Delete Test project?")
        see(text("The repository"))
        tap("delete-confirm")
        try await eventually("the project is gone from the broker") { try await self.archivedIDs().contains(gone) == false }
        see(text("Test project was deleted"))
        let left = try await broker.projectList()
        XCTAssertFalse(left.contains { $0["id"] as? String == gone })
    }

    private func archivedIDs() async throws -> [String] {
        let r = try await broker.do(["projectList": ["archived": true]])
        return ((r["projects"] as? [String: Any])?["projects"] as? [[String: Any]] ?? []).compactMap { $0["id"] as? String }
    }
}

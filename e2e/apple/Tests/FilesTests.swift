import XCTest

/// iPhone: the files of a project kept in git. Files opens on the newest files and the folders; a later write wins with
/// no conflict copy; a delete waits for Undo and is then for good, with no Recently Deleted; search finds a line; asking
/// about a file sends it, and the message box's plus adds one, or your latest photos, or a schedule.
final class FilesTests: AppCase {
    func testTheFilesTheirFoldersAndADelete() async throws {
        try XCTSkipIf(wide)
        let p = try await seedFiles()
        try await launch()
        openChat("Billing web")
        openOverview("files")
        see(el("files-root"), 30)
        XCTAssertFalse(el("files-deleted").exists, "a project kept in git has no Recently Deleted")
        XCTAssertTrue(all("file-recent").firstMatch.label.contains("stripe-dashboard.png"), "the newest file stands on top")
        openFolder("From you")
        let day = all("file-folder").matching(NSPredicate(format: "label MATCHES %@", #"\d{4}-\d\d-\d\d.*"#)).firstMatch
        if see(day) { day.tap() }
        see(file("stripe-dashboard.png"))
        leave()
        see(day)
        leave()
        openFolder("From agents")
        see(file("refunds.csv"))
        file("currency-fix-plan.md").tap()
        see(el("file-viewer"))
        see(el("file-markdown"))
        see(said("Currency fix plan"))
        leave()
        see(file("refunds.csv"))
        leave()
        openFolder("invoices")
        let totals = file("totals.md")
        see(totals)
        XCTAssertFalse(el("file-conflict").exists, "the later write won, with no conflict copy")
        totals.tap()
        see(said("Total 2,140.81"))
        leave()

        let october = file("october.md")
        see(october)
        october.tap()
        see(said("EU customers sit on"))
        tap("file-more")
        see(el("file-delete"))
        XCTAssertFalse(el("file-versions").exists, "git keeps the history: no Versions")
        tap("file-delete")
        gone(el("file-viewer"))
        gone(october)
        tap("toast-action")
        see(october)
        let kept = try await broker.files(p).contains { $0["path"] as? String == "invoices/october.md" }
        XCTAssertTrue(kept, "Undo keeps the file")

        october.press(forDuration: 0.9)
        tap("hold-delete-file")
        gone(october)
        try await eventually("october.md is deleted") {
            try await !broker.files(p).contains { $0["path"] as? String == "invoices/october.md" }
        }
        leave()
        see(el("files-root"))
        XCTAssertFalse(el("files-deleted").exists, "a delete is for good: no Recently Deleted")
    }

    func testSearchAskAboutAFileAndTheBoxsPlus() async throws {
        try XCTSkipIf(wide)
        _ = try await seedFiles()
        try await launch()
        see(projectRow("Billing web"))
        tab("Search")
        let field = app.searchFields.firstMatch
        see(field)
        field.tap()
        skipKeyboardIntro()
        typeChecked(field, "acct")
        let found = all("search-file").matching(NSPredicate(format: "label CONTAINS %@", "currency-fix-plan.md")).firstMatch
        see(found)
        found.tap()
        see(el("file-viewer"))
        type("composer", "Is this still right?")
        tap("send")
        see(el("chat-feed"))
        see(said("Is this still right?"))
        see(all("sent-file").matching(NSPredicate(format: "label CONTAINS %@", "currency-fix-plan.md")).firstMatch, 30)

        openPlus()
        tap("attach-project-files")
        see(el("pick-sheet"))
        openFolder("From agents")
        let csv = file("refunds.csv")
        see(csv)
        csv.tap()
        gone(el("pick-sheet"))
        see(el("tray-item"))
        type("composer", "Use these")
        tap("send")
        see(said("Use these"), 30)
        see(all("sent-file").matching(NSPredicate(format: "label CONTAINS %@", "refunds.csv")).firstMatch, 30)
    }

    func testThePlusHasYourLatestPhotosAndANewSchedule() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await launch()
        openChat("Billing web")
        openPlus()
        XCTAssertFalse(button("Add 1 Photo").exists)
        tap("attach-recent")
        see(button("Add 1 Photo"))
        tap("attach-add-photos")
        gone(el("attach-sheet"))
        see(el("tray-item"), 30)

        openPlus()
        tap("composer-new-schedule")
        gone(el("attach-sheet"))
        see(el("new-schedule-sheet"))
    }

    private func file(_ name: String) -> XCUIElement {
        all("file-row").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
    }

    private func openFolder(_ name: String) {
        let folder = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
        if see(folder) { folder.tap() }
    }

    /// A project in git with the coordinator's files: the plan and refunds in From agents, the invoices, and totals.md
    /// written twice, so its second write is version 2; then a picture you uploaded.
    private func seedFiles() async throws -> String {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.files)
        try await broker.chat(p, "seed files")
        try await eventually("the coordinator wrote the files", 60) {
            try await broker.files(p).contains { $0["path"] as? String == "invoices/totals.md" && $0["version"] as? Int == 2 }
        }
        try await broker.upload(p, "stripe-dashboard.png", w: 640, h: 400)
        return p
    }
}

import XCTest

/// iPhone Files in a project kept in git: cards open the viewer, All files lists Recent and folders, a later write wins
/// with no conflict copy, there are no Versions, and a delete is for good with no Undo and no Recently Deleted; search
/// finds a line, Ask in Chat sends the file, and the composer's + adds a project file.
final class FilesTests: AppCase {
    func testFilesPanelViewerAndDelete() async throws {
        try XCTSkipIf(wide)
        let p = try await seedFiles(broker)
        try await launch()
        openChat("Billing web")

        openOverview("files")
        let plan = all("overview-file").matching(NSPredicate(format: "label CONTAINS %@", "currency-fix-plan.md")).firstMatch
        see(plan, 30)
        plan.tap()
        see(el("file-viewer"))
        see(el("file-markdown"))
        see(text("Currency fix plan"))
        tap("file-close")
        gone(el("file-viewer"))
        tap("overview-all-files")
        see(el("files-root"))
        see(text("Recent"))
        see(text("stripe-dashboard.png"))
        XCTAssertFalse(el("files-deleted").exists, "a project kept in git has no Recently Deleted")
        let outputs = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Outputs")).firstMatch
        see(outputs)
        outputs.tap()
        see(el("files-folder"))
        see(text("refunds.csv"))
        backFrom("Outputs")

        let invoices = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "invoices")).firstMatch
        see(invoices)
        invoices.tap()
        let totals = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "totals.md")).firstMatch
        see(totals)
        XCTAssertFalse(el("file-conflict").exists, "the later write won, with no conflict copy")
        totals.tap()
        see(text("Total 2,140.81"))
        tap("file-close")
        gone(el("file-viewer"))

        let october = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "october.md")).firstMatch
        see(october)
        october.tap()
        tap("file-more")
        let del = app.buttons["Delete"].firstMatch
        see(del)
        XCTAssertFalse(app.buttons["Versions"].exists, "git keeps the history: no Versions")
        del.tap()
        gone(el("file-viewer"))
        see(el("toast"))
        XCTAssertFalse(el("toast-action").exists, "a delete is for good: no Undo")
        try await eventually("october.md is deleted") {
            try await !broker.files(p).contains { ($0["path"] as? String) == "invoices/october.md" }
        }
        gone(october)
        backFrom("invoices")
        XCTAssertFalse(el("files-deleted").exists, "a delete is for good: no Recently Deleted")
    }

    func testSearchAskInChatAndTheComposersPlus() async throws {
        try XCTSkipIf(wide)
        _ = try await seedFiles(broker)
        try await launch()
        openChat("Billing web")
        openOverview("files")
        tap("overview-all-files")
        see(el("files-root"))

        tap("files-search")
        gone(el("overview"))
        let field = app.searchFields.firstMatch
        see(field)
        field.tap()
        skipKeyboardIntro()
        typeChecked(field, "acct")
        see(el("search-file-line"))
        all("search-file-line").matching(NSPredicate(format: "label CONTAINS %@", "currency-fix-plan.md")).firstMatch.tap()
        see(el("file-viewer"))
        tap("file-ask")
        gone(el("file-viewer"))
        see(el("composer"))
        see(el("tray-item"))
        tap("send")
        see(el("sent-file"), 30)

        tap("composer-plus")
        allowPhotos()
        see(el("attach-sheet"))
        openProjectFiles()
        let outputs2 = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Outputs")).firstMatch
        see(outputs2)
        outputs2.tap()
        let csv = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "refunds.csv")).firstMatch
        see(csv)
        csv.tap()
        gone(el("attach-sheet"))
        see(el("tray-item"))
        type("composer", "Use these")
        tap("send")
        see(text("Use these"), 30)
        see(all("sent-file").element(boundBy: 1), 30)
    }
}

/// The Files design boards: root, a folder, Memory, the viewer, More, search, the composer's + and an upload in the
/// tray, and file cards in the chat.
final class FilesShotsTests: ShotCase {
    func testFilesBoards() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        _ = try await seedFiles(broker)
        try await launch()
        openChat("Billing web")
        see(el("file-chip"), 30)
        hideKeyboard()
        shot("FilesInChat")

        openOverview("files")
        shot("OverviewFiles")
        tap("overview-all-files")
        see(el("files-root"))
        shot("Files")
        let invoices = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "invoices")).firstMatch
        see(invoices)
        invoices.tap()
        see(all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "totals.md")).firstMatch)
        shot("FilesFolder")
        backFrom("invoices")
        let memory = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Memory")).firstMatch
        see(memory)
        memory.tap()
        see(el("files-folder"))
        see(text("Rules"))
        shot("FilesMemory")
        backFrom("Memory")
        let outputs = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Outputs")).firstMatch
        outputs.tap()
        let plan = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "currency-fix-plan.md")).firstMatch
        see(plan)
        plan.tap()
        see(el("file-markdown"))
        shot("FileMarkdown")
        tap("file-more")
        see(app.buttons["Rename"].firstMatch)
        shot("FileMore")
        app.tap()
        tap("file-close")
        let csv = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "refunds.csv")).firstMatch
        csv.tap()
        see(el("file-text"))
        shot("FileText")
        tap("file-close")
        backFrom("Outputs")
        let shotPNG = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "stripe-dashboard.png")).firstMatch
        see(shotPNG)
        shotPNG.tap()
        see(el("file-image"))
        shot("FileImage")
        tap("file-close")

        tap("files-search")
        let field = app.searchFields.firstMatch
        see(field)
        field.tap()
        skipKeyboardIntro()
        typeChecked(field, "acct")
        see(el("search-file-line"))
        hideKeyboard()
        shot("FilesSearch")
        let close = app.buttons["Close"].firstMatch
        if close.exists { close.tap() } else { app.buttons["Cancel"].firstMatch.tap() }
        gone(el("search"))

        openChat("Billing web")
        tap("composer-plus")
        allowPhotos()
        see(el("attach-sheet"))
        shot("ComposerPlus")
        openProjectFiles()
        let outputs2 = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Outputs")).firstMatch
        see(outputs2)
        outputs2.tap()
        all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "refunds.csv")).firstMatch.tap()
        see(el("tray-item"))
        type("composer", "Use these for the refund emails")
        shot("ComposerTray")
        tap("send")
        see(el("sent-file"), 30)
        hideKeyboard()
        shot("FilesSent")
    }
}

/// A project in git with the coordinator's files: the plan and refunds in Outputs, the invoices, and totals.md
/// written twice, so its second write is version 2; then a picture uploaded at the root.
@MainActor
private func seedFiles(_ broker: Broker) async throws -> String {
    let p = try await broker.project("Billing web")
    try await broker.coordinator(Scenarios.files)
    try await broker.chat(p, "seed files")
    let end = Date().addingTimeInterval(60)
    while Date() < end {
        let files = try await broker.files(p)
        if files.contains(where: { ($0["path"] as? String) == "invoices/totals.md" && ($0["version"] as? Int) == 2 }) {
            try await broker.upload(p, "stripe-dashboard.png", w: 640, h: 400)
            return p
        }
        try await Task.sleep(for: .milliseconds(300))
    }
    throw StackError(description: "timed out: the coordinator wrote the files")
}

extension AppCase {
    /// Project Files in the composer's +: the Photos alert can come up late and take the first tap, so tap again.
    fileprivate func openProjectFiles() {
        tap("attach-project-files")
        if el("file-folder").waitForExistence(timeout: 8) || !el("attach-project-files").exists { return }
        allowPhotos()
        tap("attach-project-files")
    }
}

import XCTest

/// iPhone Files: the Overview's file cards open the viewer and All files lists Recent and folders, a conflict
/// copy resolves, a file moves to Recently Deleted and comes back; search finds a line inside a file and Ask in Chat
/// sends the file with a message; the composer's + adds a project file.
final class FilesTests: AppCase {
    private func seedFiles() async throws -> String {
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.files)
        try await broker.chat(p, "seed files")
        try await eventually("the coordinator wrote the files", 60) {
            try await broker.files(p).contains { ($0["conflictOf"] as? String) == "invoices/totals.md" }
        }
        try await broker.upload(p, "stripe-dashboard.png", w: 640, h: 400)
        return p
    }

    func testFilesPanelViewerSearchAndAskInChat() async throws {
        try XCTSkipIf(wide)
        let p = try await seedFiles()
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
        let outputs = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Outputs")).firstMatch
        see(outputs)
        outputs.tap()
        see(el("files-folder"))
        see(text("refunds.csv"))
        backFrom("Outputs")

        let invoices = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "invoices")).firstMatch
        see(invoices)
        invoices.tap()
        tap("file-conflict")
        see(el("file-use-copy"))
        tap("file-use-copy")
        gone(el("file-viewer"))
        try await eventually("the copy is the file") {
            try await !broker.files(p).contains { ($0["conflictOf"] as? String) == "invoices/totals.md" }
        }

        let october = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "october.md")).firstMatch
        see(october)
        october.tap()
        tap("file-more")
        let del = app.buttons["Delete"].firstMatch
        see(del)
        del.tap()
        gone(el("file-viewer"))
        backFrom("invoices")
        tap("files-deleted")
        see(el("files-trash"))
        let gone1 = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "october.md")).firstMatch
        see(gone1)
        gone1.swipeLeft()
        let restore = app.buttons["Restore"].firstMatch
        see(restore)
        restore.tap()
        try await eventually("october.md is back") {
            try await broker.files(p).contains { ($0["path"] as? String) == "invoices/october.md" }
        }
        backFrom("Recently Deleted")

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
        tap("attach-project-files")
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

/// The Files design boards: root, a folder with a conflict copy, Memory, Recently Deleted, the viewer, More, search,
/// the composer's + and an upload in the tray, and file cards in the chat.
final class FilesShotsTests: ShotCase {
    func testFilesBoards() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        let p = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.files)
        try await broker.chat(p, "seed files")
        try await eventually("the coordinator wrote the files", 60) {
            try await broker.files(p).contains { ($0["conflictOf"] as? String) == "invoices/totals.md" }
        }
        try await broker.upload(p, "stripe-dashboard.png", w: 640, h: 400)
        try await broker.upload(p, "old-plan.md", text: "# Old plan\n")
        let up = try await broker.files(p).first { ($0["name"] as? String) == "old-plan.md" }
        try await broker.do(["fileDelete": ["project": p, "path": up?["path"] as? String ?? ""]])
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
        see(el("file-conflict"))
        shot("FilesFolder")
        tap("file-conflict")
        see(el("file-use-copy"))
        shot("FilesConflict")
        tap("file-close")
        backFrom("invoices")
        let memory = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Memory")).firstMatch
        see(memory)
        memory.tap()
        see(el("files-folder"))
        see(text("Rules"))
        shot("FilesMemory")
        backFrom("Memory")
        tap("files-deleted")
        see(el("files-trash"))
        shot("FilesDeleted")
        backFrom("Recently Deleted")
        let outputs = all("file-folder").matching(NSPredicate(format: "label CONTAINS %@", "Outputs")).firstMatch
        outputs.tap()
        let plan = all("file-row").matching(NSPredicate(format: "label CONTAINS %@", "currency-fix-plan.md")).firstMatch
        see(plan)
        plan.tap()
        see(el("file-markdown"))
        shot("FileMarkdown")
        tap("file-more")
        see(app.buttons["Versions"].firstMatch)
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
        tap("attach-project-files")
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

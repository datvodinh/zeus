import XCTest

/// The Mac: a file dragged from Finder onto the chat attaches, and a sent attachment dragged to Finder arrives as the
/// file. Xcode Cloud only (it drives Finder); without it, the manual check M.2.
final class MacDragTests: AppCase {
    func testDragInAndOut() async throws {
        #if os(macOS)
            let root = FileManager.default.temporaryDirectory.appending(path: "e2e-drag-\(UUID().uuidString)")
            let from = root.appending(path: "in")
            let to = root.appending(path: "out")
            for d in [from, to] { try FileManager.default.createDirectory(at: d, withIntermediateDirectories: true) }
            try Data("customer,amount\nAcme,812.40\n".utf8).write(to: from.appending(path: "rates.csv"))
            defer { try? FileManager.default.removeItem(at: root) }

            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await launch()
            openChat("Billing web")

            let finder = XCUIApplication(bundleIdentifier: "com.apple.finder")
            NSWorkspace.shared.open(from)
            let file = finder.descendants(matching: .any).matching(NSPredicate(format: "label == 'rates.csv' OR value == 'rates.csv'")).firstMatch
            see(file)
            file.press(forDuration: 0.6, thenDragTo: el("chat-feed"))
            see(el("tray-item"), 30)
            tap("send")
            see(el("sent-file"), 30)

            NSWorkspace.shared.open(to)
            let window = finder.windows.matching(NSPredicate(format: "title == 'out'")).firstMatch
            see(window)
            el("sent-file").press(forDuration: 0.6, thenDragTo: window)
            let arrived = to.appending(path: "rates.csv")
            try await eventually("the file in Finder", 30) { FileManager.default.fileExists(atPath: arrived.path) }
            XCTAssertEqual(try String(contentsOf: arrived, encoding: .utf8), "customer,amount\nAcme,812.40\n")
        #else
            throw XCTSkip("the Mac drives Finder; the iPad's drag is the manual check M.2")
        #endif
    }
}

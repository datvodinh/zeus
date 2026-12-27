#if os(iOS)
    import XCTest

    /// VoiceOver: XCUITest's accessibility audit finds no element without a description and no wrong trait on Projects, a
    /// chat, a thread, a project's threads, the Inbox, Machines and Settings. On the iPad it runs on the desk, turned on its side.
    final class AccessibilityTests: AppCase {
        func testTheMainScreens() async throws {
            landscape()
            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await broker.machine("linux-02")
            try await launch()
            see(el("project-row"))
            var found = try audit("Projects")

            openChat("Billing web")
            found += try audit("Chat")

            send("start: push the branch")
            see(asking(), 60)
            found += try audit("Question")
            openThread(threadLink())
            see(el("thread-more"))
            found += try audit("Thread")

            leave()
            openOverview()
            see(threadRow("push the branch"))
            found += try audit("Threads")

            openInbox()
            see(el("item-title"))
            found += try audit("Inbox")

            openMachines()
            see(el("machine-card"))
            found += try audit("Machines")

            openSettings()
            found += try audit("Settings")
            XCTAssertTrue(found.isEmpty, found.joined(separator: "; "))
        }

        /// What it finds is told at the end: a test stops at its first failure, and the screens after that one would go unseen.
        private func audit(_ screen: String) throws -> [String] {
            try XCTContext.runActivity(named: "Accessibility audit: \(screen)") { _ -> [String] in
                var found: [String] = []
                try app.performAccessibilityAudit(for: [.sufficientElementDescription, .trait]) { issue in
                    // DEBUG builds mark regions for the tests with a 1-point element named by its identifier
                    // (`region`, DesignSystem/Pages); no person reaches it, so its issues are not the screen's.
                    let e = issue.element
                    if let e, !e.identifier.isEmpty, e.label == e.identifier { return true }
                    let place = e.map { "\"\($0.label)\" at \($0.frame)" } ?? "no element"
                    found.append("\(screen): \(issue.compactDescription), \(place)")
                    return true
                }
                return found
            }
        }
    }
#endif

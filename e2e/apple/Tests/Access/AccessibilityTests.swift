#if os(iOS)
    import XCTest

    /// VoiceOver: XCUITest's accessibility audit finds no element without a description and no wrong trait on
    /// Projects, a chat, a thread, the Inbox, Machines and Settings. On the iPad it runs on the desk, turned on its side.
    final class AccessibilityTests: AppCase {
        func testTheMainScreens() async throws {
            landscape()
            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await broker.machine("linux-02")
            try await launch()
            see(el("project-row"))
            try audit("Projects")

            openChat("Billing web")
            try audit("Chat")

            send("start: push the branch")
            see(asking(), 60)
            try audit("Question")
            openThread(threadLink())
            see(el("thread-more"))
            try audit("Thread")

            openInbox()
            see(el("item-title"))
            try audit("Inbox")

            openMachines()
            see(el("machine-card"))
            try audit("Machines")

            openSettings()
            try audit("Settings")
        }

        private func audit(_ screen: String) throws {
            try XCTContext.runActivity(named: "Accessibility audit: \(screen)") { _ in
                try app.performAccessibilityAudit(for: [.sufficientElementDescription, .trait]) { issue in
                    // DEBUG builds mark regions for the tests with a 1-point element named by its identifier
                    // (`region`, DesignSystem/Pages); no person reaches it, so its issues are not the screen's.
                    guard let e = issue.element else { return false }
                    return !e.identifier.isEmpty && e.label == e.identifier
                }
            }
        }
    }
#endif

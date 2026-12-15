#if os(iOS)
    import XCTest

    /// VoiceOver: XCUITest's accessibility audit finds no element without a description and no wrong trait on
    /// Projects, a chat, a thread, Inbox, Machines and Settings. On the iPad it runs on the desk, turned on its side.
    final class AccessibilityTests: AppCase {
        func testTheMainScreens() async throws {
            if wide { XCUIDevice.shared.orientation = .landscapeLeft }
            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await broker.machine("linux-02")
            try await launch()
            see(el("project-row"))
            try audit("Projects")

            openChat("Billing web")
            try audit("Chat")

            send("start: push the branch")
            see(needsYou(), 60)
            openThread(threadLink())
            see(el("thread-more"))
            try audit("Thread")

            openInbox()
            try audit("Inbox")

            if wide { tap("side-machines") } else { openMachines() }
            see(el("machine-card"))
            try audit("Machines")

            openSettings()
            see(el("settings-phone"))
            try audit("Settings")
        }

        private func audit(_ screen: String) throws {
            try XCTContext.runActivity(named: "Accessibility audit: \(screen)") { _ in
                var found: [String] = []
                try app.performAccessibilityAudit(for: [.sufficientElementDescription, .trait]) { issue in
                    guard let e = issue.element else {
                        found.append("\(issue.compactDescription) [no element]")
                        return true
                    }
                    if !e.identifier.isEmpty && e.label == e.identifier { return true }
                    found.append("\(issue.compactDescription) | id=\(e.identifier) | label=\(e.label) | value=\(String(describing: e.value)) | type=\(e.elementType.rawValue) | frame=\(e.frame)")
                    return true
                }
                if !found.isEmpty { XCTFail("AUDIT \(screen): " + found.joined(separator: " ;; ")) }
            }
        }
    }
#endif

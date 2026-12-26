#if os(macOS)
    import XCTest

    /// The Mac's own shortcuts: the places, the pane, the sidebar and the settings. It takes the keyboard, so it runs in
    /// MacUITests on Xcode Cloud only.
    final class MacKeyboardTests: AppCase {
        override var wide: Bool { true }

        func testTheShortcutsOfTheMenus() async throws {
            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await broker.machine("linux-02")
            try await launch()
            openChat("Billing web")
            app.typeKey("i", modifierFlags: [.command, .shift])
            see(el("inbox-clear"))
            app.typeKey("a", modifierFlags: [.command, .shift])
            see(el("new-schedule-zero"))
            app.typeKey("m", modifierFlags: [.command, .shift])
            see(el("machine-card"))
            app.typeKey(.downArrow, modifierFlags: [.command, .option])
            see(el("composer"))

            app.typeKey("2", modifierFlags: .command)
            see(el("files-root"))
            app.typeKey("i", modifierFlags: [.command, .option])
            gone(el("pane"))
            app.typeKey("s", modifierFlags: [.command, .control])
            see(el("show-sidebar"))
            app.typeKey("k", modifierFlags: .command)
            see(el("palette-field"))
            app.typeKey(.escape, modifierFlags: [])
            gone(el("palette"))
            app.typeKey(",", modifierFlags: .command)
            see(el("settings"))
        }
    }
#endif

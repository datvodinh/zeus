#if os(macOS)
    import XCTest

    /// The Mac's live screen: Open in New Window in the thread's menu opens the screen's window, and Escape closes the
    /// live frame before the pane. It takes the keyboard, so it runs in MacUITests on Xcode Cloud only.
    final class MacKeyboardTests: AppCase {
        override var wide: Bool { true }

        func testLiveScreenMenuAndEscape() async throws {
            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
            try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
            try await launch()
            openChat("Billing web")
            send("start: screen check")
            openThread(el("thread-chip"))
            see(el("live-screen"), 150)

            tap("thread-more")
            tap("open-in-new-window")
            see(el("screen-window"))
            XCTAssertGreaterThan(app.windows.count, 1, "the screen opens in a window of its own")

            tap("open-screen")
            see(el("frame-close"))
            app.typeKey(.escape, modifierFlags: [])
            gone(el("frame-close"))
            see(el("thread-feed"))
            see(el("pane"))

            app.typeKey(.escape, modifierFlags: [])
            gone(el("pane"))
            see(el("composer"))
        }
    }
#endif

import XCTest

/// A computer thread's live screen: frames over the socket, only watched. No Take Over reaches an agent's desktop;
/// the desktop page offers Open Thread but no Control.
final class LiveScreenTests: AppCase {
    func testTheLiveScreenIsFramesAndOnlyWatched() async throws {
        #if os(iOS)
            if wide { XCUIDevice.shared.orientation = .landscapeLeft }
        #endif
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen check")
        openThread(el("thread-chip"))
        see(el("live-screen"), 150)
        see(el("live-frame"), 60)
        XCTAssertFalse(el("take-over").exists)
        if onMac {
            // The Mac opens the screen and picture in picture in windows of their own.
            see(text("LIVE"))
            return
        }
        // The iPad's desk shows the thread in the pane with the iPhone's strip, Full Screen and picture in picture.
        tap("open-screen")
        see(el("frame-pip"))
        tap("thread-more")
        XCTAssertFalse(button("Take Over").exists)
        app.tap()

        // The frame's circles: the screen full size, then floating over the chat in picture in picture.
        tap("frame-full")
        see(el("full-screen"))
        tap("full-screen-close")
        gone(el("full-screen"))
        tap("frame-pip")
        gone(el("thread-capsule"))
        see(el("pip"))
        see(el("composer"))
        tap("pip")
        see(el("thread-feed"))
        gone(el("pip"))
    }

    private var onMac: Bool {
        #if os(macOS)
            true
        #else
            false
        #endif
    }
}

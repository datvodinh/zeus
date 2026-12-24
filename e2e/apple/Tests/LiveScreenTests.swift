import XCTest

/// A thread's live screen: frames over the socket, only watched. Nothing takes control of an agent's desktop; its
/// page fills the display, floats as a picture in picture, and leads back to the thread.
final class LiveScreenTests: AppCase {
    func testTheLiveScreenIsFramesAndOnlyWatched() async throws {
        landscape()
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen check")
        openThread(threadLink())
        see(el("open-screen"), 150)
        tap("open-screen")
        #if os(macOS)
            see(el("page-window"))
            XCTAssertGreaterThan(app.windows.count, 1, "the Mac opens the screen in a window of its own")
        #else
            see(el("live-frame"), 60)
            XCTAssertFalse(el("desktop-control").exists, "an agent's own desktop is only watched")
            see(el("desktop-thread"))
            if !wide {
                tap("control-more")
                tap("control-full")
                try await eventually("the screen lies on its side") { self.lies }
                tap("control-more")
                see(button("Leave Full Screen"))
                tap("control-full")
                try await eventually("the page stands again") { !self.lies }
            }

            tap("control-more")
            tap("frame-pip")
            gone(el("desktop-page"))
            XCTAssertFalse(el("pip").exists, "the thread's own page shows its screen already")
            if wide { tap("open-threads") } else { leave() }
            see(el("pip"))
            tap("pip")
            see(el("thread-feed"))
            gone(el("pip"))
        #endif
    }

    private var lies: Bool {
        let size = app.windows.firstMatch.frame
        return size.width > size.height
    }
}

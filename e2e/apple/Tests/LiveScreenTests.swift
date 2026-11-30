import XCTest

/// A computer thread's live screen: LiveKit video when the broker has it, Take Over and Hand Back through the broker.
final class LiveScreenTests: AppCase {
    override var video: Video { .livekit }

    func testTheLiveScreenIsVideoAndYouTakeOverAndHandBack() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen check")
        let chip = el("thread-chip")
        see(chip, 60)
        chip.tap()
        see(el("live-screen"), 150)
        see(el("live-video"), 60)
        if wide {
            see(text("LIVE"))
        } else {
            tap("open-screen")
            see(el("frame-pip"))
        }

        if wide {
            tap("take-over")
        } else {
            tap("thread-more")
            button("Take Over").tap()
        }
        see(el("hand-back"))
        see(el("live-video"), 30)
        el("screen-input").tap()
        tap("hand-back")
        see(el("thread-feed"))
        guard !wide else { return }

        // The frame's circles: the screen full size, then floating over the chat in picture in picture.
        if !el("frame-pip").exists { tap("open-screen") }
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
}

/// With LiveKit down the app asks for frames over the socket and shows those instead.
final class LiveScreenFallbackTests: AppCase {
    override var video: Video { .down }

    func testFramesShowWhenLiveKitCannotBeReached() async throws {
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("mac-studio", scenario: Scenarios.screenWorker)
        try await launch()
        openChat("Billing web")
        send("start: screen check")
        let chip = el("thread-chip")
        see(chip, 60)
        chip.tap()
        see(el("live-screen"), 60)
        see(el("live-frame"), 60)
        if wide {
            see(text("LIVE"))
        } else {
            tap("open-screen")
            see(el("frame-pip"))
        }
        XCTAssertFalse(el("live-video").exists)
    }
}

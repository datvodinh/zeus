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
        see(el("live-screen"), 60)
        see(el("live-video"), 60)
        see(text("LIVE"))

        if wide { tap("take-over") } else { button("Take Over").tap() }
        see(el("hand-back"))
        see(el("live-video"), 30)
        el("screen-input").tap()
        tap("hand-back")
        see(el("thread-feed"))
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
        see(text("LIVE"))
        XCTAssertFalse(el("live-video").exists)
    }
}

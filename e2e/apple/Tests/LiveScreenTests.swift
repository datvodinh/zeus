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
        let screen = el("live-screen")
        see(screen, 60)
        see(screen.descendants(matching: .any).matching(identifier: "live-video").firstMatch, 60)
        see(screen.staticTexts["LIVE"].firstMatch)

        if wide { tap("take-over") } else { button("Take Over").tap() }
        see(el("hand-back"))
        let big = el("live-screen")
        see(big.descendants(matching: .any).matching(identifier: "live-video").firstMatch, 30)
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
        let screen = el("live-screen")
        see(screen, 60)
        see(screen.images.firstMatch, 60)
        see(screen.staticTexts["LIVE"].firstMatch)
        XCTAssertFalse(screen.descendants(matching: .any).matching(identifier: "live-video").firstMatch.exists)
    }
}

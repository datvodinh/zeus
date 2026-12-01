import XCTest

/// Account > Appearance (design system 57): the mode and the accent apply at once, move nothing, and are still there
/// after a relaunch. The picture tests take the review's pictures in dark and in light; they run only with shots on.
final class AppearanceTests: ShotCase {
    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    func testPicturesInDarkWithTheDefaultAccent() async throws {
        try await pictures("DarkDefault", appearance: "dark", accent: "default", everyScreen: true)
    }

    func testPicturesInLightWithTheDefaultAccent() async throws {
        try await pictures("LightDefault", appearance: "light", accent: "default", everyScreen: true)
    }

    func testPicturesOfTheChatInDarkWithMint() async throws {
        try await pictures("DarkMint", appearance: "dark", accent: "mint", everyScreen: false)
    }

    func testPicturesOfTheChatInLightWithMint() async throws {
        try await pictures("LightMint", appearance: "light", accent: "mint", everyScreen: false)
    }

    /// Projects, a chat with a question panel, the Inbox, Machines and the Account sheet.
    private func pictures(_ look: String, appearance: String, accent: String, everyScreen: Bool) async throws {
        try XCTSkipUnless(shots)
        try await seed()
        try await launch(appearance: appearance, accent: accent)
        openChat("Billing web")
        send("which account")
        see(el("question"), 60)
        hideKeyboard()
        shot("AppearanceChat" + look)
        // Something to send: Send is the accent only now.
        el("composer").tap()
        skipKeyboardIntro()
        app.typeText("Use the US one")
        shot("AppearanceSend" + look)
        guard everyScreen else { return }
        hideKeyboard()
        tab("Projects")
        see(el("question-count"), 30)
        shot("AppearanceProjects" + look)
        openInbox()
        see(el("inbox-question"))
        shot("AppearanceInbox" + look)
        openMachines()
        see(el("machine-card"))
        shot("AppearanceMachines" + look)
        openSettings()
        see(el("appearance-mode"))
        shot("AppearanceAccount" + look)
    }

    func testChangingTheModeOrTheAccentMovesNothingAndIsKept() async throws {
        try await seed()
        try await launch()
        let page = ["project-row", "open-account"]
        let pageBefore = frames(page)
        XCTAssertLessThan(brightness(), 0.3, "the app starts dark in the tests")
        openSettings()
        let sheet = ["text-size", "appearance-mode", "accent-default", "accent-mint", "accent-sage", "accent-rose", "accent-sand", "account-done"]
        see(el("accent-sand"))
        let before = frames(sheet)
        XCTAssertTrue(el("accent-default").isSelected, "Default is the accent until another is chosen")

        segment("Light")
        try await eventually("the app is light", 10) { self.brightness() > 0.7 }
        XCTAssertEqual(frames(sheet), before, "choosing Light moved something in the Account sheet")

        tap("accent-mint")
        try await eventually("Mint is chosen", 10) { self.el("accent-mint").isSelected }
        XCTAssertFalse(el("accent-default").isSelected)
        XCTAssertEqual(frames(sheet), before, "choosing an accent moved something in the Account sheet")

        tap("account-done")
        gone(el("appearance-mode"))
        XCTAssertEqual(frames(page), pageBefore, "the new look moved something on Projects")

        // Kept on this device: the same look after the app starts again, with nothing asked of the broker.
        app.terminate()
        let again = XCUIApplication()
        again.launchEnvironment = app.launchEnvironment
        again.launchEnvironment["E2E_APPEARANCE"] = "keep"
        again.launchEnvironment["E2E_ACCENT"] = "keep"
        again.launchEnvironment["E2E_KEEP_CACHE"] = "1"
        again.launch()
        app = again
        see(el("project-row"))
        try await eventually("the app is still light", 10) { self.brightness() > 0.7 }
        openSettings()
        see(el("accent-mint"))
        XCTAssertTrue(el("accent-mint").isSelected, "the accent was not kept")

        segment("Dark")
        try await eventually("the app is dark", 10) { self.brightness() < 0.3 }
    }

    private func frames(_ ids: [String]) -> [String] {
        ids.map { id in
            let e = el(id)
            see(e)
            return "\(id) \(e.frame.integral)"
        }
    }

    /// How light the screen is, from 0 to 1: the mean of one column of the picture, clear of the status bar.
    private func brightness() -> Double {
        #if os(iOS)
        let picture = XCUIScreen.main.screenshot().image.cgImage
        #else
        let picture = XCUIScreen.main.screenshot().image.cgImage(forProposedRect: nil, context: nil, hints: nil)
        #endif
        guard let image = picture else { return 0 }
        var pixel = [UInt8](repeating: 0, count: 4)
        let space = CGColorSpaceCreateDeviceRGB()
        guard let ctx = CGContext(data: &pixel, width: 1, height: 1, bitsPerComponent: 8, bytesPerRow: 4, space: space, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
        else { return 0 }
        // Drawing the whole picture into one pixel averages it.
        ctx.interpolationQuality = .medium
        ctx.draw(image, in: CGRect(x: 0, y: 0, width: 1, height: 1))
        return (Double(pixel[0]) + Double(pixel[1]) + Double(pixel[2])) / (3 * 255)
    }
}

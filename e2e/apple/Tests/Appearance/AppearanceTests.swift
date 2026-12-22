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

    /// Light is light: the page is white, so most of what is on screen is bright, in the list and in a chat.
    func testLightModeIsBright() async throws {
        try await seed()
        try await launch(appearance: "light", accent: "default")
        see(el("project-row"))
        let list = brightness()
        XCTAssertGreaterThan(list, 0.85, "Projects is too dark in light mode")
        openChat("Billing web")
        send("which account")
        see(el("question"), 60)
        hideKeyboard()
        let chat = brightness()
        XCTAssertGreaterThan(chat, 0.75, "the chat is too dark in light mode")
    }

    /// Your message is the accent with its ink words: white in dark, near-black in light.
    func testYourMessageIsTheAccentInDark() async throws {
        let mine = try await myMessage(appearance: "dark")
        XCTAssertGreaterThan(brightness(of: mine), 0.55, "your message is not the white accent in dark mode")
    }

    func testYourMessageIsTheAccentInLight() async throws {
        let mine = try await myMessage(appearance: "light")
        XCTAssertLessThan(brightness(of: mine), 0.45, "your message is not the near-black accent in light mode")
    }

    /// A message long enough to fill its row, so the row's picture is mostly the bubble.
    private func myMessage(appearance: String) async throws -> XCUIElement {
        try await seed()
        try await launch(appearance: appearance, accent: "default")
        openChat("Billing web")
        send("Please look at the refunds from last month once more and tell me which of them are still open today")
        let mine = el("you-message")
        see(mine)
        hideKeyboard()
        return mine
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
        let dark = brightness()
        XCTAssertGreaterThanOrEqual(dark, 0, "the screen could not be read")
        XCTAssertLessThan(dark, 0.3, "the app starts dark in the tests")
        openSettings()
        let sheet = ["text-size", "appearance-mode", "accent-default", "accent-mint", "accent-sage", "accent-rose", "accent-sand", "account-done"]
        see(el("accent-sand"))
        let before = frames(sheet)
        XCTAssertTrue(el("accent-default").isSelected, "Default is the accent until another is chosen")

        tap("appearance-light")
        try await eventually("the app is light, brightness \(self.brightness()) after \(dark)", 10) { self.brightness() > 0.7 }
        guard brightness() > 0.7 else { return }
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

        tap("appearance-dark")
        try await eventually("the app is dark", 10) { self.brightness() < 0.3 }
    }

    private func frames(_ ids: [String]) -> [String] {
        ids.map { id in
            let e = el(id)
            see(e)
            return "\(id) \(e.frame.integral)"
        }
    }

    /// How light the screen (or one part of it) is, from 0 to 1: the mean of the picture drawn small.
    private func brightness(of part: XCUIElement? = nil) -> Double {
        let shot = part?.screenshot() ?? XCUIScreen.main.screenshot()
        #if os(iOS)
            let picture = shot.image.cgImage
        #else
            let picture = shot.image.cgImage(forProposedRect: nil, context: nil, hints: nil)
        #endif
        let side = 8
        let space = CGColorSpaceCreateDeviceRGB()
        let alpha = CGImageAlphaInfo.premultipliedLast.rawValue
        guard let image = picture else { return -1 }
        let made = CGContext(
            data: nil, width: side, height: side, bitsPerComponent: 8, bytesPerRow: side * 4, space: space, bitmapInfo: alpha
        )
        guard let ctx = made else { return -1 }
        ctx.interpolationQuality = .high
        ctx.draw(image, in: CGRect(x: 0, y: 0, width: side, height: side))
        guard let data = ctx.data else { return -1 }
        let bytes = data.bindMemory(to: UInt8.self, capacity: side * side * 4)
        var sum = 0.0
        for i in 0..<side * side {
            sum += Double(bytes[i * 4]) + Double(bytes[i * 4 + 1]) + Double(bytes[i * 4 + 2])
        }
        return sum / Double(side * side * 3 * 255)
    }
}

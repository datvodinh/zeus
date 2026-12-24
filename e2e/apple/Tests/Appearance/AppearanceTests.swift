import XCTest

/// Your page › the look (design system 57): the mode and the accent apply at once, move nothing, and are still there
/// after a relaunch.
final class AppearanceTests: AppCase {
    override func setUp() async throws {
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    /// Light is light: the page is white, so most of what is on screen is bright, in the list and in a chat.
    func testLightModeIsBright() async throws {
        try await launchLook("light")
        XCTAssertGreaterThan(brightness(), 0.8, "Projects is too dark in light mode")
        openChat("Billing web")
        send("which account")
        see(asking(), 60)
        XCTAssertGreaterThan(brightness(), 0.7, "the chat is too dark in light mode")
    }

    /// Your message is the accent with its ink words: white in dark, near-black in light.
    func testYourMessageIsTheAccent() async throws {
        for (look, light) in [("dark", true), ("light", false)] {
            try await launchLook(look)
            openChat("Billing web")
            let words = "Look at the refunds from last month once more, in \(look)"
            send(words)
            let mine = said(words)
            see(mine)
            let seen = brightness(of: mine)
            if light {
                XCTAssertGreaterThan(seen, 0.55, "your message is not the white accent in dark mode")
            } else {
                XCTAssertLessThan(seen, 0.45, "your message is not the near-black accent in light mode")
            }
            app.terminate()
        }
    }

    func testChangingTheModeOrTheAccentMovesNothingAndIsKept() async throws {
        try await launchLook("dark")
        let page = ["project-row", "open-settings"]
        let pageBefore = frames(page)
        let dark = brightness()
        XCTAssertGreaterThanOrEqual(dark, 0, "the screen could not be read")
        XCTAssertLessThan(dark, 0.3, "the app starts dark in the tests")
        openSettings()
        let parts = ["text-size", "mode-system", "mode-light", "accent-default", "accent-mint", "accent-sage", "accent-rose", "accent-sand", "page-close"]
        see(el("accent-sand"))
        let before = frames(parts)
        XCTAssertTrue(el("accent-default").isSelected, "Default is the accent until another is chosen")

        tap("mode-light")
        try await eventually("the app is light, brightness \(brightness()) after \(dark)", 10) { self.brightness() > 0.7 }
        XCTAssertEqual(frames(parts), before, "choosing Light moved something on your page")

        tap("accent-mint")
        try await eventually("Mint is chosen", 10) { self.el("accent-mint").isSelected }
        XCTAssertFalse(el("accent-default").isSelected)
        XCTAssertEqual(frames(parts), before, "choosing an accent moved something on your page")

        leave()
        gone(el("settings-phone"))
        try await eventually("Projects is still in place; it was \(pageBefore) and is \(frames(page))", 5) { self.frames(page) == pageBefore }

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

        tap("mode-dark")
        try await eventually("the app is dark", 10) { self.brightness() < 0.3 }
    }

    private func launchLook(_ look: String) async throws {
        if try await broker.projectNames().isEmpty {
            _ = try await broker.project("Billing web")
            try await broker.coordinator(Scenarios.coordinator)
        }
        try await launch(appearance: look, accent: "default")
        see(el("project-row"))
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

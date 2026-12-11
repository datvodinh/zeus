import AppRules
import Testing

/// What a test launch asks of the app: the look, and the windows opened at launch.
struct TestLaunchTests {
    @Test func theLookIsDarkUnlessOneIsNamed() {
        #expect(TestLaunch.look([:]) == .dark)
        #expect(TestLaunch.look(["E2E_APPEARANCE": ""]) == .dark)
        #expect(TestLaunch.look(["E2E_APPEARANCE": "Light"]) == .dark)
        #expect(TestLaunch.look(["E2E_APPEARANCE": "light"]) == .light)
        #expect(TestLaunch.look(["E2E_APPEARANCE": "system"]) == .system)
        #expect(TestLaunch.look(["E2E_APPEARANCE": "dark"]) == .dark)
    }

    @Test func keepLeavesTheLastChoice() {
        #expect(TestLaunch.look(["E2E_APPEARANCE": "keep"]) == nil)
    }

    @Test func onlyAOneOpensAWindow() {
        #expect(TestLaunch.windows([:]).isEmpty)
        #expect(TestLaunch.windows(["E2E_SETTINGS": "1"]) == [.settings])
        #expect(TestLaunch.windows(["E2E_MENU_BAR_WINDOW": "1"]) == [.menuBar])
        #expect(TestLaunch.windows(["E2E_SETTINGS": "0", "E2E_MENU_BAR_WINDOW": "true"]).isEmpty)
    }

    @Test func bothWindowsOpenInOneOrder() {
        #expect(TestLaunch.windows(["E2E_MENU_BAR_WINDOW": "1", "E2E_SETTINGS": "1"]) == [.settings, .menuBar])
    }

    @Test func everyLookNamesAnAppearanceMode() {
        // AppearanceMode is in Tokens, out of this target's reach: the raw values are the link.
        #expect(TestLaunch.Look.allCases.map(\.rawValue) == ["system", "dark", "light"])
    }
}

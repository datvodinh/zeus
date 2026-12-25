import AppRules
import Testing

/// What a test launch asks of the app: the look, the windows opened at launch, and whether it asks for notifications.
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

    @Test func onlyAOneOpensTheDetails() {
        #expect(!TestLaunch.threadDetails([:]) && !TestLaunch.machineDetails([:]))
        #expect(!TestLaunch.threadDetails(["E2E_THREAD_DETAILS": "true"]))
        #expect(TestLaunch.threadDetails(["E2E_THREAD_DETAILS": "1"]))
        #expect(TestLaunch.machineDetails(["E2E_MACHINE_DETAILS": "1"]))
    }

    @Test func theWindowTakesTwoSides() {
        #expect(TestLaunch.window(["E2E_WINDOW": "1280x800"]).map { [$0.width, $0.height] } == [1280, 800])
        #expect(TestLaunch.window([:]) == nil && TestLaunch.window(["E2E_WINDOW": "1280"]) == nil)
    }

    @Test func bothWindowsOpenInOneOrder() {
        #expect(TestLaunch.windows(["E2E_MENU_BAR_WINDOW": "1", "E2E_SETTINGS": "1"]) == [.settings, .menuBar])
    }

    @Test func onlyAOneKeepsTheMascotStill() {
        #expect(!TestLaunch.calm([:]) && !TestLaunch.calm(["E2E_CALM": "true"]))
        #expect(TestLaunch.calm(["E2E_CALM": "1"]))
    }

    @Test func onlyAOneKeepsTheAppFromAskingForNotifications() {
        #expect(TestLaunch.asksNotifications([:]))
        #expect(TestLaunch.asksNotifications(["E2E_NO_NOTIFICATIONS": "true"]))
        #expect(!TestLaunch.asksNotifications(["E2E_NO_NOTIFICATIONS": "1"]))
    }

    @Test func everyLookNamesAnAppearanceMode() {
        // AppearanceMode is in Tokens, out of this target's reach: the raw values are the link.
        #expect(TestLaunch.Look.allCases.map(\.rawValue) == ["system", "dark", "light"])
    }
}

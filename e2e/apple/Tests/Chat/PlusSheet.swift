import XCTest

extension AppCase {
    /// iPhone and iPad: opens the message box's plus. The first time, the system asks for the photos it shows.
    func openPlus() {
        tap("composer-plus")
        #if os(iOS)
            if Stop.on { return }
            let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
            let allow = board.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Allow")).firstMatch
            if allow.waitForExistence(timeout: 4) { allow.tap() }
        #endif
        see(el("attach-sheet"))
    }
}

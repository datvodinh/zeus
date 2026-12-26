import XCTest

extension AppCase {
    /// iPhone and iPad: opens the message box's plus and lets it have the photos it shows. The system asks for them the
    /// first time, on a fresh simulator a quarter of a minute later, and XCTest would say no to it at its next tap.
    func openPlus() {
        tap("composer-plus")
        see(el("attach-sheet"))
        #if os(iOS)
            let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
            let allow = board.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Allow")).firstMatch
            let until = Date().addingTimeInterval(60)
            while !Stop.on, !el("attach-photos-strip").exists, Date() < until {
                if allow.exists { allow.tap() }
                Thread.sleep(forTimeInterval: 0.3)
            }
        #endif
    }
}

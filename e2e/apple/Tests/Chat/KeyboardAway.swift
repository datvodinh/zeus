import XCTest

extension AppCase {
    /// Whether the simulator shows the software keyboard now (it shows none with a hardware keyboard attached).
    var keyboardUp: Bool {
        #if os(iOS)
            return app.keyboards.count > 0
        #else
            return false
        #endif
    }

    /// Puts the software keyboard away as a person does: a touch on the feed, outside the message box (design
    /// system 67). That touch does nothing else, so whatever a test taps next acts on its first tap.
    func keyboardAway() {
        #if os(iOS)
            guard keyboardUp else { return }
            skipKeyboardIntro()
            guard el("chat-feed").exists || el("thread-feed").exists else { return }
            app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: app.frame.midX, dy: app.frame.height * 0.3)).tap()
            let end = Date().addingTimeInterval(4)
            while keyboardUp, Date() < end { Thread.sleep(forTimeInterval: 0.1) }
        #endif
    }
}

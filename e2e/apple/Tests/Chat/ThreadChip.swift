import XCTest

extension AppCase {
    /// Opens a thread from its chip once the chip rests inside the feed, and taps again only when the chip moved under
    /// the tap (the coordinator streaming, a new message). A tap on a still chip that opens nothing fails the test.
    func openThread(_ chip: XCUIElement, _ timeout: TimeInterval = 60, file: StaticString = #filePath, line: UInt = #line) {
        guard see(chip, timeout, file: file, line: line) else { return }
        let page = el("thread-feed")
        for _ in 0..<4 {
            let at = still(chip)
            chip.tap()
            if page.waitForExistence(timeout: 3) || !chip.exists { break }
            let now = chip.frame
            if now == at {
                XCTFail("tapped the thread chip at \(at) and no thread opened; on screen: \(screen())", file: file, line: line)
                return
            }
        }
        see(page, 30, file: file, line: line)
    }

    /// The feed a person can see: under the bar, above the message box or the question in its place.
    func feedBand() -> ClosedRange<CGFloat> {
        let window = app.windows.firstMatch.frame
        let bar = app.navigationBars.firstMatch
        let dock = [el("composer"), asking()].first { $0.exists }
        let top = bar.exists ? bar.frame.maxY : window.minY
        return top...max(top, dock?.frame.minY ?? window.maxY)
    }

    /// Waits until the chip is inside the feed and has stopped moving (two reads the same); returns where it is.
    @discardableResult
    func still(_ chip: XCUIElement) -> CGRect {
        var last = chip.frame
        var end = Date().addingTimeInterval(8)
        let limit = Date().addingTimeInterval(40)
        while !Stop.on, Date() < min(end, limit) {
            let band = feedBand()
            let inside = last.minY >= band.lowerBound && last.maxY <= band.upperBound
            if !inside { reveal(last, in: band) }
            Thread.sleep(forTimeInterval: 0.3)
            let now = chip.frame
            if inside, now == last { return now }
            // A chip far down a long chat takes several drags, and a slow simulator fits two in the time: each drag
            // that moved the chip buys the next.
            if now != last { end = Date().addingTimeInterval(8) }
            last = now
        }
        return last
    }

    /// Drags the feed so a chip above or below it comes to its middle.
    private func reveal(_ frame: CGRect, in band: ClosedRange<CGFloat>) {
        let height = band.upperBound - band.lowerBound
        let middle = band.lowerBound + height / 2
        dragFeed(by: max(-height * 0.4, min(height * 0.4, middle - frame.midY)))
    }

    /// Drags the chat's feed down (or up, when negative) by this much, from its right edge where no control sits.
    func dragFeed(by distance: CGFloat) {
        #if os(iOS)
            let band = feedBand()
            let x = app.windows.firstMatch.frame.maxX - 6
            let from = app.coordinate(withNormalizedOffset: .zero)
                .withOffset(CGVector(dx: x, dy: (band.lowerBound + band.upperBound) / 2))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: distance)), withVelocity: .slow, thenHoldForDuration: 0.3)
        #endif
    }
}

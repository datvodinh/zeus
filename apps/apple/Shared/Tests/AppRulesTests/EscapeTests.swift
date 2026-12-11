import AppRules
import Testing

/// What one press of Escape closes on the desk: the palette, then the live frame, then the pane, then nothing.
struct EscapeTests {
    @Test func thePaletteClosesFirst() {
        #expect(EscapeStep.next(searching: true, frame: "t1", pane: true, pages: [.thread("t1")]) == .palette)
        #expect(EscapeStep.next(searching: true, frame: nil, pane: false, pages: []) == .palette)
    }

    @Test func theFrameClosesBeforeThePane() {
        #expect(EscapeStep.next(searching: false, frame: "t1", pane: true, pages: [.thread("t1")]) == .frame)
        #expect(EscapeStep.next(searching: false, frame: nil, pane: true, pages: [.thread("t1")]) == .pane)
    }

    @Test func aFrameCountsOnlyOnTheThreadOnTopOfAShownPane() {
        // The thread was left: its frame is not on screen, so Escape goes to the pane.
        #expect(EscapeStep.next(searching: false, frame: "t1", pane: true, pages: []) == .pane)
        #expect(EscapeStep.next(searching: false, frame: "t1", pane: true, pages: [.thread("t2")]) == .pane)
        #expect(EscapeStep.next(searching: false, frame: "t1", pane: true, pages: [.thread("t1"), .approval("a")]) == .pane)
        #expect(EscapeStep.next(searching: false, frame: "t1", pane: false, pages: [.thread("t1")]) == .nothing)
    }

    @Test func withNothingOpenEscapeDoesNothing() {
        #expect(EscapeStep.next(searching: false, frame: nil, pane: false, pages: []) == .nothing)
        #expect(EscapeStep.next(searching: false, frame: nil, pane: false, pages: [.thread("t1")]) == .nothing)
    }

    @Test func pressingUntilNothingClosesEachOnceInOrder() {
        var searching = true
        var frame: String? = "t1"
        var pane = true
        var pages: [Route] = [.thread("t1")]
        var seen: [EscapeStep] = []
        for _ in 0..<5 {
            let step = EscapeStep.next(searching: searching, frame: frame, pane: pane, pages: pages)
            seen.append(step)
            switch step {
            case .palette: searching = false
            case .frame: frame = nil
            case .pane:
                pane = false
                pages = []
            case .nothing: break
            }
        }
        #expect(seen == [.palette, .frame, .pane, .nothing, .nothing])
    }
}

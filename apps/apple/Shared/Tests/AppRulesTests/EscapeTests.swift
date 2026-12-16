import AppRules
import Testing

/// What one press of Escape closes on the desk: the palette, then a filled artifact, then the live frame, then the
/// pane, then nothing.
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

    @Test func aFilledArtifactGoesBackToThePaneFirst() {
        let a = Route.artifact("p1", "q4-plan")
        #expect(EscapeStep.next(searching: false, filled: a, frame: nil, pane: true, pages: [a]) == .fill)
        #expect(EscapeStep.next(searching: true, filled: a, frame: nil, pane: true, pages: [a]) == .palette)
        // Left for another page, or with the pane closed, it is not on screen.
        #expect(EscapeStep.next(searching: false, filled: a, frame: nil, pane: true, pages: [a, .artifacts("p1")]) == .pane)
        #expect(EscapeStep.next(searching: false, filled: a, frame: nil, pane: false, pages: [a]) == .nothing)
    }

    @Test func withNothingOpenEscapeDoesNothing() {
        #expect(EscapeStep.next(searching: false, frame: nil, pane: false, pages: []) == .nothing)
        #expect(EscapeStep.next(searching: false, frame: nil, pane: false, pages: [.thread("t1")]) == .nothing)
    }

    @Test func pressingUntilNothingClosesEachOnceInOrder() {
        var searching = true
        var filled: Route? = .artifact("p1", "q4-plan")
        var frame: String? = "t1"
        var pane = true
        var pages: [Route] = [.thread("t1"), .artifact("p1", "q4-plan")]
        var seen: [EscapeStep] = []
        for _ in 0..<5 {
            let step = EscapeStep.next(searching: searching, filled: filled, frame: frame, pane: pane, pages: pages)
            seen.append(step)
            switch step {
            case .palette: searching = false
            case .fill: filled = nil
            case .frame: frame = nil
            case .pane:
                pane = false
                pages = []
            case .nothing: break
            }
        }
        #expect(seen == [.palette, .fill, .pane, .nothing, .nothing])
    }
}

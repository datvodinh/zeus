import AppRules
import Testing

private final class Screen<Pointer: Equatable> {
    var rest = PointerRest<Pointer, Double>(pause: 0.2)
    var x = 40.0
    private(set) var drawn: [Pointer] = []

    func asks(_ pointer: Pointer, now: Double) {
        if rest.draws(pointer, at: x, now: now) { drawn.append(pointer) }
    }

    func rests(now: Double) {
        guard rest.left(now: now) == 0, let waiting = rest.rested() else { return }
        asks(waiting, now: now)
    }
}

struct PointerRestTests {
    @Test func theSamePointerAtTheSameSpotIsDrawnOnce() {
        let screen = Screen<String>()
        screen.asks("arrow", now: 0)
        screen.asks("arrow", now: 1)
        #expect(screen.drawn == ["arrow"])
        screen.asks("text", now: 1)
        #expect(screen.drawn == ["arrow", "text"])
        screen.x += 1
        screen.asks("text", now: 1)
        #expect(screen.drawn == ["arrow", "text", "text"], "it came by another window, which may have changed it")
    }

    @Test func aPageThatMovesLeavesThePointerAlone() {
        let screen = Screen<String>()
        screen.asks("arrow", now: 0)
        screen.rest.moved(now: 1)
        screen.asks("text", now: 1)
        screen.asks("arrow", now: 1.1)
        screen.rest.moved(now: 1.15)
        screen.asks("text", now: 1.3)
        screen.rests(now: 1.3)
        #expect(screen.drawn == ["arrow"])
        #expect(abs(screen.rest.left(now: 1.3) - 0.05) < 0.001)
        screen.rests(now: 1.4)
        #expect(screen.drawn == ["arrow", "text"])
    }

    @Test func whatIsAskedForAtRestCountsMore() {
        let screen = Screen<String>()
        screen.rest.moved(now: 1)
        screen.asks("arrow", now: 1.1)
        screen.asks("text", now: 1.3)
        screen.rests(now: 1.35)
        #expect(screen.drawn == ["text"])
    }

    @Test func afterAnotherAppItIsDrawnAgain() {
        let screen = Screen<String>()
        screen.asks("arrow", now: 0)
        screen.rest.forgets()
        screen.asks("arrow", now: 1)
        #expect(screen.drawn == ["arrow", "arrow"])
    }
}

struct PointerRestPropertyTests {
    @Test func aPageAtRestShowsWhatWasAskedForLast() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let screen = Screen<Int>()
            var asked: Int?
            var now = 0.0
            var still = 0.0
            for _ in 0..<80 {
                now += Double(rng.next(12)) / 100
                screen.rests(now: now)
                let before = screen.drawn
                switch rng.next(4) {
                case 0:
                    screen.rest.moved(now: now)
                    still = now + 0.2
                case 1: screen.x += 1
                default:
                    let pointer = rng.next(3)
                    asked = pointer
                    screen.asks(pointer, now: now)
                }
                if now < still {
                    try #require(screen.drawn == before, "seed \(seed), at \(now): nothing is drawn while a page moves")
                } else {
                    try #require(screen.drawn.last == asked, "seed \(seed), at \(now): the pointer fits what lies under it")
                }
            }
        }
    }
}

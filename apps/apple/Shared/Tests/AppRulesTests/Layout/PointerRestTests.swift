import AppRules
import Testing

/// A window with something under the pointer, which asks for its shape when the app looks or the pointer moves.
private final class Screen<Pointer: Equatable> {
    var rest = PointerRest<Pointer, Double>(pause: 0.2)
    var x = 40.0
    var under: Pointer
    /// What the look itself makes of it, as a row whose words can be selected once the pointer has found it.
    var wakes: Pointer?
    private(set) var drawn: [Pointer] = []

    init(under: Pointer) { self.under = under }

    func asks(_ pointer: Pointer, down: Bool = false, now: Double) {
        if rest.draws(pointer, at: x, down: down, now: now) { drawn.append(pointer) }
    }

    /// What the app does from now on: it waits, looks, and draws what was asked for.
    func goesOn(from: Double, to: Double) {
        var now = from
        while now < to {
            if rest.left(now: now) > 0 {
                now += rest.left(now: now) + 0.0001
            } else if rest.looks(now: now) {
                asks(under, now: now + 0.005)
                guard let next = wakes else { continue }
                (under, wakes) = (next, nil)
                rest.changes(now: now + 0.005)
            } else {
                if let asked = rest.asked() { asks(asked, now: now) }
                return
            }
        }
    }
}

struct PointerRestTests {
    @Test func theSamePointerAtTheSameSpotIsDrawnOnce() {
        let screen = Screen(under: "arrow")
        screen.asks("arrow", now: 0)
        screen.asks("arrow", now: 1)
        #expect(screen.drawn == ["arrow"])
        screen.asks("text", now: 1)
        #expect(screen.drawn == ["arrow", "text"])
        screen.x += 1
        screen.asks("text", now: 1)
        #expect(screen.drawn == ["arrow", "text", "text"], "it came by another window, which may have changed it")
    }

    @Test func anEdgeThatIsDraggedDrawsItsPointerOnce() {
        let screen = Screen(under: "edge")
        for step in 0..<9 {
            screen.x += 2
            screen.asks("edge", down: true, now: Double(step) / 120)
        }
        #expect(screen.drawn == ["edge"])
        screen.asks("end", down: true, now: 1)
        screen.x += 2
        screen.asks("edge", now: 2)
        #expect(screen.drawn == ["edge", "end", "edge"], "the edge goes no further, and then you let go")
    }

    @Test func aPageThatMovesLeavesThePointerAlone() {
        let screen = Screen(under: "arrow")
        screen.asks("arrow", now: 0)
        screen.rest.moved(now: 1)
        screen.under = "text"
        screen.asks("link", now: 1.1)
        screen.rest.moved(now: 1.15)
        screen.goesOn(from: 1.15, to: 1.3)
        #expect(screen.drawn == ["arrow"])
        #expect(abs(screen.rest.left(now: 1.3) - 0.05) < 0.001)
        screen.goesOn(from: 1.3, to: 1.4)
        #expect(screen.drawn == ["arrow", "text"], "nobody had asked for it, so the app looked")
    }

    @Test func aPageThatSaysItRestsIsLookedAtInTheNextFrame() {
        let screen = Screen(under: "text")
        screen.rest.moved(now: 1)
        screen.rest.stopped(now: 1.08)
        screen.goesOn(from: 1.08, to: 1.13)
        #expect(screen.drawn == ["text"])
        screen.rest.stopped(now: 2)
        let looks = screen.rest.looks(now: 2)
        #expect(!looks, "it had not moved")
    }

    @Test func whatTheLookItselfChangesIsDrawnOnce() {
        let screen = Screen(under: "arrow")
        screen.asks("text", now: 0)
        screen.rest.moved(now: 1)
        screen.wakes = "text"
        screen.goesOn(from: 1, to: 2)
        #expect(screen.drawn == ["text"], "no arrow in between")
        screen.wakes = "link"
        screen.rest.changes(now: 3)
        screen.goesOn(from: 3, to: 4)
        #expect(screen.drawn == ["text", "link"])
    }

    @Test func whatIsAskedForAtRestCountsMore() {
        let screen = Screen(under: "arrow")
        screen.rest.moved(now: 1)
        screen.asks("arrow", now: 1.1)
        screen.asks("text", now: 1.3)
        let asked = screen.rest.asked()
        #expect(asked == nil)
        #expect(screen.drawn == ["text"])
    }

    @Test func afterAnotherAppItIsDrawnAgain() {
        let screen = Screen(under: "arrow")
        screen.asks("arrow", now: 0)
        screen.rest.forgets()
        screen.asks("arrow", now: 1)
        #expect(screen.drawn == ["arrow", "arrow"])
    }
}

struct PointerRestPropertyTests {
    @Test func aPageAtRestShowsWhatLiesUnderThePointer() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let screen = Screen(under: 0)
            var (now, still, settled) = (0.0, 0.0, 0.0)
            var shown = screen.drawn
            for _ in 0..<80 {
                switch rng.next(4) {
                case 0:
                    screen.under = rng.next(3)
                    screen.wakes = rng.next(2) == 0 ? rng.next(3) : nil
                    screen.rest.moved(now: now)
                    if now >= still { shown = screen.drawn }
                    (still, settled) = (now + 0.2, now + 0.3)
                case 1:
                    screen.rest.stopped(now: now)
                    if now < still { still = now + 0.017 }
                    settled = now + 0.12
                case 2:
                    screen.x += 1
                    screen.asks(screen.under, now: now)
                    if now >= still { shown = screen.drawn }
                default: break
                }
                let next = now + Double(rng.next(12)) / 100
                screen.goesOn(from: now, to: next)
                now = next
                if now < still {
                    try #require(screen.drawn == shown, "seed \(seed), at \(now): nothing is drawn while a page moves")
                } else if now > settled {
                    try #require(screen.drawn.last ?? 0 == screen.under, "seed \(seed), at \(now): the pointer fits what lies under it")
                }
                try #require(screen.drawn.count <= shown.count + 1, "seed \(seed), at \(now): it changes once when a page has come to rest")
            }
        }
    }
}

import AppRules
import Testing

struct PageTurnsTests {
    @Test func aPageWithRoomBesideItsMiddleOnlyMoves() {
        let turns = PageTurns(widest: 776)
        #expect(turns.stand(page: 1000, room: 900) == .moves)
        #expect(turns.stand(page: 900, room: 1000) == .moves)
        #expect(turns.stand(page: 900, room: 770) == .laidOut)
        #expect(turns.stand(page: 770, room: 900) == .laidOut)
        #expect(turns.stand(page: 900, room: 900) == .laidOut)
    }

    @Test func twoPagesSideBySideTakeTurns() {
        var (chat, thread) = (PageTurns(widest: 776), PageTurns(second: true))
        var stands: [[PageTurns.Stand]] = []
        for step in 0..<5 {
            chat.steps(now: Double(step) / 120, fast: true)
            thread.steps(now: Double(step) / 120, fast: true)
            stands.append([chat.stand(page: 604, room: 600), thread.stand(page: 500, room: 504)])
        }
        #expect(stands == [[.laidOut, .laidOut], [.waits, .laidOut], [.laidOut, .waits], [.waits, .laidOut], [.laidOut, .waits]])
    }

    @Test func nothingWaitsWhenThereIsTimeForBoth() {
        var turns = PageTurns(widest: 776)
        for step in 0..<6 {
            turns.steps(now: Double(step) / 60, fast: false)
            #expect(turns.stand(page: 604, room: 600) == .laidOut)
        }
        for step in 0..<6 {
            turns.steps(now: 10 + Double(step) * 0.1, fast: true)
            #expect(turns.stand(page: 604, room: 600) == .laidOut)
        }
    }

    @Test func aNewPageIsLaidOut() {
        var turns = PageTurns()
        for step in 0..<4 { turns.steps(now: Double(step) / 120, fast: true) }
        #expect(turns.stand(page: 0, room: 600) == .laidOut)
    }
}

struct PageTurnsPropertyTests {
    /// The rooms of a chat and a thread. The edge between them moves, or one of them alone gets another width.
    @Test func noPageIsMoreThanOneStepBehind() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let (fast, between) = (rng.next(4) > 0, rng.next(2) == 0)
            let widest = Double(rng.pick([400, 600, 776]))
            var turns = [PageTurns(widest: widest), PageTurns(second: true)]
            var (rooms, pages, behind) = ([700.0, 500.0], [700.0, 500.0], [0, 0])
            var now = 0.0
            for _ in 0..<60 {
                now += rng.pick([0.004, 0.008, 0.017, 0.049, 0.06, 0.2])
                let way = Double(rng.pick([-20, -8, -4, -1, 1, 4, 8, 20]))
                var waiting = 0
                for at in between ? [0, 1] : [rng.next(2)] {
                    let before = rooms[at]
                    rooms[at] += at == 0 ? way : -way
                    turns[at].steps(now: now, fast: fast)
                    switch turns[at].stand(page: pages[at], room: rooms[at]) {
                    case .laidOut: (pages[at], behind[at]) = (rooms[at], 0)
                    case .moves: try #require(min(pages[at], rooms[at]) >= widest, "seed \(seed): something on the page is cut off")
                    case .waits:
                        waiting += 1
                        behind[at] += 1
                        try #require(fast, "seed \(seed): there was time for both")
                        try #require(behind[at] == 1 && pages[at] == before, "seed \(seed): the page is more than one step behind")
                    }
                }
                try #require(waiting < 2, "seed \(seed): both pages wait at once")
            }
        }
    }
}

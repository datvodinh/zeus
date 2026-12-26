import AppRules
import Testing

struct ReadyPagesTests {
    private let all = ["a", "b", "c", "d"]

    private func ids(_ ready: ReadyPages<String>) -> [String] { ready.pages.map(\.id) }

    @Test func aPageYouHadOpenStandsReadyWhenYouGoBack() {
        var ready = ReadyPages<String>(behind: 2)
        ready.turn(to: "a", at: 0, of: all)
        #expect(!ready.stood)
        ready.turn(to: "b", at: 1, of: all)
        #expect(!ready.stood)
        ready.turn(to: "a", at: 2, of: all)
        #expect(ready.stood)
        #expect(ids(ready) == ["a", "b"], "no page moves")
        #expect(ready.pages.map(\.turn) == [0, 1], "and none is built again")
    }

    @Test func theOneYouSawLongestAgoGoesFirst() {
        var ready = ReadyPages<String>(behind: 2)
        for (turn, id) in ["a", "b", "a", "c", "d"].enumerated() { ready.turn(to: id, at: turn, of: all) }
        #expect(ids(ready) == ["a", "c", "d"])
    }

    @Test func theChatsWaitBehindAnotherTab() {
        var ready = ReadyPages<String>(behind: 2)
        ready.turn(to: "a", at: 0, of: all)
        ready.turn(to: "b", at: 1, of: all)
        ready.turn(to: nil, at: 2, of: all)
        #expect(ids(ready) == ["a", "b"])
        #expect(!ready.stood, "the page of a tab is built when you open it")
        ready.turn(to: "b", at: 3, of: all)
        #expect(ready.stood)
    }

    @Test func aProjectThatIsGoneTakesItsPageAlong() {
        var ready = ReadyPages<String>(behind: 3)
        for (turn, id) in ["a", "b", "c"].enumerated() { ready.turn(to: id, at: turn, of: all) }
        ready.turn(to: "c", at: 3, of: ["b", "c"])
        #expect(ids(ready) == ["b", "c"])
    }

    @Test func theSamePageAgainChangesNothing() {
        var ready = ReadyPages<String>(behind: 2)
        ready.turn(to: "a", at: 0, of: all)
        ready.turn(to: "b", at: 1, of: all)
        ready.turn(to: "a", at: 2, of: all)
        ready.turn(to: "a", at: 2, of: all)
        #expect(ready.stood, "a second reading of the same turn does not make it a new page")
    }

    @Test func aPageBuiltAheadTakesNoOthersPlace() {
        var ready = ReadyPages<String>(behind: 2)
        ready.turn(to: "a", at: 0, of: all)
        ready.readies("b", at: 0)
        ready.readies("c", at: 0)
        ready.readies("d", at: 0)
        #expect(ids(ready) == ["a", "b", "c"])
        ready.turn(to: "c", at: 1, of: all)
        #expect(ready.stood)
        ready.turn(to: "d", at: 2, of: all)
        #expect(ids(ready) == ["a", "c", "d"], "the one you never saw leaves before the ones you did")
    }

    @Test func withNothingBehindOnlyThePageYouSeeIsBuilt() {
        var ready = ReadyPages<String>(behind: 0)
        ready.turn(to: "a", at: 0, of: all)
        ready.readies("b", at: 0)
        #expect(ids(ready) == ["a"])
        ready.turn(to: "b", at: 1, of: all)
        #expect(ids(ready) == ["b"])
        ready.turn(to: nil, at: 2, of: all)
        #expect(ids(ready).isEmpty)
        ready.turn(to: "b", at: 3, of: all)
        #expect(!ready.stood)
    }
}

struct ReadyPagesPropertyTests {
    @Test func whateverYouOpenNoPageMovesAndTheOnesYouSawLastStay() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let behind = rng.next(5)
            var ready = ReadyPages<Int>(behind: behind)
            var projects = Array(0..<8)
            var shown: Int?
            var saw: [Int: Int] = [:]
            for turn in 0..<60 {
                if rng.next(12) == 0, projects.count > 1 { projects.remove(at: rng.next(projects.count)) }
                if rng.next(6) == 0 { ready.readies(rng.pick(projects), at: turn) }
                let there = ready.pages.filter { projects.contains($0.id) }
                let id = rng.next(6) == 0 ? nil : rng.pick(projects)
                ready.turn(to: id, at: turn, of: projects)
                let at = Comment(rawValue: "seed \(seed), turn \(turn)")
                if id != shown { try #require(ready.stood == there.contains { $0.id == id }, at) }
                shown = id
                if let id { saw[id] = turn }
                let now = ready.pages
                try #require(now.contains { $0.id == id } == (id != nil), at)
                try #require(Set(now.map(\.id)).count == now.count, at)
                try #require(now.filter { $0.id != id || there.contains($0) } == there.filter(now.contains), at)
                let hidden = now.filter { $0.id != id }
                let could = there.filter { $0.id != id }
                try #require(hidden.count == min(behind, could.count), at)
                let gone = could.filter { !hidden.contains($0) }.map { saw[$0.id] ?? -1 }
                try #require(gone.allSatisfy { left in hidden.allSatisfy { left <= saw[$0.id] ?? -1 } }, at)
            }
        }
    }
}

import Testing

@testable import AppRules

struct ViewKeyTests {
    @Test func aPullRequestComesOnTheStreamOfItsThreadAlone() {
        let changed: Set = [Streams.thread("t1")]
        #expect(ViewKey.pulls("p1").isOld(after: changed, project: nil))
        #expect(ViewKey.pulls("p1").isOld(after: [Streams.chat("p1")], project: nil))
        #expect(!ViewKey.pulls("p1").isOld(after: [Streams.inbox, Streams.chat("p2")], project: nil))
    }

    @Test func whatIsLongToBuildStaysWhileAThreadWorks() {
        let changed: Set = [Streams.thread("t1")]
        #expect(!ViewKey.chat("p1").isOld(after: changed, project: nil))
        #expect(!ViewKey.steps("t2").isOld(after: changed, project: nil))
        #expect(!ViewKey.thread("t2").isOld(after: changed, project: "p1"))
        #expect(ViewKey.thread("t2").isOld(after: changed, project: nil), "nothing says yet whose thread it is")
    }
}

/// Two projects with two threads each, as the core holds them, and the streams on which each change is told.
private struct World {
    var said = [0, 0]
    var pulls = [0, 0]
    var records = [0, 0, 0, 0]
    var steps = [0, 0, 0, 0]

    static let keys = (0..<2).flatMap { [ViewKey.chat("\($0)"), .threads("\($0)"), .pulls("\($0)")] } + (0..<4).flatMap { [.thread("\($0)"), .steps("\($0)")] }

    mutating func changes(_ rng: inout SplitMix) -> Set<String> {
        let thread = rng.next(4)
        let project = thread / 2
        let (chat, own) = (Streams.chat("\(project)"), Streams.thread("\(thread)"))
        switch rng.next(5) {
        case 0:
            said[project] += 1
            return [chat]
        case 1:
            steps[thread] += 1
            return [own]
        case 2:
            records[thread] += 1
            return [chat, own]
        case 3:
            pulls[project] += 1
            return [own]
        default:
            pulls[project] += 1
            return [chat]
        }
    }

    func view(_ key: ViewKey) -> [Int] {
        switch key {
        case .chat(let id): [said[at(id)]] + mine(id)
        case .threads(let id): mine(id)
        case .pulls(let id): [pulls[at(id)]]
        case .thread(let id): [records[at(id)], steps[at(id)]]
        case .steps(let id): [steps[at(id)]]
        }
    }

    func project(_ key: ViewKey) -> String? { if case .thread(let id) = key { "\(at(id) / 2)" } else { nil } }

    private func at(_ id: String) -> Int { Int(id) ?? 0 }
    private func mine(_ project: String) -> [Int] { Array(records[(at(project) * 2)...].prefix(2)) }
}

struct ViewKeyPropertyTests {
    @Test func aPageReadsWhatTheCoreHoldsWhicheverStreamToldIt() throws {
        for seed in 1...UInt64(500) {
            var rng = SplitMix(seed)
            var world = World()
            var reads = Reads<ViewKey, [Int]>()
            for step in 0..<60 {
                if rng.next(2) == 0 {
                    var changed: Set<String> = []
                    for _ in 0...rng.next(3) { changed.formUnion(world.changes(&rng)) }
                    let due = reads.due { key, _ in key.isOld(after: changed, project: world.project(key)) }
                    reads.take(Dictionary(uniqueKeysWithValues: due.map { ($0, world.view($0)) }))
                }
                let key = rng.pick(World.keys)
                let read = reads.value(key) { world.view($0) }
                try #require(read == world.view(key), "seed \(seed), step \(step): \(key) is as it was before")
            }
        }
    }
}

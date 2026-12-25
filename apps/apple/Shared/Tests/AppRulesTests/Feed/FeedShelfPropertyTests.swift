import AppRules
import Testing

/// On the first way up through a long chat the page jumped back by up to 180 points: a lazy stack guessed the heights of
/// the older rows and corrected itself while the page moved. Whatever the rows really take and whoever comes and goes
/// above the screen, the rows on screen are drawn, stand under each other without a hole and stay where they are.
struct FeedShelfPropertyTests {
    private static let runs = 1_000

    private struct Page {
        let gap = 14.0
        var rng: SplitMix
        var shelf: FeedShelf<Int>
        var real: [Int: Double] = [:]
        var y = 0.0
        var tall: Double
        var fresh = 0

        init(_ seed: UInt64) {
            rng = SplitMix(seed)
            shelf = FeedShelf(gap: gap)
            tall = Double(300 + rng.next(1_200))
            comes((0..<rng.next(120)).map { _ in new() })
            shelf.widens(to: 700)
            y = shelf.room - tall
        }

        mutating func new() -> Int {
            fresh += 1
            real[fresh] = Double(rng.next(4) == 0 ? rng.next(9_000) : rng.next(1_600)) / 8
            return fresh
        }

        var sight: FeedShelf<Int>.Sight { .init(low: shelf.room - y - tall, high: shelf.room - y) }

        /// The rows that show, by where they stand on screen.
        var onScreen: [Int: Double] {
            var out: [Int: Double] = [:]
            for at in shelf.ids.indices {
                let top = shelf.top(at) - y
                let end = (at + 1 < shelf.ids.count ? shelf.top(at + 1) - gap : shelf.room) - y
                if top < tall, end > 0 { out[shelf.ids[at]] = top }
            }
            return out
        }

        func high(_ at: Int) -> Double { real[shelf.ids[at]] ?? 0 }

        mutating func comes(_ ids: [Int]) {
            let guess = { 40 + Double(ids[$0] % 7) * 30 }
            shelf.takes(ids, guess: guess)
        }

        mutating func lays() { shelf.learns(shelf.drawn.map { (at: $0, high: high($0)) }) }

        mutating func sees() {
            repeat {
                shelf.holds(sight)
                lays()
            } while shelf.draws(sight, ahead: tall)
        }
    }

    @Test func whatIsOnScreenIsDrawnAndStaysWhereItIs() throws {
        for seed in 1...UInt64(Self.runs) {
            var page = Page(seed)
            page.sees()
            for step in 0..<40 {
                let was = page.onScreen
                switch page.rng.next(6) {
                case 0:
                    let by = Double(page.rng.next(2_400)) - 1_600
                    page.y += by
                    page.sees()
                    guard abs(by) <= page.tall else { continue }
                    let now = page.onScreen
                    for (id, top) in was { if let at = now[id] { try #require(at == top - by, "seed \(seed), step \(step): \(id) moved on its own") } }
                    continue
                case 1:
                    if let at = page.shelf.unsure(within: 400) { page.shelf.learns([(at: at, high: page.high(at))]) }
                case 2:
                    let hidden = page.shelf.ids.filter { was[$0] == nil }
                    if !hidden.isEmpty { page.real[hidden[page.rng.next(hidden.count)]] = Double(page.rng.next(400)) }
                    page.lays()
                case 3:
                    let first = page.shelf.ids.firstIndex { was[$0] != nil } ?? page.shelf.ids.count
                    var ids = page.shelf.ids
                    ids.insert(page.new(), at: page.rng.next(first + 1))
                    page.comes(ids)
                    page.lays()
                case 4:
                    page.comes(page.shelf.ids.filter { was[$0] != nil || page.rng.next(9) > 0 })
                    page.lays()
                default:
                    page.comes(page.shelf.ids + [page.new()])
                    page.lays()
                }
                let now = page.onScreen
                for (id, top) in was { try #require(now[id] == top, "seed \(seed), step \(step): \(id) went from \(top) to \(now[id] ?? .nan)") }
                page.sees()
            }
            try Self.holds(page, seed)
        }
    }

    private static func holds(_ page: Page, _ seed: UInt64) throws {
        var page = page
        page.sees()
        for (id, _) in page.onScreen {
            let at = try #require(page.shelf.ids.firstIndex(of: id))
            try #require(page.shelf.drawn.contains(at), "seed \(seed): \(id) shows and is not drawn")
            try #require(page.shelf.isSure(at), "seed \(seed): \(id) stands on a guess")
            guard at + 1 < page.shelf.ids.count else { continue }
            try #require(page.shelf.top(at + 1) == page.shelf.top(at) + page.high(at) + page.gap, "seed \(seed): a hole under \(id)")
        }
        page.shelf.settles()
        try #require(page.shelf.slack == 0, "seed \(seed)")
        if !page.shelf.ids.isEmpty { try #require(page.shelf.top(0) == 0, "seed \(seed): the first row is not at the top") }
    }
}

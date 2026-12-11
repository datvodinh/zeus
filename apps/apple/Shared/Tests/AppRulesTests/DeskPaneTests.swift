import AppRules
import Testing

/// An iPad that changes width moves between the iPhone's Projects stack and the desk's chat and pane, and keeps the
/// page you were on.
struct DeskPaneTests {
    @Test func aPhoneStackOpensOnTheDesk() {
        #expect(DeskPane(phone: []) == DeskPane(project: nil, open: false, pages: []))
        #expect(DeskPane(phone: [.chat("a")]) == DeskPane(project: "a", open: false, pages: []))
        #expect(DeskPane(phone: [.chat("a"), .overview("a")]) == DeskPane(project: "a", open: true, pages: []))
        #expect(
            DeskPane(phone: [.chat("a"), .overview("a"), .thread("t")])
                == DeskPane(project: "a", open: true, pages: [.thread("t")]))
        #expect(DeskPane(phone: [.chat("a"), .thread("t")]) == DeskPane(project: "a", open: true, pages: [.thread("t")]))
        #expect(DeskPane(phone: [.thread("t")]) == DeskPane(project: nil, open: true, pages: [.thread("t")]))
    }

    @Test func theLastChatWins() {
        let stack: [Route] = [.chat("a"), .overview("a"), .thread("t"), .chat("b")]
        #expect(DeskPane(phone: stack) == DeskPane(project: "b", open: false, pages: []))
    }

    @Test func theDeskBecomesAPhoneStack() {
        #expect(DeskPane(project: "a", open: false, pages: []).phone == [.chat("a")])
        #expect(DeskPane(project: "a", open: true, pages: []).phone == [.chat("a"), .overview("a")])
        #expect(
            DeskPane(project: "a", open: true, pages: [.thread("t")]).phone == [.chat("a"), .overview("a"), .thread("t")])
        #expect(DeskPane(project: nil, open: false, pages: []).phone.isEmpty)
        #expect(DeskPane(project: nil, open: true, pages: [.thread("t")]).phone == [.thread("t")])
    }

    @Test func aClosedPaneDropsItsPages() {
        #expect(DeskPane(project: "a", open: false, pages: [.thread("t")]).phone == [.chat("a")])
    }

    private static let pages: [Route] = [
        .thread("t"), .thread("u"), .newThread("a"), .files("a", "/"), .change(.work(thread: "t")), .schedule("a", "s"),
        .machine("m")
    ]
    private static let anchors: [Route] = [.chat("a"), .chat("b"), .overview("a"), .overview("b")]

    @Test func phoneToDeskAndBackKeepsThePageOnTop() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let stack = (0..<rng.next(7)).map { _ in rng.next(3) == 0 ? rng.pick(Self.anchors) : rng.pick(Self.pages) }
            let desk = DeskPane(phone: stack)
            let back = desk.phone
            try #require(back.last == stack.last, "seed \(seed): \(stack) came back as \(back)")
            try #require(Stacks.barHidden(back) == Stacks.barHidden(stack), "seed \(seed): the bar as before")
            try #require(DeskPane(phone: back) == desk, "seed \(seed): a second move changes nothing")
        }
    }

    @Test func deskToPhoneAndBackIsTheSameDesk() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let project = rng.next(4) == 0 ? nil : rng.pick(["a", "b"])
            var open = rng.next(2) == 0
            let pages = open ? (0..<rng.next(4)).map { _ in rng.pick(Self.pages) } : []
            // With no project the pane is open exactly while it has a page: there is no Overview to show.
            if project == nil { open = !pages.isEmpty }
            let desk = DeskPane(project: project, open: open, pages: pages)
            try #require(DeskPane(phone: desk.phone) == desk, "seed \(seed): \(desk)")
        }
    }
}

/// A seeded generator (SplitMix64), so a failing seed replays the same stacks.
private struct SplitMix {
    private var state: UInt64

    init(_ seed: UInt64) { state = seed }

    mutating func next() -> UInt64 {
        state &+= 0x9E37_79B9_7F4A_7C15
        var z = state
        z = (z ^ (z >> 30)) &* 0xBF58_476D_1CE4_E5B9
        z = (z ^ (z >> 27)) &* 0x94D0_49BB_1331_11EB
        return z ^ (z >> 31)
    }

    mutating func next(_ bound: Int) -> Int { Int(next() % UInt64(bound)) }

    mutating func pick<T>(_ xs: [T]) -> T { xs[next(xs.count)] }
}

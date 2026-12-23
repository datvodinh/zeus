import AppRules
import Testing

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

    @Test func aClosedPaneDropsItsPages() {
        #expect(DeskPane(project: "a", open: false, pages: [.thread("t")]).phone == [.chat("a")])
    }

    private static let pages: [Route] = [
        .thread("t"), .thread("u"), .newThread("a"), .files("a", "/"), .change(.work(thread: "t")), .schedule("a", "s"), .machine("m")
    ]
    private static let anchors: [Route] = [.chat("a"), .chat("b"), .overview("a"), .overview("b")]

    @Test func phoneToDeskAndBackKeepsThePageOnTop() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let stack = (0..<rng.next(7)).map { _ in rng.next(3) == 0 ? rng.pick(Self.anchors) : rng.pick(Self.pages) }
            let desk = DeskPane(phone: stack)
            let back = desk.phone
            try #require(back.last == stack.last, "seed \(seed): \(stack) came back as \(back)")
            try #require(DeskPane(phone: back) == desk, "seed \(seed): a second move changes nothing")
        }
    }

    @Test func deskToPhoneAndBackIsTheSameDesk() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            let project = rng.next(4) == 0 ? nil : rng.pick(["a", "b"])
            var open = rng.next(2) == 0
            let pages = open ? (0..<rng.next(4)).map { _ in rng.pick(Self.pages) } : []
            if project == nil { open = !pages.isEmpty }
            let desk = DeskPane(project: project, open: open, pages: pages)
            try #require(DeskPane(phone: desk.phone) == desk, "seed \(seed): \(desk)")
        }
    }
}

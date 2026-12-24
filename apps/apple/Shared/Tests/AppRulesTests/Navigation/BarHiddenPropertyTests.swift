import AppRules
import Testing

struct BarHiddenPropertyTests {
    private static let routes: [Route] = [
        .chat("p"), .thread("t"), .overview("p"), .newThread("p"), .desktop("d"), .change(.work(thread: "t")), .files("p", "/"),
        .schedule("p", "s"), .machine("m"), .credentials, .credential("k"), .project("p"), .artifact("p", "a")
    ]

    @Test func hiddenExactlyWhileAPageIsPushed() throws {
        for seed in 1...UInt64(1_000) {
            var rng = SplitMix(seed)
            var s = Stacks()
            var model: [PhoneTab: [Route]] = [:]
            for step in 0..<40 {
                let tab = s.tab
                switch rng.next(5) {
                case 0, 1:
                    let r = rng.pick(Self.routes)
                    s.push(r)
                    model[tab, default: []].append(r)
                case 2:
                    s.back()
                    _ = model[tab]?.popLast()
                case 3:
                    let t = rng.pick(PhoneTab.allCases)
                    let path = (0..<rng.next(3)).map { _ in rng.pick(Self.routes) }
                    s.select(t, path)
                    model[t] = path
                default:
                    let r = rng.pick(Self.routes)
                    let m = model[tab] ?? []
                    if s.returnTo(r), let i = m.lastIndex(of: r) { model[tab] = Array(m[...i]) }
                }
                for t in PhoneTab.allCases {
                    let stack = model[t] ?? []
                    try #require(s[t] == stack, "seed \(seed), step \(step): the stacks moved as the model did")
                    try #require(s.barHidden(t) == !stack.isEmpty, "seed \(seed), step \(step), \(t)")
                }
            }
        }
    }
}

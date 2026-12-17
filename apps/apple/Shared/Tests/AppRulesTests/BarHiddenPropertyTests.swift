import AppRules
import Testing

/// The iPhone's tab bar came back a second late after a pop (PR 83, `2e45476`). The bar is hidden exactly while a page
/// that owns the screen is in the tab's stack, shows on the step that pops the last one, and depends on the stack alone.
struct BarHiddenPropertyTests {
    private static let runs = 1_000
    private static let steps = 40
    private static let routes: [Route] = [
        .chat("p"), .thread("t"), .overview("p"), .newThread("p"), .control("d"), .approval("a"), .inboxItem("i"),
        .change(.work(thread: "t")), .changedFile(.work(thread: "t"), "a.go"), .files("p", "/"), .schedule("p", "s"),
        .machine("m"), .desktops("m"), .agents, .credential("k"), .library("p"), .settings, .artifacts("p"),
        .artifact("p", "a")
    ]

    @Test func hiddenExactlyWhileAScreenOwnerIsInTheStack() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var s = Stacks()
            var model: [PhoneTab: [Route]] = [:]
            for step in 0..<Self.steps {
                let before = PhoneTab.allCases.map { s.barHidden($0) }
                let tab = s.tab
                switch rng.next(6) {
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
                case 4:
                    let r = rng.pick(Self.routes)
                    var m = model[tab] ?? []
                    if s.replaceTop(with: r) { m[m.count - 1] = r }
                    model[tab] = m
                default:
                    let r = rng.pick(Self.routes)
                    let m = model[tab] ?? []
                    if s.returnTo(r), let i = m.lastIndex(of: r) { model[tab] = Array(m[...i]) }
                }
                for (i, t) in PhoneTab.allCases.enumerated() {
                    let stack = model[t] ?? []
                    try #require(s[t] == stack, "seed \(seed), step \(step): the stacks moved as the model did")
                    let owns = stack.contains(where: \.ownsScreen)
                    try #require(s.barHidden(t) == owns, "seed \(seed), step \(step), \(t): hidden exactly while owned")
                    if before[i], !owns {
                        try #require(!s.barHidden(t), "seed \(seed), step \(step), \(t): shows on the popping step")
                    }
                    let fresh = Stacks(
                        tab: rng.pick(PhoneTab.allCases), projects: s.projects, inbox: s.inbox,
                        schedules: s.schedules, machines: s.machines)
                    try #require(fresh.barHidden(t) == s.barHidden(t), "seed \(seed), step \(step): the stack alone")
                }
            }
        }
    }
}

/// A seeded generator (SplitMix64), so a failing seed replays the same steps.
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

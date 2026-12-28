import AppRules
import Testing

struct OpenedStepsTests {
    @Test func whatYouOpenIsOpenUntilYouCloseIt() {
        var steps = OpenedSteps()
        steps.sets("line", true)
        steps.sets("step", true)
        steps.sets("line", false)
        #expect(steps.ids == ["step"])
    }

    @Test func aGroupThatComesOverAnOpenStepIsOpen() {
        var steps = OpenedSteps()
        steps.groups(["a", "b"], as: "run:a")
        #expect(steps.ids.isEmpty)
        steps.sets("b", true)
        steps.groups(["a", "b"], as: "run:a")
        #expect(steps.ids == ["b", "run:a"])
    }

    /// The page of a feed is built again each time you come back to it, and its groups come again with it.
    @Test func aGroupYouClosedIsStillClosedWhenYouComeBack() {
        var steps = OpenedSteps()
        steps.sets("run:a", true)
        steps.sets("b", true)
        steps.sets("run:a", false)
        steps.groups(["a", "b"], as: "run:a")
        #expect(steps.ids == ["b"])
    }
}

struct OpenedStepsPropertyTests {
    /// Whatever you open and close, and however often you leave the page and come back to it in between: every line, group
    /// and step that you touched is as you left it.
    @Test func everythingIsAsYouLeftIt() throws {
        let groups = [(id: "run:a", steps: ["a", "b"]), (id: "run:c", steps: ["c", "d", "e"])]
        let all = ["line"] + groups.flatMap { [$0.id] + $0.steps }
        for seed in 1...UInt64(500) {
            var rng = SplitMix(seed)
            var (steps, left) = (OpenedSteps(), [String: Bool]())
            for step in 0..<40 {
                if rng.next(3) == 0 {
                    for group in groups { steps.groups(group.steps, as: group.id) }
                } else {
                    let (id, on) = (rng.pick(all), rng.next(2) == 0)
                    steps.sets(id, on)
                    left[id] = on
                }
                for (id, on) in left { try #require(steps.ids.contains(id) == on, "seed \(seed), step \(step): \(id) was left \(on ? "open" : "closed")") }
            }
        }
    }
}

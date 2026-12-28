import AppRules
import Testing

struct SoftEdgeTests {
    @Test func itGrowsTowardTheTopEdgeWithoutAStep() {
        let edge = SoftEdge.desk
        let heights = stride(from: 0.0, through: 1, by: 1 / 256)
        for parts in [heights.map(edge.blur), heights.map(edge.veil)] {
            #expect(parts.last == 0)
            #expect(zip(parts, parts.dropFirst()).allSatisfy { $0 >= $1 && $0 - $1 < 0.02 })
        }
        #expect((edge.blur(-1), edge.blur(2), edge.veil(-1), edge.veil(2)) == (1, 0, edge.veil(0), 0))
    }

    /// Turned down once because it was too dark: a third of a white message still comes through at the very top.
    @Test func theVeilLeavesAThirdOfWhatIsBehindIt() { #expect(SoftEdge.desk.veil(0) == 0.67) }
}

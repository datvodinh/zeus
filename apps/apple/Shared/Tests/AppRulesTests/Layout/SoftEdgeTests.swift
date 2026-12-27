import AppRules
import Testing

struct SoftEdgeTests {
    @Test func theBlurGrowsTowardTheTopEdgeWithoutAStep() {
        let parts = stride(from: 0.0, through: 1, by: 1 / 256).map(SoftEdge.part)
        #expect(parts.first == 1)
        #expect(parts.last == 0)
        #expect(zip(parts, parts.dropFirst()).allSatisfy { $0 >= $1 && $0 - $1 < 0.02 })
        #expect((SoftEdge.part(-1), SoftEdge.part(2)) == (1, 0))
    }
}

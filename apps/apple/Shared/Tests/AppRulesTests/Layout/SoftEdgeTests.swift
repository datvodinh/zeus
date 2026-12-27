import AppRules
import Testing

struct SoftEdgeTests {
    @Test(arguments: [SoftEdge.pad, .mac]) func theBlurGrowsTowardTheTopEdgeWithoutAStep(edge: SoftEdge) {
        let parts = stride(from: 0.0, through: 1, by: 1 / 256).map(edge.part)
        #expect(parts.first == 1)
        #expect(parts.last == 0)
        #expect(zip(parts, parts.dropFirst()).allSatisfy { $0 >= $1 && $0 - $1 < 0.02 })
        #expect((edge.part(-1), edge.part(2)) == (1, 0))
    }
}

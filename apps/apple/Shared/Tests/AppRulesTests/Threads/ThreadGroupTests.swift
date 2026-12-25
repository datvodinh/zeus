import AppRules
import Testing

struct ThreadGroupTests {
    @Test func aThreadStandsWithTheOnesThatWantTheSameOfYou() {
        #expect(ThreadIs.allCases.map(ThreadGroup.init) == [.asks, .works, .works, .works, .asks, .done])
        #expect(ThreadGroup.allCases.map(\.rawValue) == ["Needs you", "Working", "Done"])
    }
}

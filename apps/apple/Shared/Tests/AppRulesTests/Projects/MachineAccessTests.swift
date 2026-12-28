import AppRules
import Testing

struct MachineAccessTests {
    @Test func aProjectMayAlwaysUseItsCoordinatorsMachineAndTheOnesOnItsList() {
        #expect(MachineAccess.of("m1", coordinator: "m1", always: [], once: []) == .always)
        #expect(MachineAccess.of("m2", coordinator: "m1", always: ["m2"], once: ["m2"]) == .always)
        #expect(MachineAccess.of("m3", coordinator: "m1", always: ["m2"], once: ["m3"]) == .once)
        #expect(MachineAccess.of("m4", coordinator: "m1", always: ["m2"], once: ["m3"]) == .ask)
        #expect(MachineAccess.allCases.map(\.words) == ["Allowed", "This thread", "Ask me first"])
    }

    @Test func aSaveSendsOnlyWhatChanged() {
        let now: (String) -> MachineAccess = { ["m2": .always, "m3": .once][$0] ?? .ask }
        let c = MachineAccess.changes(["m2": .always, "m3": .always, "m4": .always, "m5": .ask], now: now)
        #expect(c.allow == ["m3", "m4"])
        #expect(c.revoke.isEmpty)
        let back = MachineAccess.changes(["m2": .ask, "m3": .ask], now: now)
        #expect(back.allow.isEmpty)
        #expect(back.revoke == ["m2", "m3"])
    }
}

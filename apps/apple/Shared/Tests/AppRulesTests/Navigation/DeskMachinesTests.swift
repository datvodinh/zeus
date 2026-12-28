import AppRules
import Testing

struct DeskMachinesTests {
    private static let stacks: [(phone: [Route], desk: DeskMachines)] = [
        ([], DeskMachines(place: .machines, pages: [])),
        ([.machine("m"), .thread("t")], DeskMachines(place: .machines, pages: [.machine("m"), .thread("t")])),
        ([.agents], DeskMachines(place: .agents, pages: [])),
        ([.agents, .harness("codex")], DeskMachines(place: .agents, pages: [.harness("codex")])),
        ([.machine("m"), .harness("codex")], DeskMachines(place: .agents, pages: [.harness("codex")])),
        ([.credentials, .credential("stripe")], DeskMachines(place: .keys, pages: [.credential("stripe")]))
    ]

    @Test func aPhonesMachinesTabOpensInItsPlaceOnTheDesk() {
        for (phone, desk) in Self.stacks { #expect(DeskMachines(phone: phone) == desk) }
    }

    @Test func aPlaceOfTheDeskKeepsThePageOnTopOnAPhoneAndBack() {
        let places = [
            DeskMachines(place: .machines, pages: [.machine("m")]), DeskMachines(place: .agents, pages: []),
            DeskMachines(place: .agents, pages: [.harness("codex")]), DeskMachines(place: .keys, pages: [.credential("stripe")])
        ]
        for desk in places { #expect(DeskMachines(phone: desk.phone) == desk) }
        #expect(places.map(\.phone.last) == [.machine("m"), .agents, .harness("codex"), .credential("stripe")])
    }
}

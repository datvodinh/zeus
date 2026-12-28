import AppRules
import Testing

struct DeskMachinesTests {
    private static let stacks: [(part: MachinesPart, phone: [Route], desk: DeskMachines)] = [
        (.machines, [], DeskMachines(place: .machines, pages: [])),
        (.machines, [.machine("m"), .thread("t")], DeskMachines(place: .machines, pages: [.machine("m"), .thread("t")])),
        (.agents, [], DeskMachines(place: .agents, pages: [])),
        (.agents, [.harness("codex")], DeskMachines(place: .agents, pages: [.harness("codex")])),
        (.machines, [.machine("m"), .harness("codex")], DeskMachines(place: .agents, pages: [.harness("codex")])),
        (.agents, [.credentials], DeskMachines(place: .keys, pages: [])),
        (.agents, [.credentials, .credential("stripe")], DeskMachines(place: .keys, pages: [.credential("stripe")]))
    ]

    @Test func aPhonesMachinesTabOpensInItsPlaceOnTheDesk() {
        for (part, phone, desk) in Self.stacks { #expect(DeskMachines(phone: phone, part: part) == desk) }
    }

    @Test func aPlaceOfTheDeskKeepsThePageOnTopOnAPhoneAndBack() {
        let places = [
            DeskMachines(place: .machines, pages: [.machine("m")]), DeskMachines(place: .agents, pages: []),
            DeskMachines(place: .agents, pages: [.harness("codex")]), DeskMachines(place: .keys, pages: [.credential("stripe")])
        ]
        for desk in places { #expect(DeskMachines(phone: desk.phone, part: desk.part) == desk) }
        #expect(places.map(\.part) == [.machines, .agents, .agents, .agents])
        #expect(places.map(\.phone.last) == [.machine("m"), nil, .harness("codex"), .credential("stripe")])
    }
}

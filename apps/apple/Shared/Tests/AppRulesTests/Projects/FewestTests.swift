import Testing

@testable import AppRules

@Test func theLeastUsedKeyIsPickedAndTheStartBreaksTies() {
    var had: [String] = []
    let keys = ["a", "b", "c", "d", "e"]
    for start in 0..<5 { had.append(Fewest.pick(keys, had: had, start: start * 7)) }
    #expect(Set(had) == Set(keys))
    #expect(Fewest.pick(keys, had: [], start: 8) == "d")
    #expect(Fewest.pick([], had: [], start: 3).isEmpty)
}

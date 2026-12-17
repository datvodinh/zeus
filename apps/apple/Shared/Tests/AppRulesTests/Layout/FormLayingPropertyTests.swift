import AppRules
import Testing

/// New Project under the keyboard (1.7.1): the list of repositories was left a sliver that did not scroll, and the
/// form around it did not either. In any room, whatever the keyboard takes, either the whole form scrolls or the
/// Coordinator row is whole and the list has at least its least height; and more room never starts the scrolling.
struct FormLayingPropertyTests {
    private static let runs = 1_000

    @Test func aFormScrollsOrItsListHasRoom() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let room = Double(1 + rng.next(900))
            let face = Double(rng.next(500))
            let row = Double(rng.next(120))
            let list = rng.next(4) > 0
            let scrolls = FormLaying.scrolls(room: room, face: face, row: row, list: list)
            if !scrolls {
                try #require(face + row <= room, "seed \(seed): the row is cut in \(room)")
                if list {
                    let height = FormLaying.list(room: room, face: face, row: row)
                    try #require(height >= FormLaying.least, "seed \(seed): a list \(height) high in \(room) that does not scroll")
                }
            }
            let more = room + Double(rng.next(400))
            if !scrolls {
                try #require(!FormLaying.scrolls(room: more, face: face, row: row, list: list), "seed \(seed): \(more) scrolls, \(room) did not")
            }
        }
    }
}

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
}

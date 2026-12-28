import AppRules
import Testing

/// A line that gave up its place for what came after it would leave the page and come again, in the middle of what you
/// read. Whatever the coordinator does and in whatever order, a line stays where it is and the words come to it.
struct FeedHangPropertyTests {
    private static let kinds: [FeedHang.Kind] = [.words, .line(alone: false), .line(alone: false), .line(alone: true), .steps, .other]

    private static func feed(_ rng: inout SplitMix) -> [FeedHang.Row] {
        var at: Int64 = 0
        return (0..<rng.next(15)).map { _ in
            at += Int64(rng.next(Int(2 * FeedHang.near)))
            return FeedHang.Row(rng.pick(kinds), at: at)
        }
    }

    private static func isLine(_ row: FeedHang.Row) -> Bool { if case .line = row.kind { true } else { false } }

    @Test func everythingIsThereOnceAndOnlyTheCoordinatorsWordsCarryLines() throws {
        for seed in 1...UInt64(2_000) {
            var rng = SplitMix(seed)
            let rows = Self.feed(&rng)
            let groups = FeedHang.groups(rows)
            let lines = groups.flatMap(\.lines)
            try #require(lines == rows.indices.filter { Self.isLine(rows[$0]) }, "seed \(seed): the lines are \(lines)")
            try #require(groups.flatMap(\.over).sorted() == rows.indices.filter { !Self.isLine(rows[$0]) }, "seed \(seed)")
            let kept = groups.flatMap(\.over).filter { rows[$0].kind != .steps }
            try #require(kept == kept.sorted(), "seed \(seed): messages changed their order")
            for group in groups where !group.lines.isEmpty {
                try #require(group.over.allSatisfy { rows[$0].kind == .words }, "seed \(seed): lines hang under something else")
                let alone = group.lines.contains { rows[$0].kind == .line(alone: true) }
                try #require(!alone || group.over.isEmpty, "seed \(seed): what a schedule started hangs under words")
            }
        }
    }

    @Test func noLineChangesItsPlaceForWhatComesAfterIt() throws {
        for seed in 1...UInt64(2_000) {
            var rng = SplitMix(seed)
            let rows = Self.feed(&rng)
            var was: [FeedHang.Group] = []
            for n in 0..<rows.count {
                let now = FeedHang.groups(Array(rows[...n]))
                for group in was {
                    let same = now.first { $0.lines.starts(with: group.lines) && ($0.over.starts(with: group.over) || group.over.isEmpty) }
                    try #require(same != nil, "seed \(seed): \(group) is gone with row \(n)")
                }
                was = now
            }
        }
    }
}

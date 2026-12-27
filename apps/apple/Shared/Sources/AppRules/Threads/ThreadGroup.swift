public enum ThreadGroup: String, Sendable, CaseIterable {
    case asks = "Needs you"
    case works = "Working"
    case done = "Done"

    public init(_ phase: ThreadIs) {
        switch phase {
        case .asks, .failed: self = .asks
        case .busy, .waits, .paused: self = .works
        case .done: self = .done
        }
    }

    public enum Line<Row: Identifiable>: Identifiable where Row.ID == String {
        case head(ThreadGroup, count: Int, first: Bool)
        case row(Row)
        case more(Int)

        public var id: String {
            switch self {
            case .head(let group, _, _): "head \(group.rawValue)"
            case .row(let row): row.id
            case .more: "more"
            }
        }
    }

    /// How many threads that are done stand in a room of this height, with the line that says how many more there are.
    /// What needs you and what works is always there.
    public static func fits<Row>(_ rows: [Row], room: Double, sizes: Heights, group: (Row) -> Self, high: (Row) -> Double) -> Int {
        let groups = Dictionary(grouping: rows, by: group)
        guard let done = groups[.done] else { return least }
        let above = rows.filter { group($0) != .done }
        let left = room - sizes.first - Double(groups.count - 1) * sizes.head - above.reduce(0) { $0 + high($1) }
        var (count, before) = (0, 0.0)
        while count < done.count {
            let own = high(done[count])
            guard before + own + (count + 1 < done.count ? sizes.more : 0) <= left else { break }
            (count, before) = (count + 1, before + own)
        }
        return max(least, count)
    }

    /// As many as a phone shows, and as a room shows that has no place for more.
    public static let least = 5

    /// The heights of the first group's head, of the other ones, and of the line under the last thread.
    public struct Heights: Sendable {
        let first: Double
        let head: Double
        let more: Double

        public init(first: Double, head: Double, more: Double) {
            self.first = first
            self.head = head
            self.more = more
        }
    }

    /// The groups as one list of lines, for one `ForEach`: a lazy stack tells rows apart by their ids alone, so a row
    /// that goes from one `ForEach` to another keeps the words it had there.
    public static func lines<Row>(_ rows: [Row], most: Int?, group: (Row) -> Self) -> [Line<Row>] {
        let groups = Dictionary(grouping: rows, by: group)
        var lines: [Line<Row>] = []
        for one in allCases {
            guard let all = groups[one] else { continue }
            let shown = one == .done ? most.map { all.count > $0 + 1 ? $0 : all.count } ?? all.count : all.count
            lines.append(.head(one, count: all.count, first: lines.isEmpty))
            lines += all.prefix(shown).map(Line.row)
            if shown < all.count { lines.append(.more(all.count - shown)) }
        }
        return lines
    }
}

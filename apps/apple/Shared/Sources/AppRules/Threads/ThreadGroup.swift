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

/// What hangs under the coordinator's words in a project's chat: the threads it started and what it told one. It starts
/// a thread first and writes about it after, so a line stands alone until the words come.
public enum FeedHang {
    /// How long a turn of the coordinator may take between two things it does.
    public static let near: Int64 = 600_000

    public enum Kind: Equatable, Sendable {
        /// The coordinator's.
        case words
        /// A schedule starts its threads itself. Nobody says anything about them, and they stand `alone`.
        case line(alone: Bool)
        case steps
        case other
    }

    public struct Row: Equatable, Sendable {
        public let kind: Kind
        public let at: Int64

        public init(_ kind: Kind, at: Int64) {
            self.kind = kind
            self.at = at
        }
    }

    /// Rows that stand together, as places in what was given: one row or several steps, and the lines under it. Lines
    /// nobody said anything about have nothing over them.
    public struct Group: Equatable, Sendable {
        public private(set) var over: [Int]
        public private(set) var lines: [Int] = []

        /// The first of them that happened.
        public var first: Int { min(over.first ?? .max, lines.first ?? .max) }
        public var last: Int { max(over.last ?? 0, lines.last ?? 0) }

        fileprivate init(over: [Int] = [], lines: [Int] = []) {
            self.over = over
            self.lines = lines
        }

        fileprivate mutating func hangs(_ line: Int) { lines.append(line) }
        fileprivate mutating func joins(_ step: Int) { over.append(step) }
        fileprivate mutating func comes(_ words: Int) { over = [words] }
    }

    public static func groups(_ rows: [Row]) -> [Group] {
        var out: [Group] = []
        // Whether what stands there is of this kind.
        func has(_ at: Int, _ kind: Kind) -> Bool {
            guard out.indices.contains(at), let over = out[at].over.first else { return false }
            return rows[over].kind == kind
        }
        func near(_ at: Int, _ now: Int) -> Bool { rows[now].at - rows[out[at].last].at <= Self.near }
        // Whether the last of them are lines that wait for the words about them.
        func waits() -> Bool { out.last.map { $0.over.isEmpty && rows[$0.lines[0]].kind == .line(alone: false) } ?? false }

        for (i, row) in rows.enumerated() {
            let end = out.count - 1
            switch row.kind {
            case .line(let alone):
                let words = has(end, .steps) ? end - 1 : end
                if !alone, has(words, .words), near(words, i) {
                    out[words].hangs(i)
                } else if end >= 0, out[end].over.isEmpty, rows[out[end].lines[0]].kind == row.kind, near(end, i) {
                    out[end].hangs(i)
                } else {
                    out.append(Group(lines: [i]))
                }
            case .steps:
                // They go over a line that waits, so the words about it come right above it.
                let at = waits() ? end : out.count
                if has(at - 1, .steps) { out[at - 1].joins(i) } else { out.insert(Group(over: [i]), at: at) }
            case .words:
                if waits(), near(end, i) { out[end].comes(i) } else { out.append(Group(over: [i])) }
            case .other: out.append(Group(over: [i]))
            }
        }
        return out
    }
}

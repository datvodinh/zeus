/// What you read in a feed whose words all get lines of another width at once (docs/product/apps.md, the same words): rows
/// grow and shrink around it, and it keeps its place on the page.
public struct FeedRead: Equatable, Sendable {
    /// Where a row stands in its feed.
    public struct Place: Equatable, Sendable {
        /// From the start of the feed down to the row's upper edge.
        public let above: Double
        public let high: Double

        public init(above: Double, high: Double) {
            self.above = above
            self.high = high
        }
    }

    /// Where a page stands on its feed.
    public struct Page: Equatable, Sendable {
        /// How much of the feed lies above it.
        public let gone: Double
        /// How much that can be, at the start of the feed and at its end.
        public let reach: ClosedRange<Double>
        public let high: Double

        public init(gone: Double, reach: ClosedRange<Double>, high: Double) {
            self.gone = gone
            self.reach = reach
            self.high = high
        }
    }

    /// At the end of a feed the end itself stays, and with it the last line of every row.
    public static let end = Self(row: nil, part: 1, line: 0, rows: [:], reach: 0...0)

    /// The row you read. The end of a feed is none.
    public let row: String?
    /// Which of its lines keeps its place, as a part of how high it is.
    private let part: Double
    /// Where that line is on the page.
    private let line: Double
    private let rows: [String: Place]
    private let reach: ClosedRange<Double>

    private init(row: String?, part: Double, line: Double, rows: [String: Place], reach: ClosedRange<Double>) {
        self.row = row
        self.part = part
        self.line = line
        self.rows = rows
        self.reach = reach
    }

    /// Further up you read the row that covers the middle of the page, or the next one above. It keeps its first line, and one
    /// that begins above the page the line in the middle. While nobody scrolls you go on with what you read `last`. A feed that
    /// fits on its page is at its end.
    public init?(_ rows: [String: Place], on page: Page, last: Self? = nil) {
        guard page.reach.lowerBound < page.reach.upperBound else { return nil }
        if let last, let row = last.row, let place = rows[row], abs(last.at(place) - last.line - page.gone) < 1 {
            self.init(row: row, part: last.part, line: last.line, rows: rows, reach: page.reach)
            return
        }
        let middle = page.high / 2
        let above = rows.filter { $0.value.above - page.gone <= middle && $0.value.high > 0 }
        guard page.high > 0, let read = above.max(by: { ($0.value.above, $1.key) < ($1.value.above, $0.key) }) else { return nil }
        let top = read.value.above - page.gone
        let part = top < 0 ? min(1, (middle - top) / read.value.high) : 0
        self.init(row: read.key, part: part, line: top + part * read.value.high, rows: rows, reach: page.reach)
    }

    /// Which line of a row keeps its place in it while it gets higher or lower, as a part of how high it is. The rows above
    /// the one you read keep their last line, and those under it their first, so none of their words goes further than it must.
    public func part(of row: String?) -> Double {
        guard let read = self.row else { return part }
        guard let row, row != read else { return row == nil ? 0 : part }
        guard let place = rows[row], let stood = rows[read] else { return 0 }
        return place.above < stood.above ? 1 : 0
    }

    /// How far down in the feed the line is that you read, when its row stands here.
    public func at(_ place: Place) -> Double { place.above + part * place.high }

    /// How much of the feed lies above the page when all rows stand here. No page goes past the start or the end of its feed.
    public func gone(_ now: [String: Place]) -> Double? {
        guard let place = row.flatMap({ now[$0] }) else { return nil }
        let more = Self.low(now) - Self.low(rows)
        return max(reach.lowerBound, min(at(place) - line, reach.upperBound + more))
    }

    private static func low(_ rows: [String: Place]) -> Double { rows.values.map { $0.above + $0.high }.max() ?? 0 }
}

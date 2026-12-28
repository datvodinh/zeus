/// The row you read in a feed that gets wider or narrower: it keeps its height on the page, whatever lines came or went
/// above it (docs/product/apps.md, the same words).
public struct FeedRead: Equatable, Sendable {
    public let id: String
    /// From the page's lower end up to the row's upper edge.
    private let top: Double
    private let middle: Double
    /// How much of the row lay above the middle of the page. Nil when all of its lines were on the page.
    private let share: Double?

    /// The row that covers the middle of the page, or the next one above it. `left` is how far the feed can still scroll
    /// down, and `page` how much of it shows.
    public init?(_ rows: [String: FeedRide.Place], left: Double, page: Double) {
        middle = page / 2
        let above = rows.filter { [middle] in $0.value.below - left >= middle && $0.value.high > 0 }
        guard page > 0, let row = above.min(by: { ($0.value.below, $0.key) < ($1.value.below, $1.key) }) else { return nil }
        id = row.key
        top = row.value.below - left
        share = top > page ? (top - middle) / row.value.high : nil
    }

    /// Where its upper edge belongs now that it is `high`, from the page's lower end.
    public func stands(high: Double) -> Double { share.map { middle + $0 * high } ?? top }

    /// Which point of the row, as a part of its height, belongs to the same part of the `room` a feed scrolls in. A row as
    /// high as the room stands the same for every point.
    public func anchor(high: Double, room: Double) -> Double? {
        abs(room - high) < 8 ? nil : (room - stands(high: high)) / (room - high)
    }
}

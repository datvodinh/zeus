/// How the rows of a feed go when something in it comes, grows or leaves (docs/product/apps.md, A conversation moves as
/// one page): each starts where it stood, what came starts right under what stood there, and all go the same way.
public struct FeedRide: Equatable, Sendable {
    /// Where a row stands, measured from the end of the feed upward.
    public struct Place: Equatable, Sendable {
        /// From its upper edge down to the end of the feed.
        public let below: Double
        public let high: Double

        public init(below: Double, high: Double) {
            self.below = below
            self.high = high
        }

        /// From its lower edge down to the end of the feed.
        public var under: Double { below - high }
    }

    /// How far the rows go, down when it is less than nothing.
    public let way: Double
    /// Whether most of a page comes in, which takes a little longer.
    public let long: Bool
    /// Whether they stand at their new place at once: what stood on the page is gone from it anyway.
    public let leaps: Bool
    /// Where what came comes out from, as far above the end: what stands there keeps its place, and nothing passes over
    /// it. Nil when nothing stood there, and it comes from under the end.
    private let line: Double?
    /// Whether anything came at the end. What only joins the others comes in the middle, or late.
    private let brings: Bool

    /// Less than this under the last row is only the room at the end of a feed. A mascot's line takes more.
    private static let least = 24.0

    /// `stood` are the rows that were there, each with its old place and its new one, `came` those that were not, and
    /// `page` is how much of the feed the page shows.
    public init(stood: [(was: Place, now: Place)], came: [Place] = [], gap: Double, page: Double) {
        let last = stood.min { $0.was.under < $1.was.under }
        let low = came.map(\.under).min() ?? 0
        let all = came.map(\.below).max().map { $0 - low + gap } ?? 0
        way = last.map { $0.now.below - $0.was.below } ?? all
        long = !came.isEmpty && page > 0 && abs(way) > page * 0.5
        leaps = Self.leaps(way, page: page)
        brings = !came.isEmpty
        line = (last?.was.under ?? low) > Self.least ? low : nil
    }

    static func leaps(_ way: Double, page: Double) -> Bool { page > 0 && abs(way) > page * 1.5 }

    /// How far below its lower edge a row that came may show while it rides. One that joins those that were there comes
    /// out from behind what stands under it.
    public func shows(_ place: Place, gap: Double) -> Double {
        if !brings { return place.under > Self.least ? gap : .infinity }
        return line.map { place.under - $0 + gap } ?? .infinity
    }

    /// The same for a row that got longer: what is new of it comes out from behind what stands under it.
    public static func shows(_ was: Place, _ now: Place, gap: Double) -> Double {
        now.high > was.high && was.under > least ? gap : .infinity
    }
}

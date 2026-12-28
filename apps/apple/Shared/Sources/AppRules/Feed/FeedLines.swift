/// How wide the lines of a feed are while an edge beside it is dragged (docs/product/apps.md, the same words). They break
/// anew only when they no longer fit or have much room beside them, and stand in the middle between the two then, so the
/// next time is a while away. With no such rule one text or another breaks its lines at nearly every step.
public struct FeedLines: Equatable, Sendable {
    /// How much narrower than the feed they are when they broke on the way.
    public static let spare = 64.0
    /// How far they may reach into the room at the edge of what they stand on, so a small step breaks none.
    public static let over = 8.0

    public private(set) var wide: Double

    public init(_ wide: Double = 0) { self.wide = wide }

    /// The feed is this wide now and may go on.
    public mutating func follows(_ feed: Double) {
        if wide == 0 {
            wide = feed
        } else if feed < wide - Self.over || feed >= wide + 2 * Self.spare {
            wide = max(min(feed, 1), feed - Self.spare)
        }
    }

    /// The feed has the width it keeps.
    public mutating func rests(at feed: Double) { wide = feed }
}

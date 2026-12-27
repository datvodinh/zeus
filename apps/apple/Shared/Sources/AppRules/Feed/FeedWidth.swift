/// A feed that gets wider or narrower (docs/product/apps.md, the same words). A lazy stack guesses the heights of all its
/// rows anew then and puts them right a moment later. To the rows that looks like others that came or left, so none of them
/// goes on a way until the width has come to rest.
public struct FeedWidth: Equatable, Sendable {
    private var wide = 0.0
    private var until = -Double.infinity

    public init() {}

    /// A row says how wide the feed is, to a part of a point. The page counts whole points and misses a smaller step, for
    /// which its lazy stack guesses just the same.
    public mutating func takes(_ now: Double, at time: Double) {
        if wide > 0, now != wide { turns(at: time) }
        wide = now
    }

    /// The page says that it has another width.
    public mutating func turns(at time: Double) { until = time + Double(FeedLaying.holdMs) / 1000 }

    /// You move the feed yourself.
    public mutating func lets() { until = -.infinity }

    /// For how many seconds more its width counts as changing.
    public func left(at time: Double) -> Double { max(0, until - time) }
}

/// A feed that gets wider or narrower (docs/product/apps.md, A feed that changes its width). A lazy stack then guesses the
/// heights of all its rows anew and puts them right a moment later. That looks like rows that came and left, so while the
/// width changes no row goes on a way.
public struct FeedWidth: Equatable, Sendable {
    private var wide = 0.0
    private var until = -Double.infinity

    public init() {}

    /// A row says how wide the feed is. The rows hear of a new width together with their new places, before the page does.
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

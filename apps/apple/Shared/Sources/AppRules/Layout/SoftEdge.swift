/// The soft edge at the top of the desk's columns. What scrolls there blurs from its foot to the top edge, under a veil of the
/// ground's own color.
public struct SoftEdge: Sendable {
    /// How far the blur spreads a point at the top edge, as the standard deviation in points.
    public let spread: Double
    /// The part of the blur, and how much the veil covers, at every tenth of the way down.
    let blurs: [Double]
    let covers: [Double]

    public static let desk = Self(
        spread: 3.6, blurs: [1, 1, 1, 1, 0.9, 0.69, 0.44, 0.28, 0.15, 0.05, 0], covers: [0.67, 0.67, 0.67, 0.66, 0.57, 0.42, 0.27, 0.14, 0.05, 0.01, 0])

    /// Its blur at a height, with 0 at the top edge and 1 at the foot.
    public func blur(_ at: Double) -> Double { Self.part(blurs, at) }

    public func veil(_ at: Double) -> Double { Self.part(covers, at) }

    private static func part(_ parts: [Double], _ at: Double) -> Double {
        let place = min(max(at, 0), 1) * Double(parts.count - 1)
        let low = min(Int(place), parts.count - 2)
        return parts[low] + (parts[low + 1] - parts[low]) * (place - Double(low))
    }
}

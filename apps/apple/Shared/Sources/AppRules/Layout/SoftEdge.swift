/// How the blur under a bar grows from its foot to the top edge.
public struct SoftEdge: Sendable {
    /// How far it spreads a point at the top edge, as the standard deviation in points.
    public let spread: Double
    /// Its part at every tenth of the way down.
    let parts: [Double]

    public static let pad = Self(spread: 8.8, parts: [1, 1, 0.93, 0.85, 0.75, 0.56, 0.43, 0.24, 0.12, 0.05, 0])
    public static let mac = Self(spread: 9.9, parts: [1, 0.93, 0.79, 0.58, 0.44, 0.34, 0.2, 0.14, 0.07, 0.03, 0])

    /// Its part at a height, with 0 at the top edge and 1 at the foot.
    public func part(_ at: Double) -> Double {
        let place = min(max(at, 0), 1) * Double(parts.count - 1)
        let low = min(Int(place), parts.count - 2)
        return parts[low] + (parts[low + 1] - parts[low]) * (place - Double(low))
    }
}

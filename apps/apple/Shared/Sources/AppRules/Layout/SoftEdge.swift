/// How the blur under a bar grows from its foot to the top edge.
public enum SoftEdge {
    /// In points, at the top edge.
    public static let radius = 9.0

    private static let steps: [(at: Double, part: Double)] = [
        (0, 1), (0.12, 1), (0.24, 0.82), (0.4, 0.64), (0.51, 0.45), (0.69, 0.21), (0.8, 0.09), (0.88, 0.04), (1, 0)
    ]

    /// Its part at a height, with 0 at the top edge and 1 at the foot.
    public static func part(_ at: Double) -> Double {
        guard let next = steps.firstIndex(where: { $0.at > at }) else { return 0 }
        guard next > 0 else { return 1 }
        let (low, high) = (steps[next - 1], steps[next])
        return low.part + (high.part - low.part) * (at - low.at) / (high.at - low.at)
    }
}

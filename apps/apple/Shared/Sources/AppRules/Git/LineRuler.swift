import Foundation

public struct LineRuler: Equatable, Sendable {
    private let tops: [CGFloat]

    public init(_ heights: [CGFloat]) {
        var y: CGFloat = 0
        tops =
            [0]
            + heights.map { high in
                y += high
                return y
            }
    }

    public func row(at y: CGFloat) -> Int {
        var low = 0
        var high = tops.count - 2
        while low < high {
            let middle = (low + high + 1) / 2
            if tops[middle] <= y { low = middle } else { high = middle - 1 }
        }
        return max(0, low)
    }

    public func span(_ rows: ClosedRange<Int>) -> (top: CGFloat, height: CGFloat) {
        guard tops.indices.contains(rows.upperBound + 1) else { return (0, 0) }
        return (tops[rows.lowerBound], tops[rows.upperBound + 1] - tops[rows.lowerBound])
    }
}

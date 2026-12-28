/// One of the two parts a `KindIcon` is drawn of: a filled shape, or a line with round ends.
public enum KindPart: Equatable, Sendable {
    case solid(String)
    case line(String)

    public struct Point: Equatable, Sendable {
        public let x: Double
        public let y: Double

        public init(_ x: Double, _ y: Double) {
            self.x = x
            self.y = y
        }
    }

    public enum Step: Equatable, Sendable {
        case move(Point)
        case line(Point)
        case curve(Point, by: Point, Point)
        case close
    }

    public var isLine: Bool { if case .line = self { true } else { false } }

    /// The way of its pen. `gen-icons` writes one letter for each step, and its numbers after it.
    public var steps: [Step] {
        let path =
            switch self {
            case .solid(let d), .line(let d): d
            }
        var steps: [Step] = []
        var from = path.startIndex
        while from < path.endIndex {
            let rest = path.index(after: from)
            let to = path[rest...].firstIndex(where: \.isLetter) ?? path.endIndex
            let numbers = path[rest..<to].split(separator: " ").compactMap(Double.init)
            let points = stride(from: 0, to: numbers.count - 1, by: 2).map { Point(numbers[$0], numbers[$0 + 1]) }
            switch (path[from], points.count) {
            case ("M", 1): steps.append(.move(points[0]))
            case ("L", 1): steps.append(.line(points[0]))
            case ("C", 3): steps.append(.curve(points[2], by: points[0], points[1]))
            case ("Z", 0): steps.append(.close)
            default: return []
            }
            from = to
        }
        return steps
    }
}

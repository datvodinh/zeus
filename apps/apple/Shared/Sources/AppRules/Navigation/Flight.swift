import Foundation

/// The way of the mascot from the sign-in window to your button in the app: a slight arc, and smaller all along.
public struct Flight: Equatable, Sendable {
    public struct Point: Equatable, Sendable {
        public let x: Double
        public let y: Double
        public let scale: Double
    }

    private static let arc = 26.0
    private let x: Double
    private let y: Double
    private let scale: Double

    public init(x: Double, y: Double, scale: Double) {
        self.x = x
        self.y = y
        self.scale = scale
    }

    /// Where it is when `gone` of its time is over, from 0 to 1.
    public func at(_ gone: Double) -> Point {
        let time = min(1, max(0, gone))
        let way = time * time * (3 - 2 * time)
        return Point(
            x: x * way,
            y: y * (way * way * 0.55 + way * 0.45) - sin(.pi * time) * Self.arc,
            scale: 1 + (scale - 1) * (1 - pow(1 - way, 1.6)))
    }
}

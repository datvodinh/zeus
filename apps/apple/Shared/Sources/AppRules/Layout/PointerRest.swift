import Foundation

/// When the pointer has to be drawn: only when that shows something new. It stays as it is while a page moves under it,
/// and what was asked for last is drawn once the page rests.
public struct PointerRest<Pointer: Equatable> {
    private let pause: Double
    private var shown: Pointer?
    private var spot = CGPoint.zero
    private var waiting: Pointer?
    private var until = -Double.infinity

    /// `pause` is how long a page stands still before it counts as resting.
    public init(pause: Double = 0.15) { self.pause = pause }

    public mutating func draws(_ pointer: Pointer, at spot: CGPoint, now: Double) -> Bool {
        if now < until {
            waiting = pointer
            return false
        }
        if pointer == shown, spot == self.spot { return false }
        shown = pointer
        self.spot = spot
        return true
    }

    public mutating func moved(now: Double) { until = now + pause }

    /// How long the page has to stand still yet.
    public func left(now: Double) -> Double { max(0, until - now) }

    /// What was asked for while the page moved.
    public mutating func rested() -> Pointer? {
        defer { waiting = nil }
        return waiting
    }

    /// Another app may have changed it.
    public mutating func forgets() { shown = nil }
}

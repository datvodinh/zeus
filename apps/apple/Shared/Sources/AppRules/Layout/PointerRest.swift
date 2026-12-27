/// When the pointer has to be drawn: only when that shows something new, never while a page moves under it, nor again while a
/// button of the mouse is `down`. Nobody asks for a new shape when a page has come to rest, so the app has to look then for
/// what lies under the pointer, and what that asks for last is drawn.
public struct PointerRest<Pointer: Equatable, Spot: Equatable> {
    private let pause: Double
    private var shown: Pointer?
    private var spot: Spot?
    private var waiting: Pointer?
    private var until = -Double.infinity
    private var looked = true

    /// `pause` is how long a page stands still before it counts as resting, if it does not say so itself.
    public init(pause: Double = 0.15) { self.pause = pause }

    public mutating func draws(_ pointer: Pointer, at spot: Spot, down: Bool = false, now: Double) -> Bool {
        waiting = now < until ? pointer : nil
        if waiting != nil || pointer == shown && (down || spot == self.spot) { return false }
        shown = pointer
        self.spot = spot
        return true
    }

    public mutating func moved(now: Double) { waits(until: now + pause) }

    /// The page says that it rests. What it shows can be found from its next frame on.
    public mutating func stopped(now: Double) { if now < until { waits(until: now + 0.017) } }

    /// What lies under the pointer is another thing in a moment, while both rest.
    public mutating func changes(now: Double) { waits(until: max(until, now + 0.03)) }

    private mutating func waits(until: Double) {
        self.until = until
        looked = false
    }

    /// How long nothing is drawn yet.
    public func left(now: Double) -> Double { max(0, until - now) }

    /// Whether the app has to look now. What that asks for is drawn a moment later, because it may change what lies there.
    public mutating func looks(now: Double) -> Bool {
        guard !looked, now >= until else { return false }
        looked = true
        until = now + 0.02
        return true
    }

    /// What was asked for while nothing was drawn, unless something was asked for since.
    public mutating func asked() -> Pointer? {
        defer { waiting = nil }
        return waiting
    }

    /// Another app may have changed it.
    public mutating func forgets() { shown = nil }
}

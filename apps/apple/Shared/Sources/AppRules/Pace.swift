/// At most one read every `gap` seconds: a change reads at once when the last read is that long ago, otherwise once
/// the gap ends. A change while a read waits joins it, and one after a read has started gets a read of its own.
public struct Pace: Sendable {
    public let gap: Double
    private var last: Double?
    private var waiting = false

    public init(gap: Double) { self.gap = gap }

    /// A change at `now`: the seconds to wait before the read it needs, or nil when a waiting read covers it.
    public mutating func change(at now: Double) -> Double? {
        if waiting { return nil }
        waiting = true
        guard let last else { return 0 }
        return max(0, last + gap - now)
    }

    /// The waiting read starts at `now`.
    public mutating func read(at now: Double) {
        waiting = false
        last = now
    }
}

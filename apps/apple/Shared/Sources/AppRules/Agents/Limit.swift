public struct Limit: Equatable, Sendable {
    public let used: Double
    public let resetsMs: Int64

    public init(used: Double, resetsMs: Int64, now: Int64 = Fmt.nowMs()) {
        let over = resetsMs > 0 && resetsMs <= now
        self.used = over ? 0 : used
        self.resetsMs = over ? 0 : resetsMs
    }

    public var percent: Int { Int((used * 100).rounded()) }

    public func words(now: Int64 = Fmt.nowMs()) -> String {
        resetsMs > 0 ? "\(percent)%, resets \(Fmt.midway(Fmt.mark(resetsMs, now: now)))" : "\(percent)%"
    }
}

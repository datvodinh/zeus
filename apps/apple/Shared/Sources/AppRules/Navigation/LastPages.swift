/// The pages you were in last, each once and the one you are in at the end. What stays of them is there at once when you
/// go back, so more of them stay than you are likely to go back to: it takes memory, and may.
public struct LastPages<Key: Hashable> {
    private let most: Int
    public private(set) var keys: [Key] = []

    public init(most: Int = 9) { self.most = max(1, most) }

    /// You go to a page. What you were in longest ago leaves for it.
    public mutating func goes(to key: Key) {
        keys = (keys.filter { $0 != key } + [key]).suffix(most)
    }

    public func going(to key: Key) -> Self {
        var next = self
        next.goes(to: key)
        return next
    }

    /// Pages that are no longer what they were. Yours stays until you leave it.
    public mutating func forgets(_ old: (Key) -> Bool) {
        keys = keys.dropLast().filter { !old($0) } + keys.suffix(1)
    }
}

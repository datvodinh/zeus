/// What pages have read, built again beside them when it changes. A page never waits for it: it reads what was built
/// last, and only what it has not read before is built while it asks.
public struct Reads<Key: Hashable & Sendable, Value: Sendable>: Sendable {
    private var kept: [Key: Value] = [:]
    private var read: Set<Key> = []
    private var ahead: Set<Key> = []

    public init() {}

    public mutating func value(_ key: Key, _ build: (Key) -> Value) -> Value {
        read.insert(key)
        if let value = kept[key] { return value }
        let value = build(key)
        kept[key] = value
        ahead.insert(key)
        return value
    }

    /// The changed keys a page has read since they were last built. One that nobody reads again is not built again.
    public mutating func due(_ changed: (Key) -> Bool) -> Set<Key> {
        ahead = []
        let due = read.filter(changed)
        read.subtract(due)
        return due
    }

    /// Takes what was built for the due keys. Everything older goes, and what a page asked for meanwhile stays: it is
    /// as new.
    public mutating func take(_ built: [Key: Value]) {
        kept = built.merging(kept.filter { ahead.contains($0.key) }) { _, here in here }
    }
}

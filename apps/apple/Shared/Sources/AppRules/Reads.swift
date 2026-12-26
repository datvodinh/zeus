/// What pages have read, built again beside them when it changes. A page never waits for it: it reads what was built
/// last, and only what it has not read before is built while it asks. What has not changed stays, so a page you go back
/// to has it at once.
public struct Reads<Key: Hashable & Sendable, Value: Sendable> {
    private var kept: Recent<Key, Value>
    private var read: Set<Key> = []

    /// `most` is how many it keeps of what nobody has read for long.
    public init(most: Int = 128) { kept = Recent(most) }

    public mutating func value(_ key: Key, _ build: (Key) -> Value) -> Value {
        read.insert(key)
        if let value = kept[key] { return value }
        let value = build(key)
        kept[key] = value
        return value
    }

    /// The changed keys a page has read since they were last built. One that nobody reads again is not built again: its
    /// old value goes.
    public mutating func due(_ changed: (Key, Value) -> Bool) -> Set<Key> {
        let old = kept.all.filter(changed)
        let due = read.filter { old[$0] != nil }
        read.subtract(due)
        for key in old.keys where !due.contains(key) { kept[key] = nil }
        return due
    }

    public mutating func take(_ built: [Key: Value]) { for (key, value) in built { kept[key] = value } }
}

/// What was made for the last `most` keys asked for, and at most as many older ones: what nobody asks for goes.
public struct Recent<Key: Hashable, Value> {
    private let most: Int
    private var young: [Key: Value] = [:]
    private var old: [Key: Value] = [:]

    public init(_ most: Int) { self.most = max(1, most) }

    public var count: Int { young.count + old.count }

    public var all: [Key: Value] { young.merging(old) { new, _ in new } }

    public subscript(key: Key) -> Value? {
        mutating get {
            if let value = young[key] { return value }
            guard let value = old[key] else { return nil }
            self[key] = value
            return value
        }
        set {
            old[key] = nil
            if newValue != nil, young[key] == nil, young.count >= most {
                old = young
                young = [:]
            }
            young[key] = newValue
        }
    }
}

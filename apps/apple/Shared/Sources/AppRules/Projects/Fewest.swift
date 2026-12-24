public enum Fewest {
    public static func pick(_ keys: [String], had: [String], start: Int) -> String {
        guard !keys.isEmpty else { return "" }
        let worn = Dictionary(had.map { ($0, 1) }, uniquingKeysWith: +)
        return keys.indices.map { keys[(start + $0) % keys.count] }.min { worn[$0, default: 0] < worn[$1, default: 0] } ?? ""
    }
}

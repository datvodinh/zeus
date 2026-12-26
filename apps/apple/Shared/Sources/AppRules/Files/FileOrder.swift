import Foundation

public protocol Filed {
    var path: String { get }
    var name: String { get }
    var isDir: Bool { get }
    var isFixed: Bool { get }
    var modifiedMs: Int64 { get }
    var conflictOf: String { get }
}

public enum FileOrder {
    public static func folders<F: Filed>(_ list: [F]) -> [F] {
        list.filter { $0.isDir && $0.path != ".trash" }.sorted { a, b in
            let (x, y) = (rank(a.path), rank(b.path))
            return x == y ? byName(a, b) : x < y
        }
    }

    public static func recent<F: Filed>(_ list: [F]) -> [F] {
        Array(list.filter { !$0.isDir && !$0.isFixed }.sorted { $0.modifiedMs > $1.modifiedMs }.prefix(4))
    }

    public static func files<F: Filed>(_ list: [F]) -> [F] { list.filter { !$0.isDir }.sorted(by: byName) }

    public static func inside<F: Filed>(_ list: [F]) -> [F] {
        let files = list.filter { !$0.isDir }.sorted { $0.modifiedMs > $1.modifiedMs }
        let paths = Set(files.map(\.path))
        let copies = Dictionary(grouping: files.filter { paths.contains($0.conflictOf) }, by: \.conflictOf)
        let own = files.filter { !paths.contains($0.conflictOf) }
        return list.filter(\.isDir).sorted(by: byName) + own.flatMap { [$0] + (copies[$0.path] ?? []) }
    }

    public static func places(_ paths: [String]) -> [String] {
        var out = Set<String>()
        for path in paths where !path.hasPrefix(".trash/") && !path.hasPrefix("memory/") {
            var folder = above(path)
            while !folder.isEmpty, out.insert(folder).inserted { folder = above(folder) }
        }
        return out.sorted { $0.localizedCaseInsensitiveCompare($1) == .orderedAscending }
    }

    public static func daysLeft(_ deletedMs: Int64, now: Int64) -> Int { max(1, 30 - Int((now - deletedMs) / 86_400_000)) }

    private static func above(_ path: String) -> String { path.lastIndex(of: "/").map { String(path[..<$0]) } ?? "" }

    private static func rank(_ path: String) -> Int {
        switch path {
        case "outputs": 0
        case "uploads": 1
        case "memory": 3
        default: 2
        }
    }

    private static func byName(_ a: some Filed, _ b: some Filed) -> Bool { a.name.localizedCaseInsensitiveCompare(b.name) == .orderedAscending }
}

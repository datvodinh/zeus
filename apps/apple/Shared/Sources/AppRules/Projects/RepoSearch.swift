import Foundation

public enum RepoSearch {
    public struct Repo: Equatable, Sendable, Identifiable {
        public let name: String
        public let isPrivate: Bool
        public let takenBy: String
        public var id: String { name }

        public init(name: String, isPrivate: Bool = true, takenBy: String = "") {
            self.name = name
            self.isPrivate = isPrivate
            self.takenBy = takenBy
        }
    }

    public struct Made: Equatable, Sendable {
        public let owner: String
        public let name: String

        public init(owner: String, name: String) {
            self.owner = owner
            self.name = name
        }
    }

    public struct Group: Equatable, Sendable, Identifiable {
        public let head: String
        public let items: [Repo]
        public var id: String { head }
    }

    public struct Found: Equatable, Sendable {
        public let groups: [Group]
        public let free: [Repo]
        public let link: String
        public let make: [Made]
    }

    public struct Piece: Equatable, Sendable, Identifiable {
        public let id: Int
        public var text: String
        public let found: Bool
        public let owner: Bool
    }

    public static func link(_ text: String) -> String {
        guard
            let m = text.trimmingCharacters(in: .whitespacesAndNewlines)
                .firstMatch(of: #/(?i)github\.com[/:]([\w.\-]+)/([\w.\-]+?)(?:\.git)?(?:[/?#].*)?$/#)
        else { return "" }
        return "\(m.output.1)/\(m.output.2)"
    }

    public static func exists(_ all: [Repo], _ repo: String) -> Bool { all.contains { same($0.name, repo) } }

    public static func find(_ all: [Repo], owners: [String], query: String, called: String?, has: (String) -> Bool) -> Found {
        let link = link(query)
        let words = words(query)
        var shown = all.filter { r in
            link.isEmpty ? words.allSatisfy { r.name.lowercased().contains($0) } : same(r.name, link)
        }
        if !words.isEmpty {
            shown = shown.enumerated()
                .sorted { (rank($0.element.name, words), $0.offset) < (rank($1.element.name, words), $1.offset) }
                .map(\.element)
        }
        let open = shown.filter { $0.takenBy.isEmpty }
        let near = open.filter { has($0.name) }
        var groups =
            words.isEmpty
            ? [
                Group(head: "On your machines", items: near),
                Group(head: near.isEmpty ? "Your repositories" : "Others", items: open.filter { !has($0.name) })
            ] : [Group(head: "", items: open)]
        groups = groups.filter { !$0.items.isEmpty }
        let free = groups.flatMap(\.items)
        let taken = shown.filter { !$0.takenBy.isEmpty }
        if !taken.isEmpty { groups.append(Group(head: "Used by another project", items: taken)) }
        let make = link.isEmpty ? called.map { made(all, owners: owners, query: query, called: $0) } ?? [] : []
        return Found(groups: groups, free: free, link: link, make: make)
    }

    public static func pieces(_ repo: String, _ query: String) -> [Piece] {
        let letters = Array(repo)
        let low = letters.map { Character($0.lowercased()) }
        var found = Array(repeating: false, count: letters.count)
        for word in words(query) {
            let w = Array(word)
            guard !w.isEmpty, w.count <= low.count else { continue }
            if let at = (0...(low.count - w.count)).last(where: { Array(low[$0..<($0 + w.count)]) == w }) {
                for i in at..<(at + w.count) { found[i] = true }
            }
        }
        let cut = (letters.firstIndex(of: "/") ?? -1) + 1
        var out: [Piece] = []
        for (i, letter) in letters.enumerated() {
            if let last = out.last, last.owner == (i < cut), last.found == found[i] {
                out[out.count - 1].text.append(letter)
            } else {
                out.append(Piece(id: i, text: String(letter), found: found[i], owner: i < cut))
            }
        }
        return out
    }

    private static func same(_ a: String, _ b: String) -> Bool { a.lowercased() == b.lowercased() }

    private static func words(_ query: String) -> [String] {
        let link = link(query)
        return link.isEmpty ? query.lowercased().split(whereSeparator: \.isWhitespace).map(String.init) : [link.lowercased()]
    }

    private static func rank(_ repo: String, _ words: [String]) -> Int {
        let whole = words.joined(separator: " ")
        let full = repo.lowercased()
        let name = full.split(separator: "/", maxSplits: 1).last.map(String.init) ?? full
        if name == whole || full == whole { return 0 }
        if name.hasPrefix(whole) { return 1 }
        return name.contains(whole) ? 2 : 3
    }

    private static func made(_ all: [Repo], owners: [String], query: String, called: String) -> [Made] {
        let typed = query.trimmingCharacters(in: .whitespacesAndNewlines)
        let slash = typed.lastIndex(of: "/")
        let asked = slash.map { String(typed[..<$0]) } ?? ""
        let slug = RepoName.slug(slash.map { String(typed[typed.index(after: $0)...]) } ?? typed)
        let name = slug.isEmpty ? called : slug
        return owners.filter { asked.isEmpty || same($0, asked) }
            .map { Made(owner: $0, name: name) }
            .filter { $0.name.isEmpty || !exists(all, "\($0.owner)/\($0.name)") }
    }
}

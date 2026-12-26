import Foundation

public struct PatchLine: Equatable, Sendable {
    public enum Kind: Sendable { case hunk, same, add, del }

    public let kind: Kind
    public let old: Int32
    public let new: Int32
    public let text: String

    public init(kind: Kind, old: Int32 = 0, new: Int32 = 0, text: String) {
        self.kind = kind
        self.old = old
        self.new = new
        self.text = text
    }

    public func number(old side: Bool) -> Int32 { side || kind == .del ? old : new }
}

public struct PatchPair: Equatable, Sendable {
    public var left: PatchLine?
    public var right: PatchLine?

    public init(left: PatchLine? = nil, right: PatchLine? = nil) {
        self.left = left
        self.right = right
    }

    public var hunk: PatchLine? { left?.kind == .hunk ? left : nil }
}

public struct PatchQuote: Equatable, Sendable {
    public let side: String
    public let from: Int32
    public let to: Int32
    public let text: String

    public init(side: String, from: Int32, to: Int32, text: String) {
        self.side = side
        self.from = from
        self.to = to
        self.text = text
    }
}

public enum Patch {
    public static let most = 3000

    public static func lines(_ patch: String) -> [PatchLine] {
        guard !patch.isEmpty else { return [] }
        var out: [PatchLine] = []
        var old: Int32 = 0
        var new: Int32 = 0
        for raw in patch.split(separator: "\n", omittingEmptySubsequences: false) where out.count < most {
            if raw.hasPrefix("@@"), let hunk = raw.wholeMatch(of: /@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@ ?(.*)/) {
                old = Int32(hunk.output.1) ?? 0
                new = Int32(hunk.output.2) ?? 0
                out.append(PatchLine(kind: .hunk, text: String(hunk.output.3)))
            } else if raw.hasPrefix("+") {
                out.append(PatchLine(kind: .add, new: new, text: text(raw)))
                new += 1
            } else if raw.hasPrefix("-") {
                out.append(PatchLine(kind: .del, old: old, text: text(raw)))
                old += 1
            } else if raw.hasPrefix(" ") || raw.isEmpty {
                out.append(PatchLine(kind: .same, old: old, new: new, text: text(raw)))
                old += 1
                new += 1
            }
        }
        return out
    }

    private static func text(_ raw: Substring) -> String { raw.dropFirst().replacingOccurrences(of: "\t", with: "    ") }

    public static func pairs(_ lines: [PatchLine]) -> [PatchPair] {
        var out: [PatchPair] = []
        var gone: [PatchLine] = []
        var added: [PatchLine] = []
        func flush() {
            for i in 0..<max(gone.count, added.count) {
                out.append(PatchPair(left: i < gone.count ? gone[i] : nil, right: i < added.count ? added[i] : nil))
            }
            gone = []
            added = []
        }
        for line in lines {
            switch line.kind {
            case .del: gone.append(line)
            case .add: added.append(line)
            case .hunk, .same:
                flush()
                out.append(PatchPair(left: line, right: line))
            }
        }
        flush()
        return out
    }

    public static func quote(_ held: [PatchLine]) -> PatchQuote? {
        let real = held.filter { $0.kind != .hunk }
        let after = real.filter { $0.kind != .del }
        let used = after.isEmpty ? real : after
        guard !used.isEmpty else { return nil }
        let numbers = used.map { after.isEmpty ? $0.old : $0.new }
        return PatchQuote(
            side: after.isEmpty ? "old" : "new", from: numbers.min() ?? 0, to: numbers.max() ?? 0, text: used.map(\.text).joined(separator: "\n"))
    }
}

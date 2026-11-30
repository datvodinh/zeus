import ClientKit
import Foundation

/// One line of a file's unified hunks.
struct PatchLine: Equatable {
    enum Kind { case hunk, same, add, del }

    let kind: Kind
    var old: Int32 = 0
    var new: Int32 = 0
    let text: String

    /// The number it shows on a side: as it was for what was removed, else as it is now.
    func number(old side: Bool) -> Int32 { side || kind == .del ? old : new }
}

/// One row of a diff's column: a line, a hunk's head, or the gap facing lines the other side has.
struct PatchRow {
    var line: PatchLine?
    var hunk = false
}

enum Patch {
    /// A file longer than this is cut, as GitHub cuts it.
    static let most = 3000

    static func lines(_ patch: String) -> [PatchLine] {
        guard !patch.isEmpty else { return [] }
        var out: [PatchLine] = []
        var o: Int32 = 0
        var n: Int32 = 0
        for raw in patch.split(separator: "\n", omittingEmptySubsequences: false) {
            if let m = raw.wholeMatch(of: /@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@ ?(.*)/) {
                o = Int32(m.output.1) ?? 0
                n = Int32(m.output.2) ?? 0
                out.append(PatchLine(kind: .hunk, text: m.output.3.isEmpty ? "\u{2212}\(o) +\(n)" : String(m.output.3)))
            } else if raw.hasPrefix("+") {
                out.append(PatchLine(kind: .add, new: n, text: text(raw)))
                n += 1
            } else if raw.hasPrefix("-") {
                out.append(PatchLine(kind: .del, old: o, text: text(raw)))
                o += 1
            } else if raw.hasPrefix(" ") || raw.isEmpty {
                out.append(PatchLine(kind: .same, old: o, new: n, text: text(raw)))
                o += 1
                n += 1
            }
        }
        return out
    }

    private static func text(_ raw: Substring) -> String {
        raw.dropFirst().replacingOccurrences(of: "\t", with: "    ")
    }

    static func unified(_ lines: [PatchLine]) -> [PatchRow] { lines.map { PatchRow(line: $0, hunk: $0.kind == .hunk) } }

    /// The same lines side by side: what was removed against what was added.
    static func split(_ lines: [PatchLine]) -> (left: [PatchRow], right: [PatchRow]) {
        var left: [PatchRow] = []
        var right: [PatchRow] = []
        var dels: [PatchLine] = []
        var adds: [PatchLine] = []
        func flush() {
            for i in 0..<max(dels.count, adds.count) {
                left.append(PatchRow(line: i < dels.count ? dels[i] : nil))
                right.append(PatchRow(line: i < adds.count ? adds[i] : nil))
            }
            dels = []
            adds = []
        }
        for l in lines {
            switch l.kind {
            case .del: dels.append(l)
            case .add: adds.append(l)
            case .hunk:
                flush()
                left.append(PatchRow(line: l, hunk: true))
                right.append(PatchRow(hunk: true))
            case .same:
                flush()
                left.append(PatchRow(line: l))
                right.append(PatchRow(line: l))
            }
        }
        flush()
        return (left, right)
    }

    /// The lines held, as the quote the thread gets: numbered as after the change unless only removed lines are held.
    static func quote(_ path: String, _ held: [PatchLine]) -> Protocol_V1_Quote? {
        let real = held.filter { $0.kind != .hunk }
        let after = real.filter { $0.kind != .del }
        let used = after.isEmpty ? real : after
        guard !used.isEmpty else { return nil }
        let numbers = used.map { after.isEmpty ? $0.old : $0.new }
        return .with {
            $0.path = path
            $0.side = after.isEmpty ? "old" : "new"
            $0.startLine = numbers.min() ?? 0
            $0.endLine = numbers.max() ?? 0
            $0.text = used.map(\.text).joined(separator: "\n")
        }
    }
}

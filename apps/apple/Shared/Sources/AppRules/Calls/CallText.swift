import Foundation

/// What a call's page shows of its text: the lines a command printed, a diff's rows, a file with its line numbers.
public enum CallText {
    /// One row of a diff: +1 added, -1 removed, 0 unchanged, and the line without its sign.
    public struct DiffRow: Sendable, Equatable {
        public var sign: Int
        public var text: String

        public init(sign: Int, text: String) {
            self.sign = sign
            self.text = text
        }
    }

    /// A line of a file as a tool read it: its number, when the tool wrote one, and the line.
    public struct FileLine: Sendable, Equatable {
        public var number: String
        public var text: String

        public init(number: String, text: String) {
            self.number = number
            self.text = text
        }
    }

    /// The text's lines, without the empty ones a tool leaves at the end.
    public static func lines(_ text: String) -> [String] {
        guard !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return [] }
        var all = text.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
        while all.last?.isEmpty == true { all.removeLast() }
        return all
    }

    /// A diff's rows: the file header lines are left out, since the page names the file above them.
    public static func diff(_ diff: String) -> [DiffRow] {
        lines(diff)
            .filter { !$0.hasPrefix("+++") && !$0.hasPrefix("---") && !$0.hasPrefix("@@") }
            .map { l in DiffRow(sign: l.hasPrefix("+") ? 1 : l.hasPrefix("-") ? -1 : 0, text: String(l.dropFirst())) }
    }

    /// A file's lines with the tool's own numbers ("  12→text" or "12<tab>text") moved to a gutter, when every line
    /// has one; else the lines as they are, with no numbers.
    public static func file(_ text: String) -> [FileLine] {
        let all = lines(text)
        let parts = all.map(numbered)
        guard !parts.isEmpty, parts.allSatisfy({ $0 != nil }) else { return all.map { FileLine(number: "", text: $0) } }
        return parts.compactMap { $0 }
    }

    private static func numbered(_ line: String) -> FileLine? {
        let body = line.drop { $0 == " " }
        let digits = body.prefix { $0.isASCII && $0.isNumber }
        let rest = body.dropFirst(digits.count)
        guard !digits.isEmpty, let mark = rest.first, mark == "\u{2192}" || mark == "\t" else { return nil }
        return FileLine(number: String(digits), text: String(rest.dropFirst()))
    }

    /// "1 line", "12 lines".
    public static func count(_ n: Int) -> String { "\(n) \(n == 1 ? "line" : "lines")" }
}

import Foundation

/// What a call's page shows of its text: the lines a command printed, a file with its line numbers.
public enum CallText {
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
}

import Foundation

public enum Preview {
    private static let letters = 140
    /// Made once. Written inside a function a pattern is built anew each time, and a list of threads asks for many lines.
    nonisolated(unsafe) private static let link = #/\[([^\]\n]*)\]\([^)\s]*\)/#
    nonisolated(unsafe) private static let mark = #/\*\*|__|`+|^#+\s*|^>\s*|^[-*+]\s+/#

    /// A text on one line, without its marks. It reads no further than it shows: the text may be a whole report.
    public static func words(_ text: String) -> String {
        var plain = ""
        var rest = text[...]
        while plain.count <= letters, !rest.isEmpty {
            let line = rest.prefix { $0 != "\n" }
            rest = rest[line.endIndex...].dropFirst()
            let words = line.replacing(link) { String($0.output.1) }.trimmingCharacters(in: .whitespaces).replacing(mark, with: "")
            for word in words.split(whereSeparator: \.isWhitespace) { plain += plain.isEmpty ? String(word) : " \(word)" }
        }
        guard plain.count > letters else { return plain }
        return plain.prefix(letters - 1).trimmingCharacters(in: .whitespaces) + "\u{2026}"
    }
}

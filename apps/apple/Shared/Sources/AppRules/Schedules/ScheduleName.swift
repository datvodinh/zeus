import Foundation

public enum ScheduleName {
    private static let longest = 48

    public static func from(_ words: String) -> String {
        let first = words.trimmingCharacters(in: .whitespacesAndNewlines).split(separator: "\n").first.map(String.init) ?? ""
        let end = CharacterSet(charactersIn: ".!?:;,").union(.whitespaces)
        var line = first
        while let last = line.unicodeScalars.last, end.contains(last) { line.unicodeScalars.removeLast() }
        guard line.count > longest else { return line }
        let cut = line.prefix(longest + 1)
        guard let space = cut.lastIndex(of: " "), space > cut.startIndex else { return String(line.prefix(longest)) }
        return String(line[..<space])
    }
}

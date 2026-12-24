import Foundation

public enum Preview {
    private static let letters = 140

    public static func words(_ text: String) -> String {
        let plain = text.replacing(#/\[([^\]\n]*)\]\([^)\s]*\)/#) { String($0.output.1) }
            .split(separator: "\n", omittingEmptySubsequences: false)
            .map { $0.trimmingCharacters(in: .whitespaces).replacing(#/\*\*|__|`+|^#+\s*|^>\s*|^[-*+]\s+/#, with: "") }
            .joined(separator: " ")
            .split(whereSeparator: \.isWhitespace)
            .joined(separator: " ")
        guard plain.count > letters else { return plain }
        return plain.prefix(letters - 1).trimmingCharacters(in: .whitespaces) + "\u{2026}"
    }
}

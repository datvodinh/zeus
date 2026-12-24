import Foundation

public enum Snippet {
    public struct Piece: Equatable, Sendable {
        public let text: String
        public let found: Bool

        public init(_ text: String, found: Bool = false) {
            self.text = text
            self.found = found
        }
    }

    public static func pieces(_ text: String, _ ranges: [Range<Int>]) -> [Piece] {
        let marks = Array(text.unicodeScalars)
        var out: [Piece] = []
        var at = 0
        func take(_ range: Range<Int>, found: Bool) {
            var words = String.UnicodeScalarView()
            words.append(contentsOf: marks[range])
            if !words.isEmpty { out.append(Piece(String(words), found: found)) }
        }
        for range in ranges.sorted(by: { $0.lowerBound < $1.lowerBound }) where range.lowerBound >= at && range.upperBound <= marks.count {
            take(at..<range.lowerBound, found: false)
            take(range, found: true)
            at = range.upperBound
        }
        take(at..<marks.count, found: false)
        return out
    }
}

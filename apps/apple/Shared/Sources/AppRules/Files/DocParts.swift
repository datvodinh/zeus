import Foundation

public struct DocParts: Equatable, Sendable {
    public struct Part: Identifiable, Equatable, Sendable {
        public let line: Int
        public let text: String
        public var id: Int { line }
        public var isHead: Bool { text.trimmingCharacters(in: .whitespacesAndNewlines).wholeMatch(of: /#{1,6}\s+[^\n]+/) != nil }
    }

    public let title: String?
    public let parts: [Part]

    public init(_ text: String) {
        var parts: [Part] = []
        var lines: [Substring] = []
        var start = 1
        var fenced = false
        func flush() {
            if lines.contains(where: { !$0.allSatisfy(\.isWhitespace) }) { parts.append(Part(line: start, text: lines.joined(separator: "\n"))) }
            lines = []
        }
        for (n, line) in text.split(separator: "\n", omittingEmptySubsequences: false).enumerated() {
            if lines.isEmpty { start = n + 1 }
            let blank = line.allSatisfy(\.isWhitespace)
            if line.drop(while: \.isWhitespace).hasPrefix("```") { fenced.toggle() }
            if !fenced, blank { flush() } else { lines.append(line) }
        }
        flush()
        let head = parts.first?.text.trimmingCharacters(in: .whitespacesAndNewlines).wholeMatch(of: /#\s+([^\n]+)/)
        title = head.map { String($0.output.1) }
        self.parts = head == nil ? parts : Array(parts.dropFirst())
    }

    public func part(at line: Int?) -> Int? {
        guard let line else { return nil }
        return parts.last { $0.line <= line }?.line
    }
}

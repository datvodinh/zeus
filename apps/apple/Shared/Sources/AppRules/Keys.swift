import Foundation

public struct OpenAsk: Equatable, Sendable {
    public let id: String
    public let createdMs: Int64
    public let options: Int

    public init(id: String, createdMs: Int64, options: Int) {
        self.id = id
        self.createdMs = createdMs
        self.options = options
    }
}

public enum AskKey: Equatable, Sendable { case option(Int), yes, no }

public enum AnswerKey {
    public static func target(_ showing: [OpenAsk]) -> OpenAsk? { showing.max { $0.createdMs < $1.createdMs } }

    public static func press(_ key: Character, command: Bool, inText: Bool, options: Int) -> AskKey? {
        guard !inText else { return nil }
        if command {
            guard options == 0 else { return nil }
            return key == "\r" ? .yes : key == "\u{7F}" ? .no : nil
        }
        guard let n = key.wholeNumberValue, key.isASCII, (1...9).contains(n), n <= options else { return nil }
        return .option(n - 1)
    }
}

public enum BoxKey {
    public static func upEdits(text: String, editing: Bool) -> Bool {
        !editing && text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }
}

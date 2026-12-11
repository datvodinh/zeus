import Foundation

/// An open question on screen, as the number keys see it: its id, when it was asked, and the options of the step it
/// is on.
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

/// Keys 1 to 9 answer an open question, as a tap on that option does, while the focus is not in a text field.
public enum AnswerKey {
    /// The question the keys answer: the newest open one on screen.
    public static func target(_ showing: [OpenAsk]) -> OpenAsk? {
        showing.max { $0.createdMs < $1.createdMs }
    }

    /// The option a key picks, 1 the first: none in a text field (the key types the digit), past the last option, or
    /// for any other key.
    public static func option(_ key: Character, inText: Bool, options: Int) -> Int? {
        guard !inText, let n = key.wholeNumberValue, key.isASCII, (1...9).contains(n), n <= options else { return nil }
        return n - 1
    }

    /// The number an option shows at its trailing edge: the first nine, with a keyboard.
    public static func label(_ option: Int, keyboard: Bool) -> String? {
        keyboard && (0..<9).contains(option) ? "\(option + 1)" : nil
    }
}

/// The composer's keys.
public enum ComposerKey {
    /// Up in an empty composer edits your last message; with words in it Up moves the caret. Not while it already
    /// edits or answers a question.
    public static func upEdits(text: String, editing: Bool, answering: Bool) -> Bool {
        !editing && !answering && text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    /// The message Up edits: your newest one with words (one of files only has none to edit).
    public static func lastMine(_ said: [Said]) -> Said? {
        said.last { $0.mine && !$0.text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }
    }
}

/// Where the chat draws what the coordinator sent its threads (design system 62): every message of a turn joins one
/// "Sent to" row, under the turn's last answer to you, or, in a turn that answered nothing, where its first message
/// was sent. A message sent on is never a card of its own.
public enum SentTo {
    /// What a row of the chat is to the rule: your message or a turn's end starts a new turn.
    public enum Kind: Sendable {
        case edge
        case answer
        case relay
        case other
    }

    /// For each row that carries a "Sent to" row, the rows of the messages in it, in the order they were sent. The
    /// carrier is the turn's last answer, or its first message sent on when it has no answer. Every other message
    /// sent on draws nothing of its own.
    public static func rows(_ kinds: [Kind]) -> [Int: [Int]] {
        var out: [Int: [Int]] = [:]
        var sent: [Int] = []
        var answer: Int?
        func close() {
            if let first = sent.first { out[answer ?? first] = sent }
            sent = []
            answer = nil
        }
        for (i, k) in kinds.enumerated() {
            switch k {
            case .edge: close()
            case .answer: answer = i
            case .relay: sent.append(i)
            case .other: break
            }
        }
        close()
        return out
    }

    /// The first words of a message sent on, for its line in a thread: its first line, without Markdown's marks.
    public static func firstWords(_ text: String) -> String {
        let line = text.split(whereSeparator: \.isNewline).first { !$0.allSatisfy(\.isWhitespace) } ?? ""
        let linked = String(line).replacing(/\[([^\]\n]*)\]\([^)\s]*\)/) { String($0.output.1) }
        let bare = linked.replacing(/^\s*(?:#{1,6}|[-*+>]|\d+[.)])\s+/, with: "")
        return bare.filter { !"*_`~".contains($0) }.trimmingCharacters(in: .whitespaces)
    }
}

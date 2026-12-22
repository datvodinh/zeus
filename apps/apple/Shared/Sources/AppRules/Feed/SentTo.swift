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
}

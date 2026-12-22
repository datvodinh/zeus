/// How the project chat holds what threads reported (design system 62): the report's words live in the thread, and the
/// chat keeps one line for each thread under the coordinator's next answer, "From <thread>". A report the coordinator
/// said nothing about before you wrote again, or never answered, keeps a line of its own, where it arrived.
public enum ReportFold {
    /// What a row of the chat is to the rule.
    public enum Kind: Sendable, Equatable {
        /// The coordinator's words to you.
        case answer
        /// A thread's report.
        case report(thread: String)
        /// Your message: what the coordinator says next answers it, not the reports above it.
        case person
        case other
    }

    public struct Plan: Equatable, Sendable {
        /// For each answer that carries lines, the reports it holds, one for each thread, in the order the threads
        /// first reported. Each is the thread's newest report since the previous answer.
        public var under: [Int: [Int]] = [:]
        /// The reports whose line sits under an answer: their words are not drawn in the chat.
        public var folded: Set<Int> = []

        public init(under: [Int: [Int]] = [:], folded: Set<Int> = []) {
            self.under = under
            self.folded = folded
        }
    }

    public static func plan(_ kinds: [Kind]) -> Plan {
        var out = Plan()
        var pending: [Int] = []
        for (i, k) in kinds.enumerated() {
            switch k {
            case .report: pending.append(i)
            case .answer:
                guard !pending.isEmpty else { continue }
                let threads = pending.map { thread(kinds[$0]) }
                out.under[i] = latest(threads).map { pending[$0] }
                out.folded.formUnion(pending)
                pending = []
            case .person: pending = []
            case .other: break
            }
        }
        return out
    }

    /// The position of each thread's newest entry, in the order the threads first appear: no thread twice.
    public static func latest(_ threads: [String]) -> [Int] {
        var order: [String] = []
        var at: [String: Int] = [:]
        for (i, t) in threads.enumerated() {
            if at[t] == nil { order.append(t) }
            at[t] = i
        }
        return order.compactMap { at[$0] }
    }

    private static func thread(_ k: Kind) -> String {
        if case .report(let t) = k { t } else { "" }
    }
}

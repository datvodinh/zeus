import Foundation

/// The rows of a group of steps opened in place on the phone (design system 66): steps of one kind in a row are one
/// row, and each row says how it ended in words the steps already have.
public enum StepRows {
    /// A step as the rows read it: the call, and the label of a computer step when the thread kept one.
    public struct Input: Sendable, Equatable {
        public var id: String
        public var fact: CallFact
        public var computerLabel: String

        public init(id: String, fact: CallFact, computerLabel: String = "") {
            self.id = id
            self.fact = fact
            self.computerLabel = computerLabel
        }

        var group: String { computerLabel.isEmpty ? fact.kind : "computer" }
    }

    public struct Row: Sendable, Equatable {
        public var group: String
        public var ids: [String]
        public var words: String
        public var running = false
        public var failed = false
        /// The lines an edit row added and removed, in all its edits; nil when it changed none.
        public var changed: (added: Int, removed: Int)?
        /// The files an edit or a read row names, once each, as the steps typed them.
        public var files: [String] = []

        public var stat: String { changed.map { "+\($0.added) \u{2212}\($0.removed)" } ?? "" }

        public static func == (a: Self, b: Self) -> Bool {
            a.group == b.group && a.ids == b.ids && a.words == b.words && a.running == b.running && a.failed == b.failed
                && a.changed?.added == b.changed?.added && a.changed?.removed == b.changed?.removed && a.files == b.files
        }
    }

    /// Steps of one kind in a row become one row ("Read 5 files"). A step still running or failed is a row of its own:
    /// its dots or its x must not be lost in a count. So is each step on a computer's screen, which has its own picture.
    public static func merge(_ steps: [Input], inTurn: Bool) -> [Row] {
        var out: [Row] = []
        var run: [Input] = []
        func close() {
            if !run.isEmpty { out.append(row(run)) }
            run = []
        }
        for s in steps {
            let alone = (inTurn && s.fact.running) || s.fact.failed || s.group == "computer"
            if alone {
                close()
                run = [s]
                close()
            } else if let first = run.first, first.group != s.group {
                close()
                run = [s]
            } else {
                run.append(s)
            }
        }
        close()
        return out
    }

    private static func row(_ run: [Input]) -> Row {
        let first = run[0]
        var row = Row(group: first.group, ids: run.map(\.id), words: "")
        let running = run.count == 1 && first.fact.running
        row.running = running
        row.failed = run.contains { $0.fact.failed }
        if run.count == 1 {
            row.words =
                first.computerLabel.isEmpty
                ? CallWords.title(first.fact, now: running) : CallWords.tense(first.computerLabel, now: running)
        } else {
            row.words = CallWords.summary(run.map(\.fact))
        }
        if first.group == "edit" {
            let diffs = run.map { CallWords.diffCounts($0.fact.diff) }
            if run.contains(where: { !$0.fact.diff.isEmpty }) {
                row.changed = (diffs.reduce(0) { $0 + $1.added }, diffs.reduce(0) { $0 + $1.removed })
            }
        }
        if first.group == "edit" || first.group == "read" {
            var seen: Set<String> = []
            row.files = run.map(\.fact.file).filter { !$0.isEmpty && seen.insert($0).inserted }
        }
        return row
    }

    /// A group's line: "Ran 14 steps" and, when any failed, "1 failed"; while a step runs it is that step's own words.
    public static func line(_ entries: [CallWords.Entry], inTurn: Bool, blocked: Bool) -> CallWords.Line? {
        guard let line = CallWords.line(entries, inTurn: inTurn, blocked: blocked) else { return nil }
        let calls = entries.compactMap { if case .call(let c) = $0 { c } else { nil } }
        if calls.isEmpty || line.running || (inTurn && calls.contains(where: \.running)) { return line }
        return CallWords.Line(words: "Ran \(calls.count) \(calls.count == 1 ? "step" : "steps")", failed: line.failed)
    }

    /// How a step ended, in the words it already has: the tests a command counted, a failure, and how long it took.
    public static func outcome(_ fact: CallFact, tookMs: Int64?) -> String {
        let time = tookMs.map { took($0) }
        let counts = tests(fact.output)
        if fact.kind == "execute", !counts.isEmpty {
            return time.map { "\(counts). Took \($0)." } ?? "\(counts)."
        }
        if fact.failed { return time.map { "Failed after \($0)" } ?? "Failed" }
        return time.map { "Took \($0)." } ?? ""
    }

    /// "38 passed, 2 failed" when the command printed both counts, or the one it printed.
    static func tests(_ output: String) -> String {
        let counts = ["passed", "failed"].compactMap { word -> String? in
            guard let r = output.range(of: "\\d+ \(word)", options: .regularExpression) else { return nil }
            return String(output[r])
        }
        return counts.joined(separator: ", ")
    }

    /// "1 second", "12 seconds", "2 minutes 5 seconds".
    public static func took(_ ms: Int64) -> String {
        let s = max(1, Int((Double(ms) / 1000).rounded()))
        func unit(_ n: Int, _ word: String) -> String { "\(n) \(word)\(n == 1 ? "" : "s")" }
        if s < 60 { return unit(s, "second") }
        if s < 3600 { return s.isMultiple(of: 60) ? unit(s / 60, "minute") : "\(unit(s / 60, "minute")) \(unit(s % 60, "second"))" }
        return (s / 60).isMultiple(of: 60) ? unit(s / 3600, "hour") : "\(unit(s / 3600, "hour")) \(unit(s / 60 % 60, "minute"))"
    }

    /// The names of the files a read row opened: the first few, then how many more.
    public static func names(_ files: [String], shown: Int = 3) -> String {
        let names = files.map { String($0.replacingOccurrences(of: "\\", with: "/").split(separator: "/").last ?? Substring($0)) }
        let head = Array(names.prefix(shown))
        let more = names.count - head.count
        let list = head.count > 1 ? head.dropLast().joined(separator: ", ") + (more > 0 ? ", " : " and ") + head[head.count - 1] : head.joined()
        return more > 0 ? "\(list) and \(more) more" : list
    }
}

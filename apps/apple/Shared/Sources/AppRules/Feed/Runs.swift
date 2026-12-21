/// Which rows of a feed carry no label of their own (design system 70 and 73): a message right under another from
/// the same speaker, so the coordinator's Mochi and name, or a thread's label, start a run of its messages and are
/// not on every one.
public enum Runs {
    /// `speakers` holds the drawn rows in order: "coordinator", "thread:<id>", or "" for a row that is no one's
    /// message (yours, a question, a "Sent to" row), which ends a run. A time mark above a row ends one too.
    public static func continued(_ speakers: [String], marked: Set<Int> = []) -> Set<Int> {
        var out: Set<Int> = []
        var last = ""
        for (i, s) in speakers.enumerated() {
            if !s.isEmpty, !marked.contains(i), s == last { out.insert(i) }
            last = s
        }
        return out
    }
}

/// Long words in a gray bubble fold. The coordinator's brief at a thread's start runs long,
/// and so can a note it sends the thread later, so one taller than six lines of the chat's text is shown to that
/// height with Show more.
public enum BriefFold {
    /// The lines a brief or a note shows folded.
    public static let briefLines = 6

    /// How far past the folded height words must run before they fold: Show more never opens a line or two.
    public static let slack = 1.0 / 3

    public static func folds(whole: Double, cap: Double) -> Bool {
        cap > 0 && whole > cap * (1 + slack)
    }

    /// The guess before the words are measured, so long ones are never drawn whole first.
    public static func likely(_ text: String) -> Bool {
        text.count > briefLines * 60 || text.split(separator: "\n", omittingEmptySubsequences: false).count > briefLines + 2
    }
}

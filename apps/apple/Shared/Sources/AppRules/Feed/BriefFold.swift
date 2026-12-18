/// Long words in a gray bubble fold (design system 67 and 68). The coordinator's brief at a thread's start runs long,
/// and so can a note it sends the thread later, so one taller than six lines of the chat's text is shown to that
/// height with Show more; a message sent on to a thread shows two lines in the chat.
public enum BriefFold {
    /// The lines a brief or a note shows folded, and a message sent on to a thread.
    public static let briefLines = 6
    public static let relayLines = 2

    /// How far past the folded height words must run before they fold: Show more never opens a line or two.
    public static let slack = 1.0 / 3

    public static func folds(whole: Double, cap: Double) -> Bool {
        cap > 0 && whole > cap * (1 + slack)
    }

    /// The guess before the words are measured, so long ones are never drawn whole first.
    public static func likely(_ text: String, lines: Int = briefLines) -> Bool {
        text.count > lines * 60 || text.split(separator: "\n", omittingEmptySubsequences: false).count > lines + 2
    }
}

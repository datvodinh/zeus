/// The coordinator's brief at a thread's start (design system 67): briefs run long, so one taller than six lines of
/// the chat's text is shown to that height with Show more.
public enum BriefFold {
    /// How far past the folded height a brief must run before it folds: Show more never opens a line or two.
    public static let slack = 1.0 / 3

    public static func folds(whole: Double, cap: Double) -> Bool {
        cap > 0 && whole > cap * (1 + slack)
    }

    /// The guess before the brief is measured, so a long one is never drawn whole first.
    public static func likely(_ text: String) -> Bool {
        text.count > 360 || text.split(separator: "\n", omittingEmptySubsequences: false).count > 8
    }
}

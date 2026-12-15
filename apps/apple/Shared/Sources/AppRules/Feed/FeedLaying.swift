/// How a feed lays out its rows and where it stands as it opens (docs/product/apps.md, A feed opens on its end).
/// A lazy stack guesses the heights of rows it has not drawn; among a thread's few rows, one line beside an answer
/// many screens long, the guess is far off and the feed opened on an empty stretch. A short feed is laid out whole.
public enum FeedLaying {
    /// A feed opens whole at this many rows or fewer.
    public static let whole = 24
    /// A feed laid out whole turns lazy past this many rows: it grew while open, and drawing every row on each new
    /// word would cost more than the guess does among many rows.
    public static let most = 48

    /// Whether the feed's stack is lazy. `was` is nil as the feed opens; once lazy it stays lazy, so the stack is
    /// rebuilt at most once.
    public static func lazy(rows: Int, was: Bool?) -> Bool {
        guard let was else { return rows > whole }
        return was || rows > most
    }

    /// How long after it opens a feed still moves itself to its end when its height changes.
    public static let settleMs = 1500
    /// How many times it does: a stack whose guess keeps changing must not hold the feed in a loop.
    public static let settles = 8

    /// Whether the feed moves to its end now. Never once you have touched it, and never while it is showing a row
    /// that search found.
    public static func settle(touched: Bool, revealing: Bool, sinceOpenMs: Int, done: Int) -> Bool {
        !touched && !revealing && sinceOpenMs >= 0 && sinceOpenMs < settleMs && done < settles
    }
}

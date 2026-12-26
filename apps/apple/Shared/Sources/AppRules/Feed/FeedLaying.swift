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
    public static let settles = 12
    /// When, after it opens, a feed looks at where it stands once more even if nothing changed. A page that opens
    /// inside a moving transition can be placed before it has its real size, and then nothing tells it to move.
    public static let looksMs = [120, 350, 700]

    /// Whether the feed moves to its end now. Never once you have touched it, and never while it is showing a row
    /// that search found.
    public static func settle(touched: Bool, revealing: Bool, sinceOpenMs: Int, done: Int) -> Bool {
        !touched && !revealing && sinceOpenMs >= 0 && sinceOpenMs < settleMs && done < settles
    }

    public static let holdMs = 700

    public static func holds(near: Bool, moving: Bool, revealing: Bool, unfolding: Bool) -> Bool {
        near && !moving && !revealing && !unfolding
    }

    /// Whether the feed stands where none of it shows, past its end or before its start. Left alone it would stay
    /// an empty page until you scroll, so a feed at rest that finds itself there moves to its end.
    public static func adrift(content: Double, top: Double, bottom: Double) -> Bool {
        content > 0 && (top >= content || bottom <= 0)
    }

    /// Whether the feed is at its end, give or take a row: new activity keeps it there. `fromEnd` is how much of the
    /// feed lies below what shows, negative where the bars under it leave it room.
    public static func near(fromEnd: Double) -> Bool {
        fromEnd <= 80
    }

    /// Whether the feed is far enough from its end for the arrow that leads back: most of the room it shows in, and
    /// never less than 240.
    public static func far(fromEnd: Double, room: Double) -> Bool {
        fromEnd > max(240, room * 0.6)
    }

    /// Whether the arrow's jump to the end is animated: only from rest. A flick's glide keeps its own motion over an
    /// animated jump, and the tap seemed to do nothing, so while the feed still moves the jump is instant.
    public static func jumpAnimated(moving: Bool) -> Bool {
        !moving
    }
}

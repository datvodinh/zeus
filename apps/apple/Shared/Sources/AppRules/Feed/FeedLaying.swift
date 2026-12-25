/// How a feed lays out its rows and where it stands as it opens (docs/product/apps.md, A feed opens on its end).
/// A lazy stack guesses the heights of rows it has not drawn; among a thread's few rows, one line beside an answer
/// many screens long, the guess is far off and the feed opened on an empty stretch. A short feed is laid out whole.
public enum FeedLaying {
    /// A feed opens whole at this many rows or fewer.
    public static let whole = 24
    /// A feed laid out whole turns lazy past this many rows: it grew while open, and drawing every row on each new
    /// word would cost more than the guess does among many rows.
    public static let most = 48

    /// Whether the feed's stack is lazy, all of it: with rows laid out whole beside a lazy stack SwiftUI guessed its
    /// height anew in lumps, and the page jumped on the way up. `was` is nil as the feed opens. Once lazy it stays lazy.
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
    public static let looksMs = [30, 70, 120, 200, 350, 700]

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

    /// Whether the feed is at its end, give or take a row: new activity and the keyboard keep it there. `left` is how
    /// far it can still scroll down, the bars and the keyboard under it counted in.
    public static func near(left: Double) -> Bool {
        left <= 80
    }

    /// Whether a feed that belonged at its end still does, `left` away from it. What grows there or gets its real height
    /// does not change that. Only you take it away: with a finger or a key, or by opening a row or asking for one.
    public static func stays(near: Bool, left: Double, taken: Bool) -> Bool {
        Self.near(left: left) || near && !taken
    }

    /// How long a feed rests away from its end before it goes back there by itself: longer than any movement of ours.
    public static let strayMs = 600

    /// Whether the feed stands away from its end though nobody moved it: its rows got their real heights only after it
    /// had opened there. Never once you have touched it.
    public static func strays(near: Bool, moving: Bool, still: Bool, touched: Bool, left: Double) -> Bool {
        near && !moving && !still && !touched && !Self.near(left: left)
    }

    /// Whether the feed is far enough from its end for the arrow that leads back: most of the room it shows in, and
    /// never less than 240.
    public static func far(left: Double, room: Double) -> Bool {
        left > max(240, room * 0.6)
    }

    /// How long a feed is open before what comes slides in: until then it is still being laid out.
    public static let restsMs = 400

    /// Whether rows slide to their new place when something is added at the end: only while the feed stands there at
    /// rest, and not while it unfolds a row or changes its width.
    public static func rides(near: Bool, moving: Bool, still: Bool, sinceOpenMs: Int) -> Bool {
        near && !moving && !still && sinceOpenMs >= restsMs
    }

    /// How high the message box and the space around it are while you write.
    public static let box = 115.0

    /// Whether the feed goes to its new end at once and is drawn on the way there, when the box or the keyboard under it
    /// changes its height from `was` to `low`. That is for one that does not fit under its header, on a `page` this high.
    /// One that fits is moved by SwiftUI with every frame. A second movement on top threw its messages off the screen.
    public static func glides(high: Double, page: Double, was: Double, low: Double, keyboard: Double) -> Bool {
        guard low > was else { return high > page }
        return high > page - max(low, keyboard > 0 ? keyboard + box : 0)
    }

    /// How long after the last change a movement that SwiftUI began stays its own.
    public static let followsMs = 600

    /// How far rows slide at most. A long answer that comes at once takes the last part of the way, not a whole screen.
    public static let rideMost = 160.0
}

/// How a feed lays out its rows and where it stands as it opens (docs/product/apps.md, A feed opens on its end).
/// A lazy stack guesses the heights of rows it has not drawn. A feed that was lazy down to its end opened above it and
/// jumped there, so its last rows are laid out whole and only the ones before them as you scroll.
public enum FeedLaying {
    /// A feed of this many rows or fewer is laid out whole.
    public static let whole = 24
    /// Past this many rows laid out whole the older ones turn lazy: drawing them all on each new word costs too much.
    public static let most = 48
    /// How many lines the rows laid out whole hold in a longer feed: more than the tallest window shows.
    public static let screen = 72

    /// Where the rows laid out whole begin. `was` is where the first of them stands now, nil as the feed opens.
    /// Away from its end nothing changes: a row that goes over to the other stack is built anew.
    public static func cut(rows: Int, was: Int?, atEnd: Bool, lines: (Int) -> Int) -> Int {
        if let was, was <= rows, !atEnd || rows - was <= most { return was }
        guard rows > whole else { return 0 }
        var cut = rows
        var have = 0
        while cut > 0, have < screen {
            cut -= 1
            have += max(2, lines(cut))
        }
        return cut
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

    /// Whether the feed is at its end, give or take a row: new activity and the keyboard keep it there. `left` is how
    /// far it can still scroll down, the bars and the keyboard under it counted in.
    public static func near(left: Double) -> Bool {
        left <= 80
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

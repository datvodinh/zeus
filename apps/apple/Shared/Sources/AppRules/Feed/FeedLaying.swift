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

    /// The step of a feed's own clock. It takes one step after another only while the app has time for them: a page still
    /// busy laying out its rows has not been open for long, whatever the time says.
    public static let tickMs = 50
    /// How long after it opens a feed still moves itself to its end when its height changes.
    public static let settleMs = 1500
    /// How many times it does: a stack whose guess keeps changing must not hold the feed in a loop.
    public static let settles = 12
    /// When, after it opens, a feed looks at where it stands once more even if nothing changed. A page that opens
    /// inside a moving transition can be placed before it has its real size, and then nothing tells it to move.
    public static let looksMs = [50, 100, 150, 200, 350, 700]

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

    /// Whether the arrow says that there is something new: more to read came while you were further up. An agent that
    /// starts or stops working changes the feed's end too, and nothing is new then.
    public static func fresh(near: Bool, was: Int, now: Int) -> Bool {
        !near && now > was
    }

    /// How long after it opens a feed comes to rest, at the earliest.
    public static let restsMs = 400
    /// And how long none of its rows has moved by then.
    public static let laidMs = 250

    /// Whether a feed that opened has come to rest. Until then a row that gets its real height puts the others right at
    /// once: they slid there on a slow iPhone, and the page showed a gap on the way.
    public static func rests(sinceOpenMs: Int, sinceLaidMs: Int) -> Bool {
        sinceOpenMs >= settleMs || sinceOpenMs >= restsMs && sinceLaidMs >= laidMs
    }

    /// Whether rows slide to their new place when something is added at the end: only while the feed stands there at
    /// rest, and not while it unfolds a row or changes its width.
    public static func rides(near: Bool, moving: Bool, still: Bool, rests: Bool) -> Bool {
        near && !moving && !still && rests
    }

    /// Whether the feed goes along with the box and the keyboard under it. As it opens they only find their places.
    public static func follows(near: Bool, moving: Bool, still: Bool, sinceOpenMs: Int) -> Bool {
        near && !moving && !still && sinceOpenMs >= restsMs
    }

    /// How far a feed drops at once as something in it folds: it has less to scroll then than you had scrolled, and the
    /// scroll view takes it to its new end. `left` is how far it could still scroll down before.
    public static func drops(was: Double, now: Double, least: Double, left: Double) -> Double {
        max(0, max(was, least) - max(now, least) - max(0, left))
    }

    /// How long the page over the box keeps its height before a feed takes a lower one on.
    public static let quietMs = 300

    /// How high a feed is at least: as high as the page over the box, so one that fits stands at its end like a long one.
    /// It takes a higher page on at once and a lower one when that `rests`, and with the keyboard up it is as high as the
    /// page will be without it. The system moves a feed with the keyboard, but twice if its height changes in that step.
    public static func least(was: Double, page: Double, keyboard: Double, rests: Bool) -> Double {
        guard rests else { return max(was, page) }
        return keyboard > 0 ? max(was, page + keyboard) : page
    }

    /// How far rows slide at most when something new comes. A long answer that comes at once takes the last part of the
    /// way, not a whole screen.
    public static let rideMost = 160.0

    /// How far a row slides whose place moved up by this much, or down by less than nothing. It goes all of its way when
    /// something left or when you opened it yourself: a part of it would be a jump first.
    public static func way(_ by: Double, yours: Bool) -> Double {
        yours ? by : min(by, rideMost)
    }
}

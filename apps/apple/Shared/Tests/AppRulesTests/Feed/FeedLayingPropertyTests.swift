import AppRules
import Testing

/// A thread opened on an empty page, or with its last lines behind the message box (PR 233 and the one after it):
/// the feed was placed once, before its rows and the box under it had their sizes. While a feed opens every change
/// moves it to its end, at most `settles` times and never after a touch; it is adrift exactly when none of it shows.
struct FeedLayingPropertyTests {
    private static let runs = 1_000

    @Test func aFeedKeepsToItsEndWhileItOpensAndNeverAfterATouch() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var touched = false
            var done = 0
            var at = 0
            var moved: [Int] = []
            for step in 0..<60 {
                at += rng.next(120)
                if rng.next(25) == 0 { touched = true }
                let revealing = rng.next(10) == 0
                let moves = FeedLaying.settle(touched: touched, revealing: revealing, sinceOpenMs: at, done: done)
                if touched || revealing || at >= FeedLaying.settleMs {
                    try #require(!moves, "seed \(seed), step \(step): it moved after a touch, a search or its opening")
                } else {
                    try #require(moves == (done < FeedLaying.settles), "seed \(seed), step \(step): a change while it opens moves it")
                }
                if moves {
                    done += 1
                    moved.append(at)
                }
            }
            try #require(done <= FeedLaying.settles, "seed \(seed): it moved \(done) times")
            try #require(moved.allSatisfy { $0 < FeedLaying.settleMs }, "seed \(seed): it moved at \(moved)")
        }
    }

    /// A long chat opened far above its end when another project was on screen before it: its rows got their heights
    /// while the page still moved in. Whatever the rows do, a feed at rest that nobody touched ends at its end, goes
    /// there in one move, and a touched one is left where it stands.
    @Test func aFeedNobodyTouchedComesToRestAtItsEnd() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var touched = false
            var left = 0.0
            for step in 0..<60 {
                if rng.next(40) == 0 { touched = true }
                if rng.next(3) == 0 { left = max(0, left + Double(rng.next(6_000)) - 2_000) }
                let moving = rng.next(6) == 0
                let still = rng.next(6) == 0
                let strays = { FeedLaying.strays(near: true, moving: moving, still: still, touched: touched, left: left) }
                let goes = strays()
                if goes {
                    try #require(!touched && !moving && !still, "seed \(seed), step \(step): it went to its end on its own under a hand")
                    left = 0
                }
                try #require(!strays(), "seed \(seed), step \(step): it would go to its end again and again")
                if !touched, !moving, !still { try #require(FeedLaying.near(left: left), "seed \(seed), step \(step): at rest \(left) from its end") }
            }
        }
    }

    /// A chat that opened at a message from a search could go to its end a moment later. Once you asked for a row far
    /// from the end, nothing that comes or gets its real height moves the feed, until you go to its end yourself.
    @Test func aRowYouAskedForStaysOnThePage() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var left = Double(81 + rng.next(6_000))
            var near = FeedLaying.stays(near: true, left: left, taken: true)
            for step in 0..<60 {
                let at = FeedLaying.restsMs + step * 40
                let moves = [
                    FeedLaying.settle(touched: true, revealing: false, sinceOpenMs: at, done: 0),
                    FeedLaying.strays(near: near, moving: false, still: false, touched: true, left: left),
                    FeedLaying.rides(near: near, moving: false, still: false, rests: true),
                    FeedLaying.follows(near: near, moving: false, still: false, sinceOpenMs: at),
                    FeedLaying.holds(near: near, moving: false, revealing: false, unfolding: false)
                ]
                try #require(!near && !moves.contains(true), "seed \(seed), step \(step): it left the row, \(left) from its end: \(moves)")
                left = max(81, left + Double(rng.next(900)) - 300)
                near = FeedLaying.stays(near: near, left: left, taken: false)
            }
            try #require(FeedLaying.stays(near: near, left: Double(rng.next(81)), taken: true), "seed \(seed): back at its end it stays there again")
        }
    }

    @Test func aFeedIsAdriftExactlyWhenNoneOfItShows() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let content = Double(rng.next(4_000))
            let top = Double(rng.next(8_000)) - 2_000
            let bottom = top + Double(1 + rng.next(1_200))
            let shows = top < content && bottom > 0
            let adrift = FeedLaying.adrift(content: content, top: top, bottom: bottom)
            try #require(adrift == (content > 0 && !shows), "seed \(seed): content \(content), on screen \(top) to \(bottom)")
        }
    }

    /// The messages of a short chat flew off the top of an iPhone as the keyboard went away, and later jumped at each of
    /// its steps: the feed changed its height in that step too. It never does, also one made under the keyboard, however
    /// the box grows and shrinks between two steps. At rest without the keyboard a feed that fits has nothing to scroll.
    @Test func aFeedKeepsItsHeightInEveryStepOfTheKeyboard() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let (tall, rows, covers) = (Double(560 + rng.next(700)), Double(rng.next(1_400)), Double(200 + rng.next(160)))
            var keyboard = rng.next(2) == 0 ? covers : 0
            var box = Double(50 + rng.next(60))
            var least = FeedLaying.least(was: 0, page: tall - box - keyboard, keyboard: keyboard, rests: true)
            for step in 0..<60 {
                let was = max(rows, tall - box - keyboard, least)
                switch rng.next(4) {
                case 0:
                    keyboard = keyboard > 0 ? 0 : covers
                    let now = max(rows, tall - box - keyboard, least)
                    try #require(now == was, "seed \(seed), step \(step): from \(was) to \(now) with the keyboard")
                case 1:
                    box = Double(50 + rng.next(200))
                    if keyboard > 0 { least = FeedLaying.least(was: least, page: tall - box - keyboard, keyboard: keyboard, rests: true) }
                default:
                    least = FeedLaying.least(was: least, page: tall - box - keyboard, keyboard: keyboard, rests: true)
                    let now = max(rows, tall - box - keyboard, least)
                    if keyboard == 0 { try #require(now == max(rows, tall - box), "seed \(seed), step \(step): \(now) to scroll in \(tall - box)") }
                }
                least = FeedLaying.least(was: least, page: tall - box - keyboard, keyboard: keyboard, rests: false)
            }
        }
    }

    /// A long chat opened with a gap in it on a slow iPhone: a row that got its real height late slid to its place.
    /// However late and however often rows do that, none slides within a moment of the last one. A feed comes to rest once
    /// they keep their places, at the latest as its opening ends, and stays at rest.
    @Test func rowsThatFindTheirPlaceAsAFeedOpensDoNotSlide() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let often = 2 + rng.next(12)
            var laid = 0
            var rested = false
            for at in stride(from: 0, through: FeedLaying.settleMs * 2, by: FeedLaying.tickMs) {
                let rests = FeedLaying.rests(sinceOpenMs: at, sinceLaidMs: at - laid)
                try #require(rests || !rested, "seed \(seed): it was at rest and is not at \(at)")
                try #require(rests || at < FeedLaying.settleMs, "seed \(seed): it is not at rest at \(at), though it opened long ago")
                if rests, at < FeedLaying.settleMs {
                    try #require(at >= FeedLaying.restsMs && at - laid >= FeedLaying.laidMs, "seed \(seed): at rest at \(at), \(at - laid) after a row moved")
                }
                rested = rests
                if !rests, rng.next(often) == 0 { laid = at }
            }
        }
    }

    /// In a chat that fits on the page everything above a row jumped as that row unfolded or left. Whatever leaves a feed
    /// and whatever you open in it, a row starts where it stood. When something long comes by itself it starts closer to
    /// its new place, at most `rideMost` away, and never beyond the old one.
    @Test func aRowStartsWhereItStoodUnlessSomethingLongComesByItself() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            var stood = Double(rng.next(1_400))
            for step in 0..<60 {
                let by = Double(rng.next(4_000)) - 2_000
                let yours = rng.next(3) == 0
                let place = stood - by
                let starts = place + FeedLaying.way(by, yours: yours)
                if by <= FeedLaying.rideMost || yours {
                    try #require(starts == stood, "seed \(seed), step \(step): \(by) to go, and it jumped \(starts - stood) first")
                } else {
                    try #require(starts == place + FeedLaying.rideMost, "seed \(seed), step \(step): \(by) to go, from \(starts - place) away")
                }
                stood = place
            }
        }
    }

    /// The arrow stayed up over a long chat that opened at its end (1.5.1). Where a feed stands is a rule of its
    /// numbers: at or past its end it is near and never far, far is never near, and moving toward the end turns
    /// neither answer the wrong way.
    @Test func aFeedIsFarOnlyWellAwayFromItsEnd() throws {
        for seed in 1...UInt64(Self.runs) {
            var rng = SplitMix(seed)
            let room = Double(rng.next(1_400))
            let left = Double(rng.next(6_000)) - 400
            let far = FeedLaying.far(left: left, room: room)
            let near = FeedLaying.near(left: left)
            try #require(!(far && near), "seed \(seed): \(left) from its end in \(room) is both near and far")
            if left <= 0 { try #require(near && !far, "seed \(seed): at its end, \(left), in \(room)") }
            let closer = left - Double(rng.next(500))
            if !far { try #require(!FeedLaying.far(left: closer, room: room), "seed \(seed): closer, \(closer), turned far") }
            if near { try #require(FeedLaying.near(left: closer), "seed \(seed): closer, \(closer), stopped being near") }
        }
    }
}

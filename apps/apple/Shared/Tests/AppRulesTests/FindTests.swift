import AppRules
import Testing

/// Command F in a chat or a thread: which messages hold the words, the count, stepping through them, and which column
/// the bar opens in.
struct FindTests {
    private let said = [
        Said(id: "a", text: "Can you check the checkout tests before the release?", mine: true),
        Said(id: "b", text: "The checkout tests pass. Two are slow: the Currency one takes 14 s.", mine: false),
        Said(id: "c", text: "Fix the currency rounding first.", mine: true)
    ]

    @Test func matchesIgnoreCaseAndStartOnTheNewest() {
        var f = Finder()
        f.search("CURRENCY", in: said)
        #expect(f.hits == ["b", "c"])
        #expect(f.current == "c", "the chat sits at the bottom, so the newest match is first")
        #expect(f.count == "2 of 2")
    }

    @Test func nextGoesDownAndPreviousUpEachWrapping() {
        var f = Finder()
        f.search("the", in: said)
        #expect(f.hits == ["a", "b", "c"])
        #expect(f.count == "3 of 3")
        f.previous()
        #expect(f.current == "b")
        #expect(f.count == "2 of 3")
        f.next()
        f.next()
        #expect(f.current == "a", "next past the newest wraps to the oldest")
        f.previous()
        #expect(f.current == "c", "previous past the oldest wraps to the newest")
    }

    @Test func emptyWordsFindNothingAndSayNothing() {
        var f = Finder()
        f.search("   ", in: said)
        #expect(f.hits.isEmpty)
        #expect(f.current == nil)
        #expect(f.count.isEmpty)
        f.next()
        #expect(f.current == nil)
    }

    @Test func wordsFoundNowhereSaySo() {
        var f = Finder()
        f.search("refund", in: said)
        #expect(f.current == nil)
        #expect(f.count == "No matches")
    }

    @Test func spacesAroundTheWordsAreLeftOut() {
        var f = Finder()
        f.search(" rounding ", in: said)
        #expect(f.hits == ["c"])
    }

    @Test func aNewMessageKeepsTheCurrentMatch() {
        var f = Finder()
        f.search("currency", in: said)
        f.previous()
        #expect(f.current == "b")
        f.update(said + [Said(id: "d", text: "Currency fixed.", mine: false)])
        #expect(f.hits == ["b", "c", "d"])
        #expect(f.current == "b")
        #expect(f.count == "1 of 3")
    }

    @Test func aCurrentMatchThatGoesMovesToTheNewest() {
        var f = Finder()
        f.search("currency", in: said)
        f.previous()
        f.update(said.filter { $0.id != "b" })
        #expect(f.current == "c")
        f.update([])
        #expect(f.current == nil)
        #expect(f.count == "No matches")
    }

    /// For any feed and any steps, the current match is always one of the hits, the count names its place, and n
    /// steps forward then n back return to where it was.
    @Test func property() throws {
        let words = ["tests", "currency", "Fix", "slow", "the"]
        for seed in 1...UInt64(500) {
            var rng = Seq(seed)
            let feed = (0..<Int(rng.next(12))).map { i in
                Said(id: "m\(i)", text: (0..<3).map { _ in words[Int(rng.next(5))] }.joined(separator: " "), mine: rng.next(2) == 0)
            }
            var f = Finder()
            f.search(words[Int(rng.next(5))], in: feed)
            for _ in 0..<20 {
                let n = Int(rng.next(6))
                let start = f.current
                for _ in 0..<n { f.next() }
                for _ in 0..<n { f.previous() }
                try #require(f.current == start, "seed \(seed): \(n) steps there and back moved the match")
                if rng.next(2) == 0 { f.next() } else { f.previous() }
                guard let c = f.current else {
                    try #require(f.hits.isEmpty, "seed \(seed): hits but no current match")
                    continue
                }
                let i = try #require(f.hits.firstIndex(of: c), "seed \(seed): the current match is not a hit")
                try #require(f.count == "\(i + 1) of \(f.hits.count)", "seed \(seed): \(f.count)")
            }
        }
    }

    @Test func onThePhoneTheBarOpensInTheChatOrThreadOnTop() {
        #expect(FindPlace.phone(top: .chat("p")) == .chat("p"))
        #expect(FindPlace.phone(top: .thread("t")) == .thread("t"))
        #expect(FindPlace.phone(top: .overview("p")) == nil)
        #expect(FindPlace.phone(top: nil) == nil)
    }

    @Test func onTheDeskTheBarOpensWhereYouLastTyped() {
        #expect(FindPlace.desk(chat: "p", pane: nil, typedIn: nil) == .chat("p"))
        #expect(FindPlace.desk(chat: "p", pane: .thread("t"), typedIn: nil) == .chat("p"), "the main column first")
        #expect(FindPlace.desk(chat: "p", pane: .thread("t"), typedIn: .thread("t")) == .thread("t"))
        #expect(FindPlace.desk(chat: "p", pane: .thread("t"), typedIn: .chat("p")) == .chat("p"))
        #expect(
            FindPlace.desk(chat: "p", pane: .overview("p"), typedIn: .thread("t")) == .chat("p"),
            "a thread no longer in the pane is not where you are")
    }

    @Test func onTheDeskWithNoChatNothingOpens() {
        #expect(FindPlace.desk(chat: nil, pane: nil, typedIn: .chat("p")) == nil, "Inbox, Schedules or Machines")
    }
}

/// A seeded generator (SplitMix64), so a failing seed replays the same steps.
private struct Seq {
    private var state: UInt64
    init(_ seed: UInt64) { state = seed }
    mutating func next(_ below: UInt64) -> UInt64 {
        state &+= 0x9E37_79B9_7F4A_7C15
        var z = state
        z = (z ^ (z >> 30)) &* 0xBF58_476D_1CE4_E5B9
        z = (z ^ (z >> 27)) &* 0x94D0_49BB_1331_11EB
        return (z ^ (z >> 31)) % below
    }
}

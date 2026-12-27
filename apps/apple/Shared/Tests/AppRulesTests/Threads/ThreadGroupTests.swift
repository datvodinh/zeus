import AppRules
import Testing

struct ThreadGroupTests {
    private struct Row: Identifiable, Equatable {
        let id: String
        var group: ThreadGroup
    }

    private static func lines(_ rows: [Row], most: Int? = 5) -> [String] { ThreadGroup.lines(rows, most: most, group: \.group).map(\.id) }

    @Test func aThreadStandsWithTheOnesThatWantTheSameOfYou() {
        #expect(ThreadIs.allCases.map(ThreadGroup.init) == [.asks, .works, .works, .works, .asks, .done])
        #expect(ThreadGroup.allCases.map(\.rawValue) == ["Needs you", "Working", "Done"])
    }

    @Test func theGroupsAreOneListOfLines() {
        #expect(Self.lines([]).isEmpty)
        #expect(
            Self.lines([Row(id: "a", group: .done), Row(id: "b", group: .asks), Row(id: "c", group: .done)])
                == ["head Needs you", "b", "head Done", "a", "c"])
        let seven = (1...7).map { Row(id: "\($0)", group: .done) }
        #expect(Self.lines(seven) == ["head Done", "1", "2", "3", "4", "5", "more"])
        #expect(Self.lines(seven, most: nil).last == "7")
        #expect(Self.lines(Array(seven.prefix(6))).last == "6")
    }

    @Test func aListShowsAsManyDoneThreadsAsItsRoomHolds() {
        let sizes = ThreadGroup.Heights(first: 40, head: 50, more: 30)
        func fits(_ done: Int, _ busy: Int = 0, room: Double) -> Int {
            let rows = (0..<done).map { Row(id: "d\($0)", group: .done) } + (0..<busy).map { Row(id: "b\($0)", group: .works) }
            return ThreadGroup.fits(rows, room: room, sizes: sizes, group: \.group) { _ in 60 }
        }
        #expect(fits(20, room: 40 + 8 * 60 + 30) == 8)
        #expect(fits(20, room: 40 + 8 * 60 + 29) == 7)
        #expect(fits(8, room: 40 + 8 * 60) == 8, "the last one needs no line under it")
        #expect(fits(20, 2, room: 40 + 50 + 8 * 60 + 30) == 6)
        #expect(fits(20, room: 100) == ThreadGroup.least)
        #expect(fits(0, 3, room: 1000) == ThreadGroup.least)
    }

    /// Whatever becomes of the threads, each is one row under one head, by one id that says nothing of its group.
    @Test(arguments: UInt64(1)...60) func aThreadIsTheSameRowInEveryGroup(_ seed: UInt64) {
        var r = SplitMix(seed)
        var rows = (0..<r.next(14)).map { Row(id: "th\($0)", group: r.pick(ThreadGroup.allCases)) }
        for _ in 0..<20 where !rows.isEmpty {
            rows[r.next(rows.count)].group = r.pick(ThreadGroup.allCases)
            let lines = ThreadGroup.lines(rows, most: 5, group: \.group)
            #expect(Set(lines.map(\.id)).count == lines.count)
            var under: ThreadGroup?
            var hidden = 0
            for (at, line) in lines.enumerated() {
                switch line {
                case .head(let group, let count, let first):
                    under = group
                    #expect(first == (at == 0))
                    #expect(count == rows.filter { $0.group == group }.count)
                case .row(let row):
                    #expect(row.group == under)
                    #expect(line.id == row.id)
                case .more(let count):
                    hidden = count
                    #expect(under == .done && at == lines.count - 1 && count > 1)
                }
            }
            #expect(lines.filter { !$0.id.hasPrefix("head") && $0.id != "more" }.count + hidden == rows.count)
        }
    }
}

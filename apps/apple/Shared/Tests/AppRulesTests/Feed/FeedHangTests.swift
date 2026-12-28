import AppRules
import Testing

/// The web app has the same table (`feed/hang.test.ts`).
struct FeedHangTests {
    private static let second: Int64 = 1_000

    private static func said(_ s: Int64) -> FeedHang.Row { FeedHang.Row(.words, at: s * second) }
    private static func line(_ s: Int64, alone: Bool = false) -> FeedHang.Row { FeedHang.Row(.line(alone: alone), at: s * second) }
    private static func step(_ s: Int64) -> FeedHang.Row { FeedHang.Row(.steps, at: s * second) }
    private static func other(_ s: Int64) -> FeedHang.Row { FeedHang.Row(.other, at: s * second) }

    /// Each group by its places, with the lines under it between brackets.
    private static func drawn(_ rows: [FeedHang.Row]) -> [String] {
        FeedHang.groups(rows).map { group in
            let over = group.over.map(String.init).joined(separator: "+")
            return group.lines.isEmpty ? over : "\(over)(\(group.lines.map(String.init).joined(separator: " ")))"
        }
    }

    private static let cases: [(String, [FeedHang.Row], [String])] = [
        ("a thread it starts after its words", [said(0), line(5)], ["0(1)"]),
        ("a thread it starts before its words", [line(0), said(9)], ["1(0)"]),
        ("several, and what it told another", [line(0), said(9), line(12), line(13)], ["1(0 2 3)"]),
        ("steps between them do not part them", [said(0), step(2), line(5)], ["0(2)", "1"]),
        ("steps after a thread stand over it, so the words come right above it", [step(0), line(1), step(3), said(9)], ["0+2", "3(1)"]),
        ("steps after a thread without any before it", [line(1), step(3)], ["1", "(0)"]),
        ("the first of two messages has it", [line(0), said(9), said(10)], ["1(0)", "2"]),
        ("words of yours part them", [line(0), other(3), said(9)], ["(0)", "1", "2"]),
        ("words of a thread part them", [said(0), other(3), line(5)], ["0", "1", "(2)"]),
        ("nobody said anything", [other(0), line(5), line(6)], ["0", "(1 2)"]),
        ("a schedule started it", [said(0), line(5, alone: true), said(9)], ["0", "(1)", "2"]),
        ("one of a schedule and one of its own", [line(0), line(5, alone: true)], ["(0)", "(1)"])
    ]

    @Test(arguments: cases)
    func whatHangsUnderTheCoordinatorsWords(_ what: String, rows: [FeedHang.Row], groups: [String]) {
        #expect(Self.drawn(rows) == groups, "\(what)")
    }

    @Test func onlyWordsOfTheSameTurnHaveIt() {
        let near = FeedHang.near / Self.second
        #expect(Self.drawn([Self.said(0), Self.line(near)]) == ["0(1)"])
        #expect(Self.drawn([Self.said(0), Self.line(near + 1)]) == ["0", "(1)"])
        #expect(Self.drawn([Self.line(0), Self.said(near + 1)]) == ["(0)", "1"])
        #expect(Self.drawn([Self.line(0), Self.line(near), Self.said(2 * near)]) == ["2(0 1)"])
    }
}

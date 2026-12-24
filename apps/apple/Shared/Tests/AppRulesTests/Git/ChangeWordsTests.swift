import AppRules
import Foundation
import Testing

@Suite struct ChangeWordsTests {
    private let mixed = ["failed", "running", "passed", "passed"]

    @Test(arguments: [("failed", "1 check failed"), ("running", "1 check running"), ("passed", "2 checks passed"), ("none", ""), ("unknown", ""), ("", "")])
    func checksCountTheirOwnKind(_ state: String, _ want: String) {
        #expect(ChangeWords.checks(state, mixed) == want)
    }

    @Test func checksThatAreNotListedAreSaidWithoutANumber() {
        #expect(ChangeWords.checks("passed", []) == "Checks passed")
    }

    @Test(arguments: [
        ("open", false, "#7 into main."), ("draft", false, "#7 into main. A draft"), ("closed", false, "#7 into main. Closed"),
        ("merged", false, "#7 into main. Merged"), ("merged", true, "#7 into main. Merged just now")
    ])
    func aPullRequestSaysWhereItGoesAndHowItEnded(_ state: String, _ just: Bool, _ want: String) {
        #expect(ChangeWords.pull(7, into: "main", state: state, justMerged: just) == want)
    }

    @Test func aThreadsWorkSaysItsBranchOrThatItsMachineIsOff() throws {
        let at = try #require(Calendar.current.date(from: DateComponents(year: 2026, month: 12, day: 16, hour: 9, minute: 5)))
        let ms = Int64(at.timeIntervalSince1970 * 1000)
        func words(pushed: Bool = false, online: Bool = true, asOf: Int64 = 0) -> String {
            ChangeWords.work(on: "work/fix", pushed: pushed, machine: "Studio", online: online, asOfMs: asOf)
        }
        #expect(words() == "On work/fix, not pushed yet")
        #expect(words(pushed: true) == "On work/fix, no pull request yet")
        #expect(words(online: false) == "Studio is offline")
        #expect(words(online: false, asOf: ms) == "Studio is offline. As of \(Fmt.clock(ms))")
    }

    @Test func aFileWithoutLinesSaysWhy() {
        #expect(ChangeWords.noLines(binary: true, cut: false, was: "") == "Binary file")
        #expect(ChangeWords.noLines(binary: false, cut: true, was: "") == "Too large to show")
        #expect(ChangeWords.noLines(binary: false, cut: false, was: "a.ts") == "Was a.ts")
        #expect(ChangeWords.noLines(binary: false, cut: false, was: "") == "No changed lines")
    }

    @Test func aFileGoesByItsNameWithItsFolderWhereAnotherHasTheSameOne() {
        let paths = ["a/index.ts", "b/c/index.ts", "index.ts", "src/main.ts"]
        let names = ChangeWords.names(paths)
        #expect(paths.map { names[$0] } == ["a/index.ts", "c/index.ts", "index.ts", "main.ts"])
    }

    @Test func filesOpenUntilThereAreManyLines() {
        #expect(ChangeWords.openAtFirst([("a", 600), ("b", 400), ("c", 300), ("d", 5000)]) == ["a", "c"])
    }

    @Test func aSideWithoutLinesIsLeftOut() {
        #expect([GitWords.counts(6, 3), GitWords.counts(41, 0), GitWords.counts(0, 2), GitWords.counts(0, 0)] == ["+6 \u{2212}3", "+41", "\u{2212}2", ""])
    }
}

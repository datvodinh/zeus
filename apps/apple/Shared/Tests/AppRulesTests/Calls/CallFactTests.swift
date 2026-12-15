import AppRules
import Testing

/// A call's facts and the text its page shows.
struct CallFactTests {
    private func cmd(_ command: String, status: String = "completed", exit: Int32 = 0, output: String = "") -> CallFact {
        CallFact(native: "Bash", category: "execute", status: status, exitCode: exit, input: "{\"command\":\"\(command)\"}", output: output)
    }

    @Test func aShellCallIsACommandWhateverItsCategory() {
        #expect(CallFact(native: "Bash").kind == "execute")
        #expect(CallFact(native: "shell", category: "other").kind == "execute")
        #expect(CallFact(native: "Read", category: "read").kind == "read")
    }

    @Test func aCommandFailedWhenItExitedWithACode() {
        #expect(cmd("x", exit: 2).failed)
        #expect(!cmd("x", status: "in_progress", exit: 2).failed)
        #expect(CallFact(status: "failed").failed)
        #expect(!CallFact(exitCode: 3).failed)
    }

    @Test func whatItActedOn() {
        #expect(cmd("pnpm test").object == "pnpm test")
        #expect(CallFact(category: "read", input: "{\"file_path\":\"/work/src/a.ts\"}").object == "/work/src/a.ts")
        #expect(CallFact(category: "edit", path: "src/b.ts", diff: "+x").object == "src/b.ts")
        #expect(CallFact(category: "search", input: "{\"pattern\":\"onPay\"}").object == "onPay")
        #expect(CallFact(category: "fetch", input: "{\"url\":\"https://example.com/a\"}").object == "https://example.com/a")
        #expect(CallFact(category: "mcp", input: "{not json").object.isEmpty)
    }

    @Test func itsResultInAWord() {
        #expect(CallWords.result(CallFact(diff: "-old\n+new\n+more")) == "+2 \u{2212}1")
        #expect(CallWords.result(cmd("x", output: "2 failed, 10 passed")) == "2 failed")
        #expect(CallWords.result(cmd("x", output: "12 passed in 3s")) == "12 passed")
        #expect(CallWords.result(cmd("x", exit: 3)) == "exit 3")
        #expect(CallWords.result(CallFact(status: "failed")) == "failed")
        #expect(CallWords.result(cmd("x")).isEmpty)
    }

    @Test func timesAsThePageWritesThem() {
        #expect(CallWords.span(400) == "1s")
        #expect(CallWords.span(14000) == "14s")
        #expect(CallWords.span(372_000) == "6m 12s")
        #expect(CallWords.span(3_840_000) == "1h 4m")
        #expect(CallWords.duration(300) == "300 ms")
        #expect(CallWords.duration(4200) == "4.2 s")
        #expect(CallWords.duration(72000) == "1m 12s")
        #expect(CallWords.clock(2000) == "0:02")
        #expect(CallWords.clock(65000) == "1:05")
    }

    @Test func anInputLaidOutToRead() {
        #expect(CallFact(input: "{\"b\":1,\"a\":\"x/y\"}").prettyInput == "{\n  \"a\" : \"x/y\",\n  \"b\" : 1\n}")
        #expect(CallFact(input: "{}").prettyInput.isEmpty)
        #expect(CallFact(input: "").prettyInput.isEmpty)
        #expect(CallFact(input: "plain words").prettyInput == "plain words")
    }

    @Test func theLinesACallPrinted() {
        #expect(CallText.lines("a\n\nb\n\n") == ["a", "", "b"])
        #expect(CallText.lines(" \n").isEmpty)
        #expect(CallText.count(1) == "1 line")
        #expect(CallText.count(12) == "12 lines")
    }

    @Test func aDiffsRowsLeaveOutTheFileHeader() {
        let rows = CallText.diff("--- a/pay.ts\n+++ b/pay.ts\n@@ -1 +1 @@\n-old\n+new\n same")
        #expect(rows == [.init(sign: -1, text: "old"), .init(sign: 1, text: "new"), .init(sign: 0, text: "same")])
    }

    @Test func aFilesOwnLineNumbersMoveToTheGutter() {
        let numbered = CallText.file("   12\u{2192}let a = 1\n   13\u{2192}\n   14\u{2192}  b()")
        #expect(numbered == [.init(number: "12", text: "let a = 1"), .init(number: "13", text: ""), .init(number: "14", text: "  b()")])
        #expect(CallText.file("1\tone\n2\ttwo").map(\.number) == ["1", "2"])
        #expect(CallText.file("12 apples\nplain") == [.init(number: "", text: "12 apples"), .init(number: "", text: "plain")])
    }
}

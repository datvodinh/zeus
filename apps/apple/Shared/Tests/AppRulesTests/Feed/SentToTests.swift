import AppRules
import Testing

/// The coordinator's messages to threads gather in one "Sent to" row a turn, under its answer.
struct SentToTests {
    @Test func aTurnsMessagesGoUnderItsLastAnswer() {
        let kinds: [SentTo.Kind] = [.edge, .relay, .answer, .relay, .other, .answer, .other]
        #expect(SentTo.rows(kinds) == [5: [1, 3]])
    }

    @Test func aTurnWithNoAnswerKeepsThemWhereItsFirstWasSent() {
        let kinds: [SentTo.Kind] = [.edge, .other, .relay, .other, .relay]
        #expect(SentTo.rows(kinds) == [2: [2, 4]])
    }

    @Test func eachTurnGathersItsOwn() {
        let kinds: [SentTo.Kind] = [.edge, .answer, .relay, .edge, .relay, .edge, .relay, .answer, .edge, .answer]
        #expect(SentTo.rows(kinds) == [1: [2], 4: [4], 7: [6]])
    }

    @Test func aChatWithNothingSentOnHasNoRow() {
        #expect(SentTo.rows([]).isEmpty)
        #expect(SentTo.rows([.edge, .answer, .other, .edge, .answer]).isEmpty)
    }

    @Test func aMessageSentBeforeAnyTurnStandsAlone() {
        #expect(SentTo.rows([.relay, .relay, .edge]) == [0: [0, 1]])
    }

    @Test func aMessagesFirstWordsAreItsFirstLineWithoutMarks() {
        #expect(SentTo.firstWords("Rates applied, the export is running.") == "Rates applied, the export is running.")
        #expect(SentTo.firstWords("\n\n**Published.** `kyoto-trip` is live\nmore") == "Published. kyoto-trip is live")
        #expect(SentTo.firstWords("## Done\nall four") == "Done")
        #expect(SentTo.firstWords("- see [the PR](https://x.test/1)") == "see the PR")
        #expect(SentTo.firstWords("").isEmpty)
    }
}

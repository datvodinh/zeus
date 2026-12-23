import Testing

@testable import AppRules

@Test(
    "a turn says why it ended, unless it ended well",
    arguments: [
        ("", ""), ("completed", ""), ("end_turn", ""), ("interrupted", "Stopped"), ("cancelled", "Stopped"), ("limited", "Usage limit reached"),
        ("error", "Ended with an error"), ("max_turn_requests", "Max turn requests")
    ])
func turnEnds(reason: String, words: String) {
    #expect(TurnEnds.words(reason) == words)
}

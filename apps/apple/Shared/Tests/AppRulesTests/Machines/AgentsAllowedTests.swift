import AppRules
import Testing

struct AgentsAllowedTests {
    @Test func aMachineThatNamedNoAgentYetIsOfferedTheKnownOnes() {
        #expect(AgentsAllowed.offered([]) == ["claude-code", "codex", "computer-use"])
        #expect(AgentsAllowed.offered(["script", "codex", "opencode"]) == ["codex", "opencode"])
    }

    @Test func allIsSentAsNoListAndNoneAsScriptsOnly() {
        #expect(AgentsAllowed.sent(["codex", "opencode"], of: ["codex", "opencode"]).isEmpty)
        #expect(AgentsAllowed.sent(["codex"], of: ["codex", "opencode"]) == ["codex"])
        #expect(AgentsAllowed.sent([], of: ["codex", "opencode"]) == ["script"])
    }
}

import AppRules
import Testing

/// A feed leaves out the agent's own housekeeping and keeps its work.
struct HousekeepingTests {
    @Test func theAgentsOwnToolsAndItsToolLookupAreHidden() {
        for native in ["mcp__agent__checklist", "mcp__agent__report_output", "mcp__agent__post_message", "ToolSearch"] {
            #expect(Housekeeping.hides(native), "\(native)")
            #expect(Housekeeping.hides(native, failed: true), "\(native)")
        }
    }

    @Test func whatTheChatDrawsItselfIsHiddenUnlessItFailed() {
        for native in ["start_thread", "message_thread", "request_decision", "post_message"].map({ "mcp__coordinator__" + $0 }) {
            #expect(Housekeeping.hides(native), "\(native)")
            #expect(!Housekeeping.hides(native, failed: true), "\(native)")
        }
    }

    @Test func workIsShown() {
        for native in [
            "Bash", "Read", "Edit", "WebSearch", "mcp__agent__computer_click", "mcp__github__create_issue", "mcp__coordinator__read_thread",
            "toolsearch", "ToolSearchResults", ""
        ] {
            #expect(!Housekeeping.hides(native), "\(native)")
        }
    }
}

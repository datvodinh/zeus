public enum Housekeeping {
    private static let drawn: Set<String> = [
        "start_thread", "message_thread", "request_decision", "request_machine", "request_repository", "post_message", "forward_message", "react"
    ]

    public static func hides(_ native: String, failed: Bool = false) -> Bool {
        if native == "ToolSearch" { return true }
        if native.hasPrefix("mcp__agent__") { return !native.hasPrefix("mcp__agent__computer_") }
        let coordinator = "mcp__coordinator__"
        return !failed && native.hasPrefix(coordinator) && drawn.contains(String(native.dropFirst(coordinator.count)))
    }
}

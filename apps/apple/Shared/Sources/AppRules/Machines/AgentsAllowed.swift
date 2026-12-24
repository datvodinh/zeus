public enum AgentsAllowed {
    public static func offered(_ harnesses: [String]) -> [String] {
        (harnesses.isEmpty ? ["claude-code", "codex", "computer-use"] : harnesses).filter { $0 != "script" }
    }

    public static func sent(_ on: [String], of offered: [String]) -> [String] {
        if on.count == offered.count { return [] }
        return on.isEmpty ? ["script"] : on
    }
}

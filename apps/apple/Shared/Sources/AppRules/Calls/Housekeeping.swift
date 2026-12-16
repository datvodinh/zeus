/// Calls that are the agent keeping its own house, not work (docs/product/apps.md, Calls): its checklist, outputs and
/// messages, which show elsewhere, and looking up its own tools. A feed draws none of them. What the agent does on
/// a screen is work.
public enum Housekeeping {
    public static func hides(_ native: String) -> Bool {
        if native == "ToolSearch" { return true }
        return native.hasPrefix("mcp__agent__") && !native.hasPrefix("mcp__agent__computer_")
    }
}

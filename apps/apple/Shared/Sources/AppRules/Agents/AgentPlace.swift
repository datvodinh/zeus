public struct AgentPlace: Equatable, Sendable {
    public static let order = ["claude-code", "codex", "gemini-cli", "opencode", "grok-build", "computer-use"]

    public static func short(_ harness: String) -> String { harness == "claude-code" ? "Claude" : Fmt.harness(harness) }

    public var host: Int?
    public var noLogin = false
    public var before = ""
    public var on: [String] = []
    public var signed: [String] = []
    public var found: [String] = []
    public var out = false
    public var until: Int64 = 0

    public init() {}

    public var line: String {
        if until > 0 { return "At its limit until \(Fmt.clock(until))" }
        if let host {
            if noLogin { return "No machine is signed in" }
            return host == 0 ? "Runs your projects" : "Steps in when \(before) is busy"
        }
        if on.isEmpty { return found.isEmpty ? "Not on a machine yet" : "Found on \(places(found))" }
        return out ? "Not signed in" : "On \(places(signed.isEmpty ? on : signed))"
    }

    public var rank: Int {
        if let host { return host }
        if on.isEmpty { return found.isEmpty ? 300 : 250 }
        return out ? 200 : 100
    }

    private func places(_ names: [String]) -> String { names.count == 1 ? names[0] : "\(names.count) machines" }
}

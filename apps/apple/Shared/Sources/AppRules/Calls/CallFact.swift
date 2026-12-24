import Foundation

/// A tool call as the wording rules read it: what a feed knows of the call, without the client's types.
public struct CallFact: Sendable, Equatable {
    public var title: String
    public var native: String
    public var category: String
    public var status: String
    public var exitCode: Int32
    /// The call's input as JSON text.
    public var input: String
    /// What the call printed, or the text it returned.
    public var output: String
    /// The file the call's content names; empty when it names none.
    public var path: String
    /// The diffs the call made, one after the other; empty when it made none.
    public var diff: String

    public init(
        title: String = "", native: String = "", category: String = "", status: String = "completed", exitCode: Int32 = 0,
        input: String = "", output: String = "", path: String = "", diff: String = ""
    ) {
        self.title = title
        self.native = native
        self.category = category
        self.status = status
        self.exitCode = exitCode
        self.input = input
        self.output = output
        self.path = path
        self.diff = diff
    }

    /// The kind the words go by: a shell call is a command whatever category it came with.
    public var kind: String { category == "execute" || native == "Bash" || native == "shell" ? "execute" : category }

    public var running: Bool { status == "pending" || status == "in_progress" }

    /// A command failed when it exited with a code; any call when its status says so.
    public var failed: Bool { !running && (status == "failed" || (kind == "execute" && exitCode != 0)) }

    private var fields: [String: Any] {
        guard let d = input.data(using: .utf8), let o = try? JSONSerialization.jsonObject(with: d) as? [String: Any] else { return [:] }
        return o
    }

    private func field(_ key: String) -> String { fields[key] as? String ?? "" }

    public var command: String { field("command") }

    public var file: String {
        if !path.isEmpty { return path }
        let named = field("file_path")
        return named.isEmpty ? field("path") : named
    }

    /// What the call acted on, as typed: its command, the file's path, the pattern it looked for or the address.
    public var object: String {
        switch kind {
        case "execute": return command
        case "read", "edit": return file
        case "search":
            let pattern = field("pattern")
            return pattern.isEmpty ? field("query") : pattern
        case "fetch":
            let url = field("url")
            return url.isEmpty ? field("query") : url
        default: return ""
        }
    }

    /// The input laid out to read, for a call whose page has no better way to show it; empty for an empty input.
    public var prettyInput: String {
        guard let d = input.data(using: .utf8), let o = try? JSONSerialization.jsonObject(with: d) else { return input }
        guard let fields = o as? [String: Any], !fields.isEmpty,
            let out = try? JSONSerialization.data(withJSONObject: fields, options: [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes])
        else { return "" }
        return String(data: out, encoding: .utf8) ?? ""
    }
}

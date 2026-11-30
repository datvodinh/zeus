import CoreFFI
import Foundation

extension ThreadVm: Identifiable {}
extension ApprovalVm: Identifiable {}
extension LoginVm: Identifiable {}
extension MachineVm: Identifiable {}
extension OutputVm: Identifiable {}
extension RunVm: Identifiable {}

extension ThreadVm {
    /// The one line under a thread's title.
    public var stateLine: String {
        if !scheduleLabel.isEmpty, state == "done" || state == "review_ready" { return "Scheduled · \(scheduleLabel)" }
        if state == "paused", !reason.isEmpty { return "Paused · \(reason)" }
        if state == "needs_you" { return reason.isEmpty ? "Needs you" : reason }
        if state == "failed" { return reason.isEmpty ? "Failed" : reason }
        if !latest.isEmpty { return latest }
        return ["working": "Working", "review_ready": "Review ready", "done": "Done", "paused": "Paused"][state] ?? ""
    }

    public var inTurn: Bool { active && state == "working" }
}

/// A tool call from a feed.
public struct ToolCall: Identifiable, Sendable, Equatable {
    public var id: String
    public var tsMs: Int64
    public var status: String
    public var category: String
    public var title: String
    public var native: String
    public var input: String
    public var output: String
    public var exitCode: Int32
    public var content: [ContentVm]

    public var isCommand: Bool { category == "execute" || native == "Bash" || native == "shell" }

    public var command: String? {
        guard let d = input.data(using: .utf8),
            let o = try? JSONSerialization.jsonObject(with: d) as? [String: Any]
        else { return nil }
        return o["command"] as? String
    }

    public var displayTitle: String {
        if isCommand, let c = command { return c }
        return title.isEmpty ? native : title
    }

    public var running: Bool { status == "pending" || status == "in_progress" }

    public var text: String {
        output.isEmpty ? content.filter { $0.type != "diff" }.map(\.text).joined(separator: "\n") : output
    }

    public var result: String {
        if running { return "Running" }
        if let diff = content.first(where: { $0.type == "diff" }) { return Feed.diffStat(diff.diff) }
        if isCommand {
            if let r = text.range(of: #"(\d+) (failed|passed)"#, options: .regularExpression) { return String(text[r]) }
            if exitCode != 0 { return "exit \(exitCode)" }
            return status == "failed" ? "failed" : ""
        }
        return status == "failed" ? "failed" : ""
    }
}

/// One drawn row of a feed: an item, or consecutive tool calls folded together.
public enum FeedRow: Identifiable, Sendable {
    case item(Item)
    case tools(id: String, [ToolCall])

    public var id: String {
        switch self {
        case .item(let it): return it.itemId
        case .tools(let id, _): return id
        }
    }
}

extension Item {
    /// Reactions, edit, delete, reply and forward marks on a message (contract 19); nil for every other item.
    public var marks: MarksVm? {
        switch self {
        case .message(_, _, _, _, _, _, _, _, _, _, _, let m), .you(_, _, _, _, _, let m, _), .agent(_, _, _, let m): return m
        default: return nil
        }
    }

    public var itemId: String {
        switch self {
        case .message(let id, _, _, _, _, _, _, _, _, _, _, _), .you(let id, _, _, _, _, _, _), .agent(let id, _, _, _),
            .thought(let id, _, _), .quiet(let id, _, _), .question(let id, _, _), .turnEnd(let id, _, _):
            return id
        case .tool(let id, _, _, _, _, _, _, _, _, _): return id
        case .thread(let id, _, _): return id
        case .decision(let id, _, _, _, _, _): return id
        case .approval(let id, _, _): return id
        case .finished(let id, _, _, _, _): return id
        case .output(let id, _, _): return id
        case .brief(let id, _, _, _): return id
        }
    }

    public var tsMs: Int64 {
        switch self {
        case .message(_, let ts, _, _, _, _, _, _, _, _, _, _), .you(_, let ts, _, _, _, _, _), .agent(_, let ts, _, _), .thought(_, let ts, _),
            .quiet(_, let ts, _), .question(_, let ts, _), .turnEnd(_, let ts, _):
            return ts
        case .tool(_, let ts, _, _, _, _, _, _, _, _): return ts
        case .thread(_, let ts, _): return ts
        case .decision(_, let ts, _, _, _, _): return ts
        case .approval(_, let ts, _): return ts
        case .finished(_, let ts, _, _, _): return ts
        case .output(_, let ts, _): return ts
        case .brief(_, let ts, _, _): return ts
        }
    }
}

public enum Feed {
    /// Folds consecutive tool calls into one row and drops the agent's bookkeeping tools.
    public static func rows(_ items: [Item]) -> [FeedRow] {
        var out: [FeedRow] = []
        for it in items {
            if case .tool(
                let id, let ts, let status, let category, let title, let native, let input, let output,
                let exit, let content) = it
            {
                if native.hasPrefix("mcp__agent__") { continue }
                let t = ToolCall(
                    id: id, tsMs: ts, status: status, category: category, title: title, native: native,
                    input: input, output: output, exitCode: exit, content: content)
                if case .tools(let gid, var list)? = out.last {
                    list.append(t)
                    out[out.count - 1] = .tools(id: gid, list)
                } else {
                    out.append(.tools(id: "tools:\(id)", [t]))
                }
            } else {
                out.append(.item(it))
            }
        }
        return out
    }

    public static func diffStat(_ diff: String) -> String {
        var a = 0
        var d = 0
        for l in diff.split(separator: "\n", omittingEmptySubsequences: false) {
            if l.hasPrefix("+"), !l.hasPrefix("+++") { a += 1 } else if l.hasPrefix("-"), !l.hasPrefix("---") { d += 1 }
        }
        return "+\(a) −\(d)"
    }

    /// The last command a code thread ran and its last lines: the face of a thread without a screen.
    public static func lastTerminal(_ tv: ThreadView) -> (caption: String, lines: [String]) {
        for it in tv.items.reversed() {
            guard case .tool(_, _, let status, _, let title, let native, let input, let output, _, let content) = it,
                !native.hasPrefix("mcp__")
            else { continue }
            var cmd = title
            if let d = input.data(using: .utf8), let o = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
                let c = o["command"] as? String
            {
                cmd = c
            }
            let text = output.isEmpty ? content.map(\.text).joined(separator: "\n") : output
            let lines = text.trimmingCharacters(in: .whitespacesAndNewlines).split(separator: "\n", omittingEmptySubsequences: false)
                .suffix(7).map(String.init)
            let verb = status == "in_progress" || status == "pending" ? "Running" : "Ran"
            return (String("\(verb) \(cmd)".prefix(60)), lines)
        }
        return ("", [])
    }
}

/// How an approval reads in the Inbox.
extension ApprovalVm {
    public static let monoActions: Set<String> = [
        "shell", "secret", "push", "push_branch", "file_write", "file_read", "network",
        "capability", "schedule", "cu_action"
    ]

    public var isMono: Bool { Self.monoActions.contains(action) }

    public var isNode: Bool { action == "capability" && !nodeName.isEmpty }

    public var actionText: String {
        if action == "pair" { return "Add \(detail.isEmpty ? machine : detail)" }
        if action == "peer_message" { return why.isEmpty ? String(detail.split(separator: "\n").first ?? "") : why }
        return detail.isEmpty ? action : detail
    }

    public var consequence: String {
        if action == "peer_message" { return "To \(threadTitle)" }
        if action == "schedule" { return why }
        if isNode { return "\(nodeName) · \(write ? "Write" : "Read")" }
        if !why.isEmpty { return why }
        return [
            "push": "Publishes outside the machine", "file_write": "Writes a file", "file_read": "Reads outside the project",
            "network": "Reaches the network", "capability": "Uses a capability", "cu_action": "Acts on the screen",
            "pair": "Joins your machines", "secret": "Hands a credential to the agent"
        ][action] ?? ""
    }

    public var threadWord: String {
        if action == "peer_message" { return "from \(fromTitle)" }
        return action == "schedule" ? "New schedule" : threadTitle
    }

    public var amount: String? {
        guard let r = detail.range(of: #"\$[\d,]+(\.\d+)?"#, options: .regularExpression) else { return nil }
        return String(detail[r])
    }

    /// Items that must open the detail (no swipe, no notification action): Prod, secrets, schedules, nodes and the rest
    /// that ask for a closer look.
    public var needsDetail: Bool {
        env == "prod" || ["schedule", "pair", "secret", "push_branch"].contains(action) || isNode
    }

    public var factLines: [(key: String, value: String)] {
        facts.map { f in
            guard let i = f.firstIndex(of: " ") else { return (f, "") }
            return (String(f[..<i]), String(f[f.index(after: i)...]))
        }
    }

    /// A rule pattern for a command: the words before its flags and paths, then *.
    public var rulePattern: String {
        guard action == "shell" || action == "push" else { return detail }
        let words = detail.split(whereSeparator: \.isWhitespace).map(String.init)
        var keep: [String] = []
        for w in words {
            if w.hasPrefix("-") || w.contains("/") || w.contains("=") || w.first?.isNumber == true { break }
            keep.append(w)
            if keep.count == 3 { break }
        }
        return (keep.isEmpty ? Array(words.prefix(1)) : keep).joined(separator: " ") + "*"
    }
}

import AppRules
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
    /// The hosts the call reached first, as notes on its page.
    public var hosts: [String] = []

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

extension ToolCall {
    /// The call as the wording rules read it (AppRules, CallWords).
    public var fact: CallFact {
        CallFact(
            title: title, native: native, category: category, status: status, exitCode: exitCode, input: input, output: text,
            path: content.first { !$0.path.isEmpty }?.path ?? "", diff: content.first { $0.type == "diff" }?.diff ?? "")
    }
}

/// One thing in a group of calls: a tool call, or a thought between calls with how long it took (nil while open).
public enum CallEntry: Identifiable, Sendable, Equatable {
    case call(ToolCall)
    case thought(id: String, tsMs: Int64, text: String, ms: Int64?)

    public var id: String {
        switch self {
        case .call(let t): return t.id
        case .thought(let id, _, _, _): return id
        }
    }

    public var tsMs: Int64 {
        switch self {
        case .call(let t): return t.tsMs
        case .thought(_, let ts, _, _): return ts
        }
    }

    public var call: ToolCall? {
        if case .call(let t) = self { return t }
        return nil
    }

    public var words: CallWords.Entry {
        switch self {
        case .call(let t): return .call(t.fact)
        case .thought(_, _, _, let ms): return .thought(ms: ms)
        }
    }
}

/// One drawn row of a feed: an item, or a run of calls folded into one group.
public enum FeedRow: Identifiable, Sendable {
    case item(Item)
    case calls(id: String, [CallEntry])

    public var id: String {
        switch self {
        case .item(let it): return it.itemId
        case .calls(let id, _): return id
        }
    }
}

extension Item {
    /// Reactions, edit, delete, reply and forward marks on a message (contract 19); nil for every other item.
    public var marks: MarksVm? {
        switch self {
        case .message(_, _, _, _, _, _, _, _, _, _, _, _, let m), .you(_, _, _, _, _, let m, _), .agent(_, _, _, let m): return m
        default: return nil
        }
    }

    public var itemId: String {
        switch self {
        case .message(let id, _, _, _, _, _, _, _, _, _, _, _, _), .you(let id, _, _, _, _, _, _), .agent(let id, _, _, _),
            .thought(let id, _, _), .quiet(let id, _, _), .question(let id, _, _), .turnEnd(let id, _, _):
            return id
        case .tool(let id, _, _, _, _, _, _, _, _, _): return id
        case .thread(let id, _, _): return id
        case .decision(let id, _, _, _, _, _): return id
        case .approval(let id, _, _): return id
        case .finished(let id, _, _, _, _): return id
        case .output(let id, _, _): return id
        case .relay(let id, _, _, _, _): return id
        case .started(let id, _, _, _, _, _, _): return id
        case .artifact(let id, _, _): return id
        }
    }

    public var tsMs: Int64 {
        switch self {
        case .message(_, let ts, _, _, _, _, _, _, _, _, _, _, _), .you(_, let ts, _, _, _, _, _), .agent(_, let ts, _, _), .thought(_, let ts, _),
            .quiet(_, let ts, _), .question(_, let ts, _), .turnEnd(_, let ts, _):
            return ts
        case .tool(_, let ts, _, _, _, _, _, _, _, _): return ts
        case .thread(_, let ts, _): return ts
        case .decision(_, let ts, _, _, _, _): return ts
        case .approval(_, let ts, _): return ts
        case .finished(_, let ts, _, _, _): return ts
        case .output(_, let ts, _): return ts
        case .relay(_, let ts, _, _, _): return ts
        case .started(_, let ts, _, _, _, _, _): return ts
        case .artifact(_, let ts, _): return ts
        }
    }
}

public enum Feed {
    /// The agent's own bookkeeping (checklist, outputs, messages, looking up its tools) is no row of a feed.
    public static func bookkeeping(_ native: String) -> Bool { Housekeeping.hides(native) }

    /// A feed's rows: calls in a row fold into one group. In a thread the thoughts between them join the group and
    /// a host a call reached becomes a note on that call; the chat keeps both as items, since it draws no calls.
    public static func rows(_ items: [Item], inThread: Bool = false) -> [FeedRow] {
        var out: [FeedRow] = []
        func add(_ e: CallEntry) {
            if case .calls(let gid, var list)? = out.last {
                list.append(e)
                out[out.count - 1] = .calls(id: gid, list)
            } else {
                out.append(.calls(id: "calls:\(e.id)", [e]))
            }
        }
        for (i, it) in items.enumerated() {
            switch it {
            case .tool(let id, let ts, let status, let category, let title, let native, let input, let output, let exit, let content):
                if bookkeeping(native) { continue }
                add(
                    .call(
                        ToolCall(
                            id: id, tsMs: ts, status: status, category: category, title: title, native: native,
                            input: input, output: output, exitCode: exit, content: content)))
            case .thought(let id, let ts, let text) where inThread:
                let ms: Int64? = i + 1 < items.count ? max(1000, items[i + 1].tsMs - ts) : nil
                add(.thought(id: id, tsMs: ts, text: text, ms: ms))
            case .quiet(let id, _, let text) where inThread && id.hasPrefix("host:") && text.hasPrefix(reached):
                guard case .calls(let gid, var list)? = out.last, let at = list.lastIndex(where: { $0.call != nil }),
                    var call = list[at].call
                else {
                    out.append(.item(it))
                    continue
                }
                call.hosts.append(String(text.dropFirst(reached.count)))
                list[at] = .call(call)
                out[out.count - 1] = .calls(id: gid, list)
            default:
                out.append(.item(it))
            }
        }
        return out
    }

    private static let reached = "Reached "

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
            "pair": "Joins your machines", "secret": "Hands a connection to this thread until it resolves"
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

    public var factLines: [(key: String, value: String)] {
        facts.map { f in
            guard let i = f.firstIndex(of: " ") else { return (f, "") }
            return (String(f[..<i]), String(f[f.index(after: i)...]))
        }
    }
}

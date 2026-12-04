import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Agent activity (design spec "Agent activity v1", presence in design system 63): only the newest item moves,
/// nothing shifts the layout, nothing spins, and red marks only failures.
enum Act {
    static func now() -> Int64 { Int64(Date().timeIntervalSince1970 * 1000) }

    /// "0:12", "1:05"; empty under three seconds.
    static func elapsed(_ ms: Int64) -> String {
        let s = Int(ms / 1000)
        return s < 3 ? "" : String(format: "%d:%02d", s / 60, s % 60)
    }

    /// "14s", "6m 12s", "1h 4m".
    static func span(_ ms: Int64) -> String {
        let s = max(1, Int(ms / 1000))
        if s < 60 { return "\(s)s" }
        if s < 3600 { return "\(s / 60)m \(s % 60)s" }
        return "\(s / 3600)h \(s / 60 % 60)m"
    }

    struct Verb {
        let present: String
        let past: String
        let noun: String
    }

    static func verb(_ category: String, _ native: String) -> Verb {
        switch category {
        case "read": return Verb(present: "Reading", past: "Read", noun: "file")
        case "edit": return Verb(present: "Editing", past: "Edited", noun: "file")
        case "execute": return Verb(present: "Running", past: "Ran", noun: "command")
        case "search": return Verb(present: "Searching", past: "Searched", noun: "search")
        case "fetch": return Verb(present: "Fetching", past: "Fetched", noun: "page")
        case "mcp": return Verb(present: "Using", past: "Used", noun: "tool")
        case "computer":
            let typing = native.localizedCaseInsensitiveContains("type") || native.localizedCaseInsensitiveContains("key")
            return typing
                ? Verb(present: "Typing", past: "Typed", noun: "action")
                : Verb(present: "Clicking", past: "Clicked", noun: "action")
        default:
            if native == "Bash" || native == "shell" { return verb("execute", native) }
            return Verb(present: "Working", past: "Did", noun: "step")
        }
    }

    /// The glyph of a step row: what kind of thing the call did.
    static func symbol(_ t: ToolCall) -> String {
        let category = t.category.isEmpty && (t.native == "Bash" || t.native == "shell") ? "execute" : t.category
        switch category {
        case "read": return "doc.text"
        case "edit": return "pencil"
        case "execute": return "terminal"
        case "search": return "magnifyingglass"
        case "fetch": return "globe"
        case "mcp": return "wrench.and.screwdriver"
        case "computer":
            let typing = t.native.localizedCaseInsensitiveContains("type") || t.native.localizedCaseInsensitiveContains("key")
            return typing ? "keyboard" : "cursorarrow.click"
        default: return "circle"
        }
    }

    /// What a call is about: its command, the file's name, or its title.
    static func object(_ t: ToolCall) -> String {
        if t.isCommand, let c = t.command { return c }
        if let path = t.content.first(where: { !$0.path.isEmpty })?.path { return (path as NSString).lastPathComponent }
        return t.title.isEmpty ? t.native : t.title
    }

    /// A step row's words: the call's own title ("Run the checkout tests"), else the verb and what it acted on.
    static func step(_ t: ToolCall) -> String {
        if !t.title.isEmpty { return t.title }
        let v = verb(t.category, t.native)
        return "\(t.running ? v.present : v.past) \(object(t))"
    }

    /// "Ran 2 commands, edited 1 file": counts in order of first appearance.
    static func summary(_ tools: [ToolCall]) -> String {
        var order: [String] = []
        var counts: [String: (Verb, Int)] = [:]
        for t in tools {
            let v = verb(t.category, t.native)
            let key = v.past + v.noun
            if counts[key] == nil { order.append(key) }
            counts[key] = (v, (counts[key]?.1 ?? 0) + 1)
        }
        let parts = order.compactMap { k -> String? in
            guard let (v, n) = counts[k] else { return nil }
            if v.past == "Clicked" || v.past == "Typed" { return "\(v.past) \(n) \(n == 1 ? "time" : "times")" }
            return "\(v.past) \(n) \(v.noun)\(n == 1 ? "" : (v.noun == "search" ? "es" : "s"))"
        }
        guard let first = parts.first else { return "" }
        return ([first] + parts.dropFirst().map { $0.prefix(1).lowercased() + $0.dropFirst() }).joined(separator: ", ")
    }
}

/// A light sweep across l3 text, 1.8 s; plain l2 under Reduce Motion or when off.
struct Shimmer: ViewModifier {
    var on = true
    @Environment(\.accessibilityReduceMotion) private var reduce

    func body(content: Content) -> some View {
        if !on || reduce {
            content.foregroundStyle(Theme.text2)
        } else {
            TimelineView(.animation) { tl in
                let x = CGFloat(tl.date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: 1.8) / 1.8) * 2 - 1
                content
                    .foregroundStyle(Theme.text3)
                    .overlay {
                        LinearGradient(
                            stops: [
                                .init(color: .clear, location: 0.4), .init(color: Theme.text, location: 0.5),
                                .init(color: .clear, location: 0.6)
                            ],
                            startPoint: UnitPoint(x: x, y: 0.5), endPoint: UnitPoint(x: x + 1, y: 0.5)
                        )
                        .mask(content)
                    }
            }
        }
    }
}

extension View {
    func shimmer(_ on: Bool = true) -> some View { modifier(Shimmer(on: on)) }
}

/// The presence bubble at the end of a running turn (design system 63): the dots alone while the agent thinks, the
/// running step where no tool row shows it, "To Fix currency" while a message is on its way, and after 30 s without
/// output the computer and the time. It waits 400 ms before showing and keeps its place and height in every state.
struct ActivityLine: View {
    let since: Int64
    /// The call that is running, where the feed draws no tool rows.
    var step = ""
    var sendingTo = ""
    var waitingOn = ""

    var body: some View {
        TimelineView(.periodic(from: .now, by: 1)) { tl in
            let ms = Int64(tl.date.timeIntervalSince1970 * 1000) - since
            let state = Self.state(ms: ms, step: step, sendingTo: sendingTo, waitingOn: waitingOn)
            PresenceBubble(state.mode, label: state.label)
                .frame(maxWidth: .infinity, alignment: .leading)
                .opacity(ms < 400 && step.isEmpty ? 0 : 1)
                .accessibilityElement(children: .ignore)
                .accessibilityLabel(state.spoken)
        }
        .accessibilityIdentifier("activity-line")
    }

    static func state(ms: Int64, step: String, sendingTo: String, waitingOn: String) -> (mode: PresenceMode, label: String, spoken: String) {
        if !step.isEmpty { return (.tool, step, step) }
        if ms > 30000 {
            let label = (waitingOn.isEmpty ? "" : "\(waitingOn) \u{00B7} ") + Act.span(ms)
            return (.wait, label, "No output for \(Act.span(ms))" + (waitingOn.isEmpty ? "" : ", waiting on \(waitingOn)"))
        }
        if !sendingTo.isEmpty { return (.send, "To \(sendingTo)", "Sending to \(sendingTo)") }
        return (.think, "", "Thinking")
    }
}

/// The turn stopped on a question: the one bubble that takes the accent.
struct WaitingBubble: View {
    var body: some View {
        PresenceBubble(.ask, label: "Waiting for you")
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel("Waiting for you")
            .accessibilityIdentifier("waiting-for-you")
    }
}

/// "Thought for 14s": collapsed; a tap shows the thinking in l3.
struct ThoughtRow: View {
    let text: String
    let ms: Int64
    @State private var open = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Button {
                withAnimation(.spring(duration: 0.3)) { open.toggle() }
            } label: {
                HStack(spacing: Theme.mac ? 4 : 6) {
                    Text("Thought for \(Act.span(ms))").foregroundStyle(Theme.mac ? Theme.text3 : Theme.text2)
                    Image(systemName: open ? "chevron.down" : "chevron.right")
                        .font(.scaled(size: Theme.mac ? 9 : 13, weight: .semibold))
                        .foregroundStyle(Theme.text3)
                }
                .font(.scaled(size: Theme.mac ? 13 : 16))
                .frame(minHeight: Theme.mac ? nil : 22)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            if open {
                Text(text)
                    .font(.scaled(size: Theme.mac ? 13 : 15))
                    .lineSpacing(Theme.mac ? 3 : 3)
                    .foregroundStyle(Theme.text3)
                    .textSelection(.enabled)
                    .transition(.opacity)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityIdentifier("thought")
    }
}

/// Agent text while it streams: a white dot breathes after the last word until the message completes.
struct StreamingText: View {
    let text: String
    let streaming: Bool
    var project = ""
    @Environment(\.accessibilityReduceMotion) private var reduce

    var body: some View {
        // A text still streaming changes with every word, so only a finished one is worth keeping parsed.
        Group {
            if streaming {
                let words = InlineMarkdown.chips(InlineMarkdown.styled(text, code: Theme.chatSize - (Theme.mac ? 2 : 3)))
                TimelineView(.animation(paused: reduce)) { tl in
                    let p = reduce ? 0.6 : (sin(tl.date.timeIntervalSinceReferenceDate / 1.2 * 2 * .pi) + 1) / 2
                    Text("\(words)\(Text(verbatim: " ●").font(.scaled(size: Theme.mac ? 9 : 11)).foregroundColor(Theme.text.opacity(0.3 + 0.7 * p)))")
                        .textRenderer(TagRenderer())
                }
            } else if MarkdownBlocks.has(text) {
                MarkdownView(text: text, project: project)
            } else {
                NamedText(text: text, project: project)
            }
        }
        .font(Theme.F.chat)
        .lineSpacing(Theme.mac ? 4 : 2)
        .foregroundStyle(Theme.text)
        #if os(macOS)
            .textSelection(.enabled)
        #endif
        .frame(maxWidth: .infinity, alignment: .leading)
        .animation(.easeOut(duration: 0.2), value: streaming)
    }
}

/// Your message sent while a turn runs: dimmed until the agent takes it, "Sends after this step" in its mark line's place.
struct QueuedBubble: View {
    let text: String

    var body: some View {
        VStack(alignment: .trailing, spacing: 6) {
            YouBubble(text: text).opacity(0.5)
            Text("Sends after this step")
                .font(.scaled(size: Theme.mac ? 13 : 16))
                .foregroundStyle(Theme.text3)
                .frame(minHeight: 22)
                .accessibilityIdentifier("sends-after-step")
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
    }
}

/// A turn that stopped on an error or a lost computer: red label (not on the iPhone thread page, whose capsule and
/// status line say it), what happened, where, and what to do.
struct FailureBlock: View {
    let ts: Int64
    let title: String
    let step: String
    var header = true
    let retry: (() -> Void)?
    let log: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if header {
                HStack(spacing: 7) {
                    MarkGlyph(mark: .failed)
                    Text("Failed").foregroundStyle(Theme.text)
                    Text(Fmt.clock(ts)).monospacedDigit().foregroundStyle(Theme.text2)
                }
                .font(.scaled(size: Theme.mac ? 12 : 14, weight: .semibold))
            }
            Text(title)
                .font(header ? Theme.F.name : .scaled(size: 19, weight: .semibold))
                .foregroundStyle(Theme.text)
                .padding(.top, header ? 4 : 0)
            if !step.isEmpty {
                Text("At \(step)").font(Theme.F.status).foregroundStyle(Theme.text2)
            }
            GlassEffectContainer {
                HStack(spacing: 10) {
                    Button("Open Log", action: log)
                        .buttonStyle(PillButtonStyle(kind: .glass, fill: true))
                        .accessibilityIdentifier("open-log")
                    if let retry {
                        Button("Run Again", action: retry)
                            .buttonStyle(PillButtonStyle(kind: .tinted, fill: true))
                            .accessibilityIdentifier("retry")
                    }
                }
            }
            .padding(.top, 10)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(
            RoundedRectangle(cornerRadius: Theme.mac ? 12 : Theme.R.card, style: .continuous)
                .fill(Theme.mac ? Theme.overlay(0.06) : Theme.bg2)
        )
        #if os(iOS)
            .sensoryFeedback(.warning, trigger: ts)
        #endif
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("failure")
    }
}

/// The end of a completed turn: "✓ Done in 6m 12s".
struct DoneLine: View {
    let ms: Int64

    var body: some View {
        HStack(spacing: 5) {
            Image(systemName: "checkmark").font(.scaled(size: 10, weight: .semibold))
            Text("Done in \(Act.span(ms))")
        }
        .font(.scaled(size: Theme.mac ? 12 : 13))
        .foregroundStyle(Theme.text3)
        .frame(maxWidth: .infinity)
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: ms)
        #endif
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("done-line")
    }
}

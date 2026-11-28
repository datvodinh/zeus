import ClientKit
import CoreFFI
import SwiftUI

/// Agent activity (design spec "Agent activity v1"): only the newest item moves, nothing shifts the layout, and
/// red marks only failures.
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
            return typing ? Verb(present: "Typing", past: "Typed", noun: "action")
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

/// The white arc over a faint track, one turn every 0.9 s; still under Reduce Motion.
struct Spinner: View {
    var size: CGFloat = Theme.mac ? 11 : 14
    var line: CGFloat = Theme.mac ? 1.5 : 1.7
    @Environment(\.accessibilityReduceMotion) private var reduce

    var body: some View {
        TimelineView(.animation(paused: reduce)) { tl in
            let turn = reduce ? 0 : tl.date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: 0.9) / 0.9
            ZStack {
                Circle().stroke(Theme.text4, lineWidth: line)
                Circle().trim(from: 0, to: 0.25)
                    .stroke(Color.white, style: StrokeStyle(lineWidth: line, lineCap: .round))
                    .rotationEffect(.degrees(turn * 360 - 90))
            }
        }
        .frame(width: size, height: size)
        .accessibilityHidden(true)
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
                        LinearGradient(stops: [.init(color: .clear, location: 0.4), .init(color: .white, location: 0.5),
                                               .init(color: .clear, location: 0.6)],
                                       startPoint: UnitPoint(x: x, y: 0.5), endPoint: UnitPoint(x: x + 1, y: 0.5))
                            .mask(content)
                    }
            }
        }
    }
}

extension View {
    func shimmer(_ on: Bool = true) -> some View { modifier(Shimmer(on: on)) }
}

/// Thinking, or the stalled line: spinner, label, and the elapsed time from 3 s. It waits 400 ms before showing.
struct ActivityLine: View {
    let since: Int64
    var label = "Thinking"
    var waitingOn = ""

    var body: some View {
        TimelineView(.periodic(from: .now, by: 1)) { tl in
            let ms = Int64(tl.date.timeIntervalSince1970 * 1000) - since
            let stalled = ms > 30000
            HStack(spacing: 8) {
                if stalled {
                    Text("No output for \(Act.span(ms))" + (waitingOn.isEmpty ? "" : " · waiting on \(waitingOn)"))
                        .font(.scaled(size: Theme.mac ? 13 : 15))
                        .foregroundStyle(Theme.text3)
                } else {
                    Spinner()
                    Text(label).font(.scaled(size: Theme.mac ? 13 : 15)).shimmer()
                }
                Spacer(minLength: 8)
                if !stalled {
                    Text(Act.elapsed(ms))
                        .font(.scaled(size: Theme.mac ? 12 : 13).monospacedDigit())
                        .foregroundStyle(Theme.text3)
                        .contentTransition(.numericText())
                }
            }
            .frame(height: 24)
            .opacity(ms < 400 ? 0 : 1)
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("activity-line")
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
    @Environment(\.accessibilityReduceMotion) private var reduce

    var body: some View {
        let attr = (try? AttributedString(markdown: text, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace)))
            ?? AttributedString(text)
        Group {
            if streaming {
                TimelineView(.animation(paused: reduce)) { tl in
                    let p = reduce ? 0.6 : (sin(tl.date.timeIntervalSinceReferenceDate / 1.2 * 2 * .pi) + 1) / 2
                    Text("\(Text(attr))\(Text(verbatim: " ●").font(.scaled(size: Theme.mac ? 9 : 11)).foregroundColor(.white.opacity(0.3 + 0.7 * p)))")
                }
            } else {
                Text(attr)
            }
        }
        .font(Theme.F.chat)
        .lineSpacing(Theme.mac ? 5 : 4)
        .foregroundStyle(Theme.text)
        #if os(macOS)
        .textSelection(.enabled)
        #endif
        .frame(maxWidth: .infinity, alignment: .leading)
        .animation(.easeOut(duration: 0.2), value: streaming)
    }
}

/// Consecutive tool calls: a summary header that opens to one row per call. The group with a running call is open.
struct ToolGroup: View {
    let tools: [ToolCall]
    @State private var choice: Bool?
    @State private var lingering = false

    var body: some View {
        let running = tools.contains(where: \.running)
        let open = choice ?? (running || lingering)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                withAnimation(.spring(duration: 0.3)) { choice = !open }
            } label: {
                HStack(spacing: 10) {
                    Text(Act.summary(tools))
                        .font(.scaled(size: Theme.mac ? 13 : 15))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    Spacer(minLength: 4)
                    Image(systemName: open ? "chevron.down" : "chevron.right")
                        .font(.scaled(size: Theme.mac ? 10 : 11, weight: .semibold))
                        .foregroundStyle(Theme.text3)
                }
                .padding(.horizontal, Theme.mac ? 10 : 14)
                .frame(height: Theme.mac ? 32 : 46)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("tool")
            if open {
                ForEach(tools) { t in
                    Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, Theme.mac ? 34 : 40)
                    ToolRow(tool: t)
                }
            }
        }
        .background(RoundedRectangle(cornerRadius: Theme.mac ? 12 : 18, style: .continuous)
            .fill(Theme.mac ? Color.white.opacity(0.06) : Theme.bg2))
        .onChange(of: running) { _, now in
            guard !now, choice == nil else { return }
            lingering = true
            Task {
                try? await Task.sleep(for: .milliseconds(600))
                withAnimation(.spring(duration: 0.3)) { lingering = false }
            }
        }
    }
}

/// iPhone: a thread's tool calls as step rows (design system 24), one per call.
struct StepRows: View {
    let tools: [ToolCall]

    var body: some View {
        VStack(spacing: 0) {
            ForEach(tools) { StepRow(tool: $0) }
        }
    }
}

/// One step: the time in mono, the call's glyph, what it did; the running one in text color with the pulse dot. A tap
/// opens what the call showed under it.
struct StepRow: View {
    let tool: ToolCall
    @State private var open = false
    @Environment(\.toolsBlocked) private var blocked

    var body: some View {
        let moving = tool.running && !blocked
        let failed = tool.status == "failed" || (tool.isCommand && tool.exitCode != 0 && !tool.running)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                if !tool.running { withAnimation(.spring(duration: 0.3)) { open.toggle() } }
            } label: {
                HStack(spacing: 8) {
                    Text(verbatim: Date(timeIntervalSince1970: Double(tool.tsMs) / 1000).formatted(.dateTime.hour(.twoDigits(amPM: .omitted)).minute(.twoDigits)))
                        .font(Theme.mono(15))
                        .foregroundStyle(moving ? Theme.text : Theme.text3)
                        .frame(width: 52, alignment: .leading)
                    Group {
                        if moving {
                            MarkGlyph(mark: .running)
                        } else if tool.running {
                            Circle().fill(Theme.text4).frame(width: 7, height: 7)
                        } else {
                            Image(systemName: failed ? "xmark" : Act.symbol(tool))
                                .font(.scaled(size: 16))
                                .foregroundStyle(failed ? Theme.danger : Theme.text2)
                        }
                    }
                    .frame(width: 22)
                    Text(Act.step(tool))
                        .font(.scaled(size: 19, weight: moving ? .semibold : .regular))
                        .foregroundStyle(moving || open ? Theme.text : Theme.text2)
                        .lineLimit(1)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
                .padding(.horizontal, 10)
                .frame(height: 44)
                .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(open ? Theme.bg3 : Color.clear))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            if open {
                ToolBody(tool: tool, several: false)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 8)
            }
        }
        .animation(.easeOut(duration: 0.25), value: tool.running)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("step-row")
    }
}

/// One tool call: glyph, verb, object, result. A running command shows its last lines in a fixed peek.
extension EnvironmentValues {
    /// The thread waits on you: a call still in flight is held, not running.
    @Entry var toolsBlocked = false
}

struct ToolRow: View {
    let tool: ToolCall
    var standalone = false
    @State private var open = false
    @Environment(\.toolsBlocked) private var blocked

    var body: some View {
        let held = tool.running && blocked
        let moving = tool.running && !blocked
        let v = Act.verb(tool.category, tool.native)
        let failed = tool.status == "failed" || (tool.isCommand && tool.exitCode != 0 && !tool.running)
        let result = resultText(failed: failed)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                if !tool.running { withAnimation(.spring(duration: 0.3)) { open.toggle() } }
            } label: {
                HStack(spacing: 8) {
                    ZStack {
                        if held {
                            Circle().fill(Theme.text4).frame(width: 7, height: 7)
                        } else if moving {
                            Spinner(size: Theme.mac ? 10 : 12)
                        } else {
                            Image(systemName: failed ? "xmark" : "checkmark")
                                .font(.scaled(size: Theme.mac ? 9 : 10, weight: .bold))
                                .foregroundStyle(failed ? Theme.danger : Theme.text3)
                                .contentTransition(.symbolEffect(.replace))
                        }
                    }
                    .frame(width: 16)
                    Text(held ? "Waiting" : tool.running ? v.present : v.past)
                        .font(.scaled(size: Theme.mac ? 12.5 : 14))
                        .shimmer(moving)
                    Text(object)
                        .font(.scaled(size: Theme.mac ? 12 : 13, design: .monospaced))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                        .truncationMode(.middle)
                    Spacer(minLength: 6)
                    if held {
                        EmptyView()
                    } else if moving {
                        TimelineView(.periodic(from: .now, by: 1)) { tl in
                            Text(Act.elapsed(Int64(tl.date.timeIntervalSince1970 * 1000) - tool.tsMs))
                                .font(.scaled(size: Theme.mac ? 12 : 13).monospacedDigit())
                                .foregroundStyle(Theme.text3)
                        }
                    } else if !result.isEmpty {
                        Text(result)
                            .font(.scaled(size: Theme.mac ? 12 : 13))
                            .foregroundStyle(failed && result.contains("fail") ? Theme.danger : Theme.text3)
                            .lineLimit(1)
                    }
                }
                .padding(.horizontal, Theme.mac ? 10 : 14)
                .frame(height: Theme.mac ? 28 : 42)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            if moving, tool.isCommand {
                OutputPeek(text: tool.text)
                    .padding(.leading, Theme.mac ? 34 : 38)
                    .padding(.trailing, 14)
                    .padding(.bottom, 8)
                    .transition(.opacity)
            }
            if open {
                ToolBody(tool: tool, several: false)
                    .padding(.horizontal, Theme.mac ? 8 : 10)
                    .padding(.bottom, 10)
            }
        }
        .animation(.easeOut(duration: 0.25), value: tool.running)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("tool-row")
    }

    private var object: String { Act.object(tool) }

    private func resultText(failed: Bool) -> String {
        let r = tool.result
        if r == "Running" { return "" }
        if failed, r.isEmpty { return "failed" }
        return r
    }
}

/// The last lines of a running command in a fixed window: older lines fade out at the top, the newest is brighter.
struct OutputPeek: View {
    let text: String

    var body: some View {
        let lines = text.trimmingCharacters(in: .whitespacesAndNewlines)
            .split(separator: "\n", omittingEmptySubsequences: false).suffix(3).map(String.init)
        VStack(alignment: .leading, spacing: 1) {
            Spacer(minLength: 0)
            ForEach(Array(lines.enumerated()), id: \.offset) { i, l in
                Text(l.isEmpty ? " " : l)
                    .font(.scaled(size: Theme.mac ? 11.5 : 12, design: .monospaced))
                    .foregroundStyle(i == lines.count - 1 ? Theme.text2 : Theme.text3)
                    .lineLimit(1)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottomLeading)
        .frame(height: Theme.mac ? 38 : 44)
        .clipped()
        .mask(LinearGradient(stops: [.init(color: .clear, location: 0), .init(color: .black, location: 0.45)],
                             startPoint: .top, endPoint: .bottom))
        .accessibilityIdentifier("output-peek")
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
                    Text(Fmt.clock(ts)).font(Theme.mono(14)).foregroundStyle(Theme.text2)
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
        .background(RoundedRectangle(cornerRadius: Theme.mac ? 12 : Theme.R.card, style: .continuous)
            .fill(Theme.mac ? Color.white.opacity(0.06) : Theme.bg2))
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

/// The plan as an itinerary: a 10 pt dot on a hairline per step. Done steps in text2, the current one a white dot
/// with a pulsing ring (a white "Needs you" label when it waits on you, the red × when it failed), the next ones in
/// text3.
struct PlanCard: View {
    let steps: [StepVm]
    var failed = false
    var needsYou = false
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var pulse = false

    var body: some View {
        let now = steps.firstIndex { PlanCard.isNow($0) }
        VStack(alignment: .leading, spacing: 0) {
            Header(text: "Plan")
            ForEach(Array(steps.enumerated()), id: \.offset) { i, s in
                let done = s.state == "done"
                let current = i == now
                HStack(alignment: .top, spacing: 12) {
                    Text(verbatim: s.doneMs > 0 ? Fmt.clock(s.doneMs) : "")
                        .font(Theme.mono(14))
                        .foregroundStyle(Theme.text3)
                        .frame(width: CGFloat(58).grown, alignment: .leading)
                        .padding(.top, 1)
                        .accessibilityIdentifier(s.doneMs > 0 ? "step-time" : "")
                    ZStack(alignment: .top) {
                        if i < steps.count - 1 {
                            Rectangle().fill(Theme.bg4).frame(width: 1).padding(.top, 14).frame(maxHeight: .infinity)
                        }
                        Group {
                            if current, failed || s.state == "failed" {
                                MarkGlyph(mark: .failed)
                            } else if current {
                                Circle().fill(Theme.text).frame(width: 10, height: 10)
                                    .background(Circle().stroke(Theme.text.opacity(pulse ? 0 : 0.5), lineWidth: 1.5)
                                        .frame(width: pulse ? 22 : 10, height: pulse ? 22 : 10))
                            } else {
                                Circle().fill(done ? Theme.text2 : Color.clear)
                                    .overlay(Circle().strokeBorder(done ? Color.clear : Theme.text3, lineWidth: 1.5))
                                    .frame(width: 10, height: 10)
                            }
                        }
                        .frame(width: 14, height: 14)
                        .padding(.top, 4)
                    }
                    .frame(width: 22)
                    VStack(alignment: .leading, spacing: 6) {
                        Text(s.text)
                            .font(.scaled(size: Theme.mac ? 13 : 16, weight: current ? .semibold : .regular))
                            .foregroundStyle(done ? Theme.text2 : current ? Theme.text : Theme.text3)
                        if current, needsYou {
                            Text("Needs you")
                                .font(.scaled(size: 13, weight: .semibold))
                                .foregroundStyle(Theme.ink)
                                .padding(.horizontal, 10)
                                .frame(height: 24)
                                .background(Capsule().fill(Theme.needsYou))
                        }
                    }
                    .padding(.bottom, i < steps.count - 1 ? 14 : 0)
                    Spacer(minLength: 0)
                }
                .animation(.easeOut(duration: 0.25), value: s.state)
            }
        }
        .padding(.vertical, 4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .onAppear {
            guard !still else { return }
            withAnimation(.easeOut(duration: 1.4).repeatForever(autoreverses: false)) { pulse = true }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("checklist")
    }

    static func isNow(_ s: StepVm) -> Bool { ["now", "doing", "in_progress", "failed"].contains(s.state) }
}

/// The glass capsule under the navigation bar: the current plan step, or Reconnecting.
struct ActivityCapsule: View {
    let text: String
    var count = ""
    var spinning = true
    var icon = ""

    var body: some View {
        HStack(spacing: 7) {
            if spinning { Spinner(size: Theme.mac ? 10 : 12, line: 1.5) }
            if !icon.isEmpty { Image(systemName: icon).font(.scaled(size: Theme.mac ? 11 : 12, weight: .semibold)) }
            Text(text).font(.scaled(size: Theme.mac ? 12 : 14)).foregroundStyle(Theme.text).lineLimit(1)
            if !count.isEmpty { Text(count).font(.scaled(size: Theme.mac ? 12 : 14)).foregroundStyle(Theme.text2) }
        }
        .padding(.horizontal, 14)
        .frame(height: Theme.mac ? 30 : 36)
        .glassEffect(.regular.interactive(), in: .capsule)
    }
}

/// The status shapes: a word always goes with one, never color alone. Running is a pulsing white dot, needs you a white
/// rounded square, then clock, check, pause, a ring for offline and the only red, a circled × for failed.
enum Mark {
    case running, needsYou, scheduled, done, paused, offline, failed, none
}

struct MarkGlyph: View {
    let mark: Mark
    var ink = false
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var dim = false

    var body: some View {
        let c = ink ? Theme.ink : Theme.text
        Group {
            switch mark {
            case .running:
                Circle().fill(c).frame(width: 8, height: 8)
                    .opacity(dim ? 0.3 : 1)
                    .onAppear {
                        guard !still else { return }
                        withAnimation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true)) { dim = true }
                    }
            case .needsYou: RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(c).frame(width: 9, height: 9)
            case .scheduled: Image(systemName: "clock").font(.scaled(size: 11, weight: .semibold))
            case .done: Image(systemName: "checkmark").font(.scaled(size: 10, weight: .bold))
            case .paused: Image(systemName: "pause").font(.scaled(size: 10, weight: .bold))
            case .offline: Circle().strokeBorder(c, lineWidth: 1.6).frame(width: 9, height: 9)
            case .failed:
                Circle().fill(Theme.danger).frame(width: 14, height: 14)
                    .overlay(Image(systemName: "xmark").font(.scaled(size: 7, weight: .heavy)).foregroundStyle(.white))
            case .none: EmptyView()
            }
        }
        .frame(width: mark == .none ? 0 : 14, height: 14)
        .accessibilityHidden(true)
    }
}

extension ThreadVm {
    var mark: Mark {
        switch state {
        case "working": inTurn ? .running : .none
        case "needs_you": .needsYou
        case "done", "review_ready": .done
        case "failed": .failed
        case "paused": .paused
        default: .none
        }
    }
}

/// A thread's state glyph for lists, cards and the sidebar.
struct StatusGlyph: View {
    let thread: ThreadVm

    var body: some View {
        MarkGlyph(mark: thread.mark)
    }
}

/// The status line under a name: glyph, then the words in 14 pt secondary, shimmering only during a turn.
struct StatusLine: View {
    let thread: ThreadVm
    var inverted = false

    var body: some View {
        HStack(spacing: 6) {
            MarkGlyph(mark: thread.mark, ink: inverted)
            Text(thread.stateLine)
                .font(Theme.F.status)
                .lineLimit(1)
                .modifier(StatusText(inverted: inverted, active: thread.inTurn))
        }
    }
}

/// A glyph and words: the one way a status is written (cards, rows, the agenda).
struct StatusWords: View {
    let mark: Mark
    let text: Text
    var strong = false
    var ink = false

    init(_ mark: Mark, _ text: Text, strong: Bool = false, ink: Bool = false) {
        self.mark = mark
        self.text = text
        self.strong = strong
        self.ink = ink
    }

    init(_ mark: Mark, _ words: String, strong: Bool = false, ink: Bool = false) {
        self.init(mark, Text(words), strong: strong, ink: ink)
    }

    var body: some View {
        HStack(spacing: 6) {
            MarkGlyph(mark: mark, ink: ink)
            text
                .font(strong ? Theme.F.status.weight(.semibold) : Theme.F.status)
                .foregroundStyle(ink ? Theme.ink.opacity(0.55) : strong ? Theme.text : Theme.text2)
                .lineLimit(1)
        }
    }
}

private struct StatusText: ViewModifier {
    let inverted: Bool
    let active: Bool

    func body(content: Content) -> some View {
        if inverted {
            content.foregroundStyle(Theme.ink.opacity(0.55))
        } else if active {
            content.shimmer()
        } else {
            content.foregroundStyle(Theme.text2)
        }
    }
}

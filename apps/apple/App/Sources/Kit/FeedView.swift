import ClientKit
import CoreFFI
import SwiftUI

/// What a thread feed needs beyond its items to draw the agent's activity.
struct ThreadLive {
    var thread: ThreadVm?
    var plan: [StepVm] = []
    var machine = ""
    var retry: () -> Void = {}
    var log: () -> Void = {}
}

/// Chat and thread feeds: one renderer for every item kind from the core.
struct FeedView: View {
    let items: [Item]
    let stream: String
    let project: String
    var inThread = false
    var live: ThreadLive?
    /// Chat only: the coordinator is answering, since this time.
    var working = false
    var workingSince: Int64 = 0

    var body: some View {
        let rows = Feed.rows(items)
        let marks = Marks(items: items, thread: live?.thread, working: working)
        LazyVStack(alignment: .leading, spacing: 12) {
            ForEach(rows) { r in
                FeedRowView(row: r, stream: stream, project: project, inThread: inThread, marks: marks, live: live)
            }
            if let live, let t = live.thread {
                tail(t, live: live, rows: rows, marks: marks)
            } else if working, !marks.streaming, !rows.contains(where: Marks.isRunningTools) {
                ActivityLine(since: max(workingSince, marks.lastTs ?? 0))
                    .id("activity:\(marks.lastId)")
            }
        }
        .region("feed")
        .environment(\.toolsBlocked, live?.thread?.state == "needs_you")
    }

    /// The newest thing that moves: Thinking (or the stalled line), or the failure block.
    @ViewBuilder
    private func tail(_ t: ThreadVm, live: ThreadLive, rows: [FeedRow], marks: Marks) -> some View {
        if t.state == "failed" {
            FailureBlock(ts: marks.failedAt ?? t.updatedMs, title: t.reason.isEmpty ? (marks.failure ?? "The run failed") : t.reason,
                         step: live.plan.first(where: PlanCard.isNow)?.text ?? "", retry: live.retry, log: live.log)
        } else if t.inTurn, t.state != "needs_you", !marks.streaming, !rows.contains(where: Marks.isRunningTools) {
            ActivityLine(since: marks.lastTs ?? t.updatedMs, waitingOn: live.machine)
                .id("activity:\(marks.lastId)")
        }
    }
}

/// Per-item facts the feed derives once: how long each thought took, which message streams, which of yours waits.
struct Marks {
    var thoughtMs: [String: Int64] = [:]
    var turnMs: [String: Int64] = [:]
    var queued: Set<String> = []
    var streaming = false
    var streamingId = ""
    var openThought = ""
    var lastTs: Int64?
    var lastId = ""
    var failedAt: Int64?
    var failure: String?

    init(items: [Item], thread: ThreadVm?, working: Bool = false) {
        let inTurn = thread?.inTurn ?? working
        var turnStart: Int64?
        var midTurn = false
        for (i, it) in items.enumerated() {
            switch it {
            case .thought(let id, let ts, _):
                if i + 1 < items.count { thoughtMs[id] = max(1000, items[i + 1].tsMs - ts) } else { openThought = id }
                midTurn = true
            case .agent, .tool:
                midTurn = true
            case .you(let id, let ts, _, _):
                if inTurn, midTurn, i == items.count - 1 || items[(i + 1)...].allSatisfy({ if case .you = $0 { true } else { false } }) {
                    queued.insert(id)
                }
                if !midTurn, turnStart == nil { turnStart = ts }
            case .turnEnd(let id, let ts, _):
                turnMs[id] = ts - (turnStart ?? ts)
                turnStart = nil
                midTurn = false
            case .finished(_, let ts, let summary, let failed, _):
                if failed { failedAt = ts; failure = summary.isEmpty ? nil : summary }
            default:
                break
            }
            if turnStart == nil, midTurn { turnStart = it.tsMs }
        }
        if let last = items.last {
            lastTs = last.tsMs
            lastId = last.itemId
            if inTurn, case .agent(let id, _, _) = last { streaming = true; streamingId = id }
            if inTurn, case .message(let id, _, let author, _, _, _, _, _) = last, author == "coordinator" { streaming = true; streamingId = id }
        }
        if !inTurn { openThought = "" }
    }

    static func isRunningTools(_ r: FeedRow) -> Bool {
        if case .tools(_, let ts) = r { return ts.contains(where: \.running) }
        return false
    }
}

extension Optional where Wrapped == Bool {
    var orFalse: Bool { self ?? false }
}

struct FeedRowView: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let row: FeedRow
    let stream: String
    let project: String
    let inThread: Bool
    var marks = Marks(items: [], thread: nil)
    var live: ThreadLive?

    var body: some View {
        switch row {
        case .tools(_, let tools):
            ToolGroup(tools: tools)
        case .item(let it):
            item(it)
        }
    }

    @ViewBuilder
    private func item(_ it: Item) -> some View {
        switch it {
        case .message(let id, let ts, let author, let authorName, let text, _, _, let outputs):
            if author == "human" {
                YouBubble(text: text)
            } else {
                VStack(alignment: .leading, spacing: 8) {
                    Who(name: author == "peer" ? "from \(authorName) (peer)" : authorName.isEmpty ? "Coordinator" : authorName, ts: ts)
                    if marks.streaming, marks.streamingId == id {
                        StreamingText(text: text, streaming: true)
                    } else {
                        Markdown(text: text)
                    }
                    OutputChips(outputs: outputs, project: project)
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("coordinator-message")
            }
        case .you(let id, _, let text, _):
            if marks.queued.contains(id) { QueuedBubble(text: text) } else { YouBubble(text: text) }
        case .agent(let id, _, let text):
            StreamingText(text: text, streaming: marks.streaming && marks.streamingId == id).accessibilityIdentifier("agent-text")
        case .thought(let id, _, let text):
            if id != marks.openThought { ThoughtRow(text: text, ms: marks.thoughtMs[id] ?? 1000) }
        case .tool:
            EmptyView()
        case .thread(_, _, let t, _):
            ThreadChip(thread: t)
        case .quiet(_, _, let text):
            QuietLine(text: text)
        case .decision(let id, _, let question, let options, let recommended, let chosen):
            VStack(alignment: .leading, spacing: 8) {
                Markdown(text: question)
                FlowChips {
                    ForEach(Array(options.enumerated()), id: \.offset) { i, o in
                        Chip(title: o, primary: chosen >= 0 ? chosen == i : recommended == i) {
                            guard chosen < 0 else { return }
                            Task {
                                await model.run(.decisionAnswer(.with {
                                    $0.stream = stream
                                    $0.id = id
                                    $0.chosen = Int32(i)
                                }))
                            }
                        }
                        .disabled(chosen >= 0)
                        .opacity(chosen >= 0 && chosen != i ? 0.4 : 1)
                    }
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("decision")
        case .approval(_, _, let a):
            if inThread { NeedsYouBlock(approval: a) } else { ApprovalPointer(approval: a, inThread: false) }
        case .question(_, _, let text, let thread):
            VStack(alignment: .leading, spacing: 8) {
                Markdown(text: text)
                if !inThread, !thread.isEmpty {
                    Chip(title: "Answer") { nav.open(.thread(thread)) }
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("question")
        case .finished(_, let ts, let summary, let failed, let outputs):
            if inThread, failed {
                if live?.thread?.state != "failed" { QuietLine(text: "Stopped · \(Fmt.clock(ts))") }
            } else {
                VStack(alignment: .leading, spacing: 8) {
                    if !summary.isEmpty, failed || !inThread { Markdown(text: summary) }
                    OutputChips(outputs: outputs, project: project)
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("finished")
            }
        case .output(_, _, let o):
            OutputChips(outputs: [o], project: project)
        case .brief(_, let ts, let text, let items):
            VStack(alignment: .leading, spacing: 8) {
                Who(name: text.isEmpty ? "Daily brief" : text, ts: ts)
                PlanCard(steps: items)
            }
        case .turnEnd(let id, let ts, let reason):
            switch reason {
            case "", "completed", "end_turn":
                if inThread, let ms = marks.turnMs[id], ms > 0 { DoneLine(ms: ms) }
            case "interrupted": QuietLine(text: "Stopped · \(Fmt.clock(ts))")
            case "error": EmptyView()
            case "limited": QuietLine(text: "Usage limit reached · \(Fmt.clock(ts))")
            default: QuietLine(text: reason)
            }
        }
    }
}

/// Who wrote a message and when: "Coordinator 10:01".
struct Who: View {
    let name: String
    let ts: Int64

    var body: some View {
        HStack(spacing: 6) {
            Text(name).font(.system(size: Theme.mac ? 12 : 13, weight: .semibold)).foregroundStyle(Theme.text)
            Text(Fmt.clock(ts)).font(.system(size: Theme.mac ? 12 : 13)).foregroundStyle(Theme.text2)
        }
        .padding(.top, 6)
    }
}

struct Markdown: View {
    let text: String

    var body: some View {
        Text((try? AttributedString(markdown: text, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(text))
            .font(Theme.F.chat)
            .lineSpacing(Theme.mac ? 5 : 4)
            .foregroundStyle(Theme.text)
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct YouBubble: View {
    let text: String

    var body: some View {
        HStack {
            Spacer(minLength: Theme.mac ? 120 : 60)
            Text(text)
                .font(Theme.F.bubble)
                .lineSpacing(2)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
                .padding(.horizontal, 14)
                .padding(.vertical, 9)
                .background(RoundedRectangle(cornerRadius: Theme.R.bubble, style: .continuous).fill(Theme.mac ? Theme.bg2 : Theme.bg3))
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("you-message")
    }
}

struct QuietLine: View {
    let text: String
    var leading = false

    var body: some View {
        Text(text)
            .font(Theme.F.footnote)
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity, alignment: leading ? .leading : .center)
            .accessibilityIdentifier("quiet")
    }
}

/// A thread in a feed: its face, title and state line. A thread that needs you is white, without a face.
struct ThreadChip: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm

    var body: some View {
        let inverted = thread.state == "needs_you"
        VStack(alignment: .leading, spacing: 8) {
            Button {
                nav.open(.thread(thread.id))
            } label: {
                HStack(spacing: 12) {
                    if !inverted {
                        ThreadFace(thread: thread, radius: Theme.mac ? 12 : 14)
                            .frame(width: Theme.mac ? 88 : 104)
                            .aspectRatio(16 / 10, contentMode: .fit)
                            .background(RoundedRectangle(cornerRadius: Theme.mac ? 12 : 14, style: .continuous).fill(Theme.bg3))
                            .clipShape(RoundedRectangle(cornerRadius: Theme.mac ? 12 : 14, style: .continuous))
                    }
                    VStack(alignment: .leading, spacing: 3) {
                        Text(thread.title).font(Theme.F.rowTitle).lineLimit(1)
                        StatusLine(thread: thread, inverted: inverted)
                    }
                    Spacer(minLength: 0)
                    Image(systemName: "chevron.right").font(.system(size: Theme.mac ? 11 : 15, weight: .semibold))
                        .padding(.trailing, 6)
                }
                .padding(inverted ? EdgeInsets(top: 12, leading: 16, bottom: 12, trailing: 16) : EdgeInsets(top: Theme.mac ? 6 : 8, leading: Theme.mac ? 6 : 8, bottom: Theme.mac ? 6 : 8, trailing: Theme.mac ? 6 : 8))
                .foregroundStyle(inverted ? Color.black : Theme.text)
                .background(RoundedRectangle(cornerRadius: Theme.mac ? 18 : Theme.R.threadCard, style: .continuous)
                    .fill(inverted ? Color.white : (Theme.mac ? Color.white.opacity(0.06) : Theme.bg2)))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("thread-chip")
            OpenSignIn(thread: thread)
        }
    }
}

struct ApprovalPointer: View {
    @Environment(Nav.self) private var nav
    let approval: ApprovalVm
    let inThread: Bool

    var body: some View {
        let pending = approval.status == "pending"
        let white = pending && !inThread
        Button {
            nav.open(.approval(approval.id))
        } label: {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 3) {
                    Text(approval.actionText)
                        .font(approval.isMono ? Theme.F.inboxActionMono : Theme.F.rowTitle)
                        .lineLimit(1)
                    if white {
                        Text(approval.threadTitle + (approval.env == "prod" ? " · production" : ""))
                            .font(Theme.F.cardMeta)
                            .foregroundStyle(Color.black.opacity(0.55))
                    }
                }
                if !white {
                    Spacer(minLength: 8)
                    Text(statusWord).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                } else {
                    Spacer(minLength: 0)
                }
                Image(systemName: "chevron.right").font(.system(size: Theme.mac ? 11 : 14, weight: .semibold))
            }
            .padding(.horizontal, white ? 16 : 12)
            .padding(.vertical, white ? 12 : 10)
            .foregroundStyle(white ? Color.black : Theme.text)
            .background(RoundedRectangle(cornerRadius: white ? (Theme.mac ? 18 : Theme.R.threadCard) : Theme.R.tool, style: .continuous)
                .fill(white ? Color.white : Theme.card))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("approval-pointer")
    }

    private var statusWord: String {
        switch approval.status {
        case "pending": return "Waiting for approval"
        case "allowed": return "Approved"
        case "denied": return "Denied"
        default: return "Expired"
        }
    }
}

struct OutputChips: View {
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    let outputs: [OutputVm]
    let project: String

    var body: some View {
        if !outputs.isEmpty {
            FlowChips {
                ForEach(outputs, id: \.name) { o in
                    Chip(title: o.name) { open(o) }
                        .accessibilityIdentifier("output-chip")
                }
            }
        }
    }

    private func open(_ o: OutputVm) {
        if let m = o.url.wholeMatch(of: /schedule:([^:]+):(.+)/) {
            nav.open(.scheduleRun(project, String(m.1), String(m.2)))
        } else if let u = URL(string: o.url), u.scheme != nil {
            openURL(u)
        }
    }
}

struct ToolBody: View {
    let tool: ToolCall
    let several: Bool

    var body: some View {
        let diffs = tool.content.filter { $0.type == "diff" }
        VStack(alignment: .leading, spacing: 8) {
            if several {
                HStack {
                    Text(tool.displayTitle)
                        .font(tool.isCommand ? .system(size: 13, design: .monospaced) : Theme.F.tool)
                    Spacer()
                    Text(tool.result).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                }
                .padding(.horizontal, 4)
            }
            ForEach(diffs, id: \.path) { d in
                CodeBlock(header: "\(d.path)   \(Feed.diffStat(d.diff))", lines: d.diff.split(separator: "\n", omittingEmptySubsequences: false)
                    .filter { !$0.hasPrefix("+++") && !$0.hasPrefix("---") && !$0.hasPrefix("@@") }
                    .map { l in
                        (String(l.dropFirst()), l.hasPrefix("+") ? 1 : l.hasPrefix("-") ? -1 : 0)
                    })
            }
            let text = diffs.isEmpty ? tool.text : ""
            if !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                CodeBlock(header: nil, lines: text.trimmingCharacters(in: .newlines)
                    .split(separator: "\n", omittingEmptySubsequences: false).suffix(200).map { (String($0), 0) })
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("tool-body")
    }
}

/// Code and diffs: added lines lit, removed lines struck through.
struct CodeBlock: View {
    let header: String?
    let lines: [(String, Int)]

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let header {
                Text(header)
                    .font(.system(size: 12, weight: .semibold))
                    .foregroundStyle(Theme.text2)
                    .padding(.horizontal, 12)
                    .padding(.vertical, 8)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Theme.bg2)
            }
            ScrollView(.horizontal, showsIndicators: false) {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(Array(lines.enumerated()), id: \.offset) { _, l in
                        Text(l.0.isEmpty ? " " : l.0)
                            .font(.system(size: 12.5, design: .monospaced))
                            .lineSpacing(4)
                            .foregroundStyle(l.1 > 0 ? Theme.text : l.1 < 0 ? Theme.text3 : Theme.text2)
                            .strikethrough(l.1 < 0, color: Color.white.opacity(0.25))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 1.5)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(l.1 > 0 ? Color.white.opacity(0.09) : Color.clear)
                    }
                }
                .padding(.vertical, 8)
            }
        }
        .background(Theme.code)
        .clipShape(RoundedRectangle(cornerRadius: Theme.R.tool, style: .continuous))
        .textSelection(.enabled)
    }
}

/// The message box at the bottom of a chat or thread: a plus button and a glass capsule field.
struct Composer: View {
    @Environment(Nav.self) private var nav
    var placeholder = "Message"
    /// A turn is running: an empty field offers Stop in the send slot.
    var active = false
    var stop: (() async -> Void)?
    let send: (String) async -> Bool
    @State private var text = ""
    @State private var busy = false
    @FocusState private var focused: Bool

    var body: some View {
        let ready = !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        HStack(alignment: .bottom, spacing: Theme.mac ? 0 : 10) {
            if !Theme.mac {
                Image(systemName: "plus")
                    .font(.system(size: 19, weight: .regular))
                    .frame(width: 44, height: 44)
                    .glassEffect(.regular, in: .circle)
            }
            HStack(alignment: .bottom, spacing: 8) {
                if Theme.mac {
                    Image(systemName: "plus")
                        .font(.system(size: 15))
                        .foregroundStyle(Theme.text2)
                        .frame(width: 28, height: 44)
                }
                TextField(placeholder, text: $text, prompt: Text(placeholder).foregroundStyle(Theme.text3), axis: .vertical)
                    .font(.system(size: Theme.mac ? 14 : 17))
                    .lineLimit(1...8)
                    .focused($focused)
                    .padding(.vertical, 11)
                    .onSubmit(submit)
                    #if os(macOS)
                    .textFieldStyle(.plain)
                    .onKeyPress(.return, phases: .down) { press in
                        if press.modifiers.contains(.shift) { return .ignored }
                        submit()
                        return .handled
                    }
                    #endif
                    .accessibilityIdentifier("composer")
                ZStack {
                    if ready {
                        Button(action: submit) {
                            Image(systemName: "arrow.up").font(.system(size: Theme.mac ? 13 : 15, weight: .bold))
                                .frame(width: Theme.mac ? 30 : 34, height: Theme.mac ? 30 : 34)
                                .foregroundStyle(Color.black)
                                .background(Circle().fill(Color.white))
                        }
                        .buttonStyle(.plain)
                        .disabled(busy)
                        .accessibilityIdentifier("send")
                        .keyboardShortcut(.return, modifiers: .command)
                        .transition(.opacity)
                    } else if active, let stop {
                        Button {
                            Task { await stop() }
                        } label: {
                            RoundedRectangle(cornerRadius: 3, style: .continuous).fill(Color.black)
                                .frame(width: 11, height: 11)
                                .frame(width: Theme.mac ? 30 : 34, height: Theme.mac ? 30 : 34)
                                .background(Circle().fill(Color.white))
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel("Stop")
                        .accessibilityIdentifier("stop")
                        .transition(.opacity)
                    }
                }
                .padding(.bottom, Theme.mac ? 7 : 5)
                .animation(.easeOut(duration: 0.2), value: ready)
                .animation(.easeOut(duration: 0.2), value: active)
            }
            .padding(.leading, Theme.mac ? 10 : 16)
            .padding(.trailing, 6)
            .frame(minHeight: 44)
            .glassEffect(.regular, in: .rect(cornerRadius: 22))
        }
        .frame(maxWidth: Theme.mac ? 640 : .infinity)
        .padding(.horizontal, Theme.mac ? 20 : 12)
        .padding(.top, 8)
        .padding(.bottom, Theme.mac ? 16 : 6)
        .frame(maxWidth: .infinity)
        .onChange(of: nav.focusComposer) { _, _ in focused = true }
        .onDisappear { focused = false }
    }

    private func submit() {
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !t.isEmpty, !busy else { return }
        busy = true
        Task {
            if await send(t) { text = "" }
            busy = false
        }
    }
}

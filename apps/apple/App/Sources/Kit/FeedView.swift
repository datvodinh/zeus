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
        let tagged = Set(items.flatMap { it -> [String] in
            switch it {
            case .message(_, _, _, _, let text, _, _, _, _, _, _):
                return text.matches(of: /\(thread:([^)\s]+)\)/).map { String($0.output.1) }
            case .question(_, _, let q) where q.state == "open" && !q.thread.isEmpty:
                return [q.thread]
            default:
                return []
            }
        })
        LazyVStack(alignment: .leading, spacing: 12) {
            ForEach(rows) { r in
                FeedRowView(row: r, stream: stream, project: project, inThread: inThread, marks: marks, live: live, tagged: tagged)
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
            if inTurn, case .message(let id, _, let author, _, _, _, _, _, _, _, _) = last, author == "coordinator" { streaming = true; streamingId = id }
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
    /// Threads the coordinator named in its words (their tag stands for them) or whose open question has its own
    /// connector: no second connector line.
    var tagged: Set<String> = []

    var body: some View {
        switch row {
        case .tools(_, let tools):
            if inThread, nav.compact { StepRows(tools: tools) } else if inThread { ToolGroup(tools: tools) }
        case .item(let it):
            item(it)
        }
    }

    @ViewBuilder
    private func item(_ it: Item) -> some View {
        switch it {
        case .message(let id, let ts, let author, let authorName, let text, _, _, let outputs, let files, let thread, let threadTitle):
            if author == "human" {
                VStack(alignment: .trailing, spacing: 6) {
                    if !files.isEmpty { SentFiles(project: project, files: files) }
                    if !text.isEmpty { YouBubble(text: text) }
                }
            } else {
                VStack(alignment: .leading, spacing: 8) {
                    if author == "peer" { Who(name: "from \(authorName) (peer)", ts: ts) }
                    if author == "thread", !inThread {
                        Connector(thread: thread, title: threadTitle.isEmpty ? "Thread" : threadTitle, meta: Fmt.clock(ts))
                    }
                    if marks.streaming, marks.streamingId == id {
                        StreamingText(text: text, streaming: true)
                    } else {
                        ProseText(text: text, project: project)
                    }
                    OutputChips(outputs: outputs, project: project)
                    FileChips(project: project, files: files)
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier(author == "thread" ? "thread-post" : "coordinator-message")
            }
        case .you(let id, _, let text, _):
            if marks.queued.contains(id) { QueuedBubble(text: text) } else { YouBubble(text: text) }
        case .agent(let id, _, let text):
            StreamingText(text: text, streaming: marks.streaming && marks.streamingId == id).accessibilityIdentifier("agent-text")
        case .thought(let id, _, let text):
            if id != marks.openThought { ThoughtRow(text: text, ms: marks.thoughtMs[id] ?? 1000) }
        case .tool:
            EmptyView()
        case .thread(_, _, let t):
            if !inThread, !tagged.contains(t.id) { ThreadLine(thread: t) }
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
            if a.status == "pending" {
                QuietLine(text: a.action == "peer_message" ? "A message waits for you in the Inbox" : "Waiting in the Inbox")
            }
        case .question(_, let ts, let q):
            VStack(alignment: .leading, spacing: 12) {
                if q.from != "coordinator", !inThread {
                    Connector(thread: q.thread, title: q.threadTitle.isEmpty ? "Thread" : q.threadTitle,
                              meta: q.state == "open" ? (q.items.count > 1 ? "\(q.items.count) questions" : Fmt.age(ts)) : Fmt.clock(ts),
                              asking: q.state == "open")
                }
                QuestionPanel(q: q, from: inThread ? "thread" : "chat")
            }
            .id("q:\(q.id)")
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
            Text(name).font(.scaled(size: Theme.mac ? 12 : 13, weight: .semibold)).foregroundStyle(Theme.text)
            Text(Fmt.clock(ts)).font(.scaled(size: Theme.mac ? 12 : 13)).foregroundStyle(Theme.text2)
        }
        .padding(.top, 6)
    }
}

struct Markdown: View {
    let text: String

    var body: some View {
        Text((try? AttributedString(markdown: text, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(text))
            .font(Theme.F.chat)
            .lineSpacing(5)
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
                        .font(tool.isCommand ? .scaled(size: 13, design: .monospaced) : Theme.F.tool)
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
                    .font(.scaled(size: 12, weight: .semibold))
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
                            .font(.scaled(size: 12.5, design: .monospaced))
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

/// The composer (design system 11): one glass row, 56 tall. + on the left, the text, then the mic and Send, which
/// always keep their slots. It grows upward to six lines. Dictation fills the same message; while you answer a
/// question in your own words, a chip names it above the text.
struct Composer: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    var placeholder = "Message"
    var project: String?
    /// A turn is running: an empty field offers Stop in the send slot.
    var active = false
    var stop: (() async -> Void)?
    let send: (String) async -> Bool
    @State private var text = ""
    @State private var busy = false
    @State private var dictation = Dictation()
    @State private var attaching = false
    @FocusState private var focused: Bool

    /// Files wait in the tray for the next message (the project chat on iPhone).
    private var hasFiles: Bool { project.map { !client.attachments.tray($0).isEmpty } ?? false }

    var body: some View {
        let typed = !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        let ready = typed || (hasFiles && nav.answering == nil)
        VStack(alignment: .leading, spacing: 6) {
            if let q = nav.answering { answeringChip(q) }
            if let project, nav.answering == nil { ComposerTray(project: project) }
            HStack(alignment: .bottom, spacing: 8) {
                plus
                TextField(placeholder, text: dictation.on ? .constant(joined) : $text,
                          prompt: Text(placeholder).foregroundStyle(Theme.text3), axis: .vertical)
                    .font(.scaled(size: Theme.mac ? 14 : 19))
                    .lineSpacing(4)
                    .lineLimit(1...6)
                    .focused($focused)
                    .disabled(dictation.on)
                    .padding(.vertical, 8)
                    .frame(minHeight: 40)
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
                #if os(iOS)
                mic
                #endif
                sendSlot(ready: ready)
            }
            if !dictation.error.isEmpty {
                Text(dictation.error).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                    .padding(.horizontal, 8).padding(.bottom, 4)
            }
        }
        .padding(8)
        .frame(minHeight: 56)
        .glassEffect(.regular, in: .rect(cornerRadius: 28))
        .frame(maxWidth: Theme.mac ? 640 : .infinity)
        .padding(.horizontal, Theme.mac ? 20 : 16)
        .padding(.top, 8)
        .padding(.bottom, 8)
        .frame(maxWidth: .infinity)
        .onChange(of: nav.focusComposer) { _, _ in focused = true }
        #if os(iOS)
        .sheet(isPresented: $attaching) { if let project { AttachSheet(project: project) } }
        #endif
        .onDisappear {
            focused = false
            if dictation.on { dictation.cancel() }
            nav.answering = nil
        }
        #if os(iOS)
        .sensoryFeedback(.impact(weight: .light), trigger: dictation.on)
        #endif
    }

    /// Typed words, then the spoken ones as they come.
    private var joined: String {
        [text, dictation.text].filter { !$0.isEmpty }.joined(separator: text.isEmpty || text.hasSuffix(" ") ? "" : " ")
    }

    private func answeringChip(_ q: QuestionVm) -> some View {
        HStack(spacing: 8) {
            Text("Answering \(q.threadTitle.isEmpty ? "the question" : q.threadTitle)")
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
            Button { nav.answering = nil } label: {
                Image(systemName: "xmark").font(.scaled(size: 12, weight: .bold)).foregroundStyle(Theme.text2)
                    .frame(width: 24, height: 24)
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Stop answering")
            .accessibilityIdentifier("answering-cancel")
        }
        .padding(.leading, 12)
        .padding(.trailing, 6)
        .frame(height: 32)
        .background(Capsule().fill(Color.white.opacity(0.1)))
        .accessibilityIdentifier("answering-chip")
    }

    @ViewBuilder
    private var plus: some View {
        #if os(iOS)
        Button { attaching = true } label: { circle("plus", fill: Color.white.opacity(0.1), ink: Theme.text) }
            .buttonStyle(.plain)
            .disabled(project == nil)
            .opacity(project == nil ? 0.4 : 1)
            .accessibilityLabel("Add")
            .accessibilityIdentifier("composer-plus")
        #else
        if let project {
            Menu {
                Button { nav.newScheduleProject = project; nav.newSchedule = true } label: {
                    Label("New Schedule", systemImage: "calendar.badge.plus")
                }
                .accessibilityIdentifier("composer-new-schedule")
            } label: { circle("plus", fill: Color.white.opacity(0.1), ink: Theme.text) }
                .menuIndicator(.hidden)
                .accessibilityLabel("Add")
                .accessibilityIdentifier("composer-plus")
        }
        #endif
    }

    /// The mic never hides. Dictating, it is a tinted circle with the live waveform; a tap keeps the words.
    @ViewBuilder
    private var mic: some View {
        Button {
            if dictation.on {
                text = joinedAfterStop()
            } else {
                Task { await dictation.start() }
            }
        } label: {
            if dictation.on {
                Waveform(levels: Array(dictation.levels.suffix(5)))
                    .frame(width: 22, height: 18)
                    .frame(width: 40, height: 40)
                    .background(Circle().fill(Color.white.opacity(0.18)))
            } else {
                circle("mic", fill: .clear, ink: Theme.text)
            }
        }
        .buttonStyle(.plain)
        .accessibilityLabel(dictation.on ? "Stop dictating" : "Dictate")
        .accessibilityIdentifier(dictation.on ? "dictation-stop" : "dictate")
    }

    private func joinedAfterStop() -> String {
        let spoken = dictation.stop()
        return [text, spoken].filter { !$0.isEmpty }.joined(separator: text.isEmpty || text.hasSuffix(" ") ? "" : " ")
    }

    @ViewBuilder
    private func sendSlot(ready: Bool) -> some View {
        if !ready, active, let stop, nav.answering == nil {
            Button { Task { await stop() } } label: {
                RoundedRectangle(cornerRadius: 3, style: .continuous).fill(Theme.text)
                    .frame(width: 11, height: 11)
                    .frame(width: 40, height: 40)
                    .background(Circle().fill(Color.white.opacity(0.18)))
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Stop")
            .accessibilityIdentifier("stop")
        } else {
            Button(action: submit) {
                circle("arrow.up", fill: ready || dictation.on ? Theme.text : Color.white.opacity(0.1),
                       ink: ready || dictation.on ? Theme.ink : Theme.text3, weight: .bold)
            }
            .buttonStyle(.plain)
            .disabled(!(ready || dictation.on) || busy)
            .accessibilityLabel("Send")
            .accessibilityIdentifier("send")
            .keyboardShortcut(.return, modifiers: .command)
        }
    }

    private func circle(_ symbol: String, fill: Color, ink: Color, weight: Font.Weight = .regular) -> some View {
        Image(systemName: symbol)
            .font(.scaled(size: symbol == "arrow.up" ? 16 : 19, weight: weight))
            .foregroundStyle(ink)
            .frame(width: 40, height: 40)
            .background(Circle().fill(fill))
            .contentShape(Circle())
            .animation(.easeOut(duration: 0.15), value: fill)
    }

    private func submit() {
        if dictation.on { text = joinedAfterStop() }
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        if let q = nav.answering {
            guard !t.isEmpty else { return }
            nav.answered = OwnAnswer(id: q.id, text: t)
            nav.answering = nil
            text = ""
            return
        }
        guard !t.isEmpty || hasFiles, !busy else { return }
        busy = true
        Task {
            if await send(t) { text = "" }
            busy = false
        }
    }
}

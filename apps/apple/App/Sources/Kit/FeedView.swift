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
        let chips = Set(items.compactMap { if case .thread(_, _, let t) = $0 { t.id } else { nil } })
        LazyVStack(alignment: .leading, spacing: 12) {
            ForEach(rows) { r in
                FeedRowView(row: r, stream: stream, project: project, inThread: inThread, marks: marks, live: live, chips: chips)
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
    /// Threads with a chip in this feed: their pending approval shows on the chip, not twice.
    var chips: Set<String> = []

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
        case .message(let id, let ts, let author, let authorName, let text, _, _, let outputs, let files, _, _):
            if author == "human" {
                VStack(alignment: .trailing, spacing: 6) {
                    if !files.isEmpty { SentFiles(project: project, files: files) }
                    if !text.isEmpty { YouBubble(text: text) }
                }
            } else {
                VStack(alignment: .leading, spacing: 8) {
                    if author == "peer" { Who(name: "from \(authorName) (peer)", ts: ts) }
                    if marks.streaming, marks.streamingId == id {
                        StreamingText(text: text, streaming: true)
                    } else {
                        Markdown(text: text)
                    }
                    OutputChips(outputs: outputs, project: project)
                    FileCards(project: project, files: files)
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
        case .thread(_, _, let t):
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
            if inThread {
                NeedsYouBlock(approval: a)
            } else if !(a.status == "pending" && chips.contains(a.thread)) {
                ApprovalPointer(approval: a, inThread: false)
            }
        case .question(_, _, let q):
            VStack(alignment: .leading, spacing: 8) {
                Markdown(text: q.items.first?.prompt ?? "")
                if !inThread, !q.thread.isEmpty {
                    Chip(title: "Answer") { nav.open(.thread(q.thread)) }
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

/// A thread in a feed: a surface card (radius 22) with its 104 × 66 live thumbnail, the name and its status. A
/// thread that needs you is a white block without buttons: the meta in mono, then the ask; a tap opens the approval.
struct ThreadChip: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    let thread: ThreadVm

    var body: some View {
        let needs = thread.state == "needs_you"
        let ask = needs ? client.inbox().pending.first { $0.thread == thread.id } : nil
        VStack(alignment: .leading, spacing: 8) {
            Button {
                if let ask { nav.open(.approval(ask.id)) } else { nav.open(.thread(thread.id)) }
            } label: {
                if needs {
                    NeedsYouCard(since: ask?.createdMs ?? thread.updatedMs,
                                 headline: ask.map(NeedsYouCard.headline) ?? (thread.reason.isEmpty ? thread.title : thread.reason),
                                 command: ask.flatMap(NeedsYouCard.command))
                } else {
                    HStack(spacing: 12) {
                        ThreadFace(thread: thread, radius: Theme.R.inner)
                            .frame(width: Theme.mac ? 88 : 104, height: Theme.mac ? 55 : 66)
                            .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(Theme.bg3))
                            .clipShape(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous))
                        VStack(alignment: .leading, spacing: 3) {
                            Text(thread.title).font(.scaled(size: Theme.mac ? 13 : 16, weight: .semibold)).lineLimit(1)
                            StatusWords(thread.mark, thread.stateLine)
                        }
                        Spacer(minLength: 0)
                        Image(systemName: "chevron.right").font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                            .foregroundStyle(Theme.text3)
                            .padding(.trailing, 8)
                    }
                    .padding(8)
                    .foregroundStyle(Theme.text)
                    .background(RoundedRectangle(cornerRadius: Theme.mac ? 18 : Theme.R.card, style: .continuous)
                        .fill(Theme.mac ? Color.white.opacity(0.06) : Theme.bg2))
                    .contentShape(Rectangle())
                }
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityLabel(needs ? "\(thread.title), needs you" : thread.title)
            .accessibilityIdentifier("thread-chip")
            OpenSignIn(thread: thread)
        }
    }
}

/// What needs you, in a chat: one white block. "Needs you · now", the action, then the command in mono. A tap opens
/// the approval sheet; there are no buttons on it.
struct NeedsYouCard: View {
    let since: Int64
    let headline: String
    var command: String?

    static func headline(_ a: ApprovalVm) -> String {
        if let amount = a.amount { return amount }
        if a.isMono { return a.consequence.isEmpty ? a.actionText : a.consequence }
        return a.actionText
    }

    static func command(_ a: ApprovalVm) -> String? {
        a.isMono && a.amount == nil ? a.actionText : nil
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 7) {
                RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.ink).frame(width: 9, height: 9)
                Text("Needs you \u{00B7} \(Fmt.age(since))").font(.scaled(size: 14)).foregroundStyle(Theme.ink.opacity(0.55))
            }
            Text(headline)
                .font(.scaled(size: 21, weight: .semibold))
                .foregroundStyle(Theme.ink)
                .lineLimit(2)
                .multilineTextAlignment(.leading)
            if let command, !command.isEmpty {
                Text(command)
                    .font(Theme.mono(13.5))
                    .foregroundStyle(Theme.ink.opacity(0.5))
                    .lineLimit(1)
                    .truncationMode(.tail)
            }
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.needsYou))
        .contentShape(Rectangle())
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
            if white {
                NeedsYouCard(since: approval.createdMs, headline: NeedsYouCard.headline(approval), command: NeedsYouCard.command(approval))
            } else {
                HStack(spacing: 10) {
                    Text(approval.actionText)
                        .font(approval.isMono ? Theme.F.inboxActionMono : Theme.F.rowTitle)
                        .lineLimit(1)
                    Spacer(minLength: 8)
                    Text(statusWord).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                    Image(systemName: "chevron.right").font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 10)
                .foregroundStyle(Theme.text)
                .background(RoundedRectangle(cornerRadius: Theme.R.tool, style: .continuous).fill(Theme.card))
                .contentShape(Rectangle())
            }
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

/// The composer: one glass block (radius 30, 12 pt from the edges). The field on top, then a bar with + on the left
/// (New Schedule for this project) and the mic and the white Send on the right; while a turn runs, an empty field
/// offers Stop instead. Dictating swaps the bar for Cancel, the live waveform, Stop and Send.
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
        let ready = !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || hasFiles
        VStack(alignment: .leading, spacing: 2) {
            if let project { ComposerTray(project: project) }
            TextField(placeholder, text: dictation.on ? .constant(dictation.text) : $text,
                      prompt: Text(dictation.on ? "Listening\u{2026}" : placeholder).foregroundStyle(Theme.text3), axis: .vertical)
                .font(.scaled(size: Theme.mac ? 14 : 17))
                .lineLimit(1...8)
                .focused($focused)
                .disabled(dictation.on)
                .padding(.horizontal, Theme.mac ? 12 : 16)
                .padding(.top, Theme.mac ? 10 : 14)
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
            if dictation.on {
                listening
            } else {
                bar(ready: ready)
            }
            if !dictation.error.isEmpty {
                Text(dictation.error).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                    .padding(.horizontal, 16).padding(.bottom, 8)
            }
        }
        .glassEffect(.regular, in: .rect(cornerRadius: Theme.mac ? 18 : Theme.R.composer))
        .frame(maxWidth: Theme.mac ? 640 : .infinity)
        .padding(.horizontal, Theme.mac ? 20 : 12)
        .padding(.top, 8)
        .padding(.bottom, Theme.mac ? 16 : 6)
        .frame(maxWidth: .infinity)
        .onChange(of: nav.focusComposer) { _, _ in focused = true }
        #if os(iOS)
        .sheet(isPresented: $attaching) { if let project { AttachSheet(project: project) } }
        #endif
        .onDisappear {
            focused = false
            if dictation.on { dictation.cancel() }
        }
        #if os(iOS)
        .sensoryFeedback(.impact(weight: .light), trigger: dictation.on)
        #endif
    }

    private func bar(ready: Bool) -> some View {
        HStack(spacing: 6) {
            #if os(iOS)
            if project != nil {
                Button { attaching = true } label: {
                    Image(systemName: "plus")
                        .font(.scaled(size: 19))
                        .foregroundStyle(Theme.text)
                        .frame(width: 40, height: 40)
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Add")
                .accessibilityIdentifier("composer-plus")
            }
            #else
            if let project {
                Menu {
                    Button { nav.newScheduleProject = project; nav.newSchedule = true } label: {
                        Label("New Schedule", systemImage: "calendar.badge.plus")
                    }
                    .accessibilityIdentifier("composer-new-schedule")
                } label: {
                    Image(systemName: "plus")
                        .font(.scaled(size: 19))
                        .foregroundStyle(Theme.text)
                        .frame(width: 40, height: 40)
                        .contentShape(Circle())
                }
                .menuIndicator(.hidden)
                .accessibilityLabel("Add")
                .accessibilityIdentifier("composer-plus")
            }
            #endif
            Spacer(minLength: 0)
            #if os(iOS)
            if !ready {
                Button { Task { await dictation.start() } } label: {
                    Image(systemName: "mic")
                        .font(.scaled(size: 18))
                        .foregroundStyle(Theme.text)
                        .frame(width: 40, height: 40)
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Dictate")
                .accessibilityIdentifier("dictate")
            }
            #endif
            ZStack {
                if ready {
                    Button(action: submit) { round("arrow.up") }
                        .buttonStyle(.plain)
                        .disabled(busy)
                        .accessibilityLabel("Send")
                        .accessibilityIdentifier("send")
                        .keyboardShortcut(.return, modifiers: .command)
                        .transition(.opacity)
                } else if active, let stop {
                    Button { Task { await stop() } } label: {
                        RoundedRectangle(cornerRadius: 3, style: .continuous).fill(Theme.ink)
                            .frame(width: 11, height: 11)
                            .frame(width: 34, height: 34)
                            .background(Circle().fill(Theme.needsYou))
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Stop")
                    .accessibilityIdentifier("stop")
                    .transition(.opacity)
                }
            }
            .animation(.easeOut(duration: 0.2), value: ready)
            .animation(.easeOut(duration: 0.2), value: active)
        }
        .padding(.horizontal, 6)
        .padding(.bottom, 6)
        .frame(minHeight: 46)
    }

    /// Dictating: Cancel, the waveform, Stop (keep the words) and Send.
    private var listening: some View {
        HStack(spacing: 10) {
            Button("Cancel") { dictation.cancel() }
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .buttonStyle(.plain)
                .frame(minWidth: 44, minHeight: 40)
                .padding(.leading, 10)
                .accessibilityIdentifier("dictation-cancel")
            Waveform(levels: dictation.levels).frame(maxWidth: .infinity)
            Button { text = dictation.stop() } label: {
                RoundedRectangle(cornerRadius: 3, style: .continuous).fill(Theme.text)
                    .frame(width: 11, height: 11)
                    .frame(width: 34, height: 34)
                    .background(Circle().fill(Theme.fill3))
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Stop")
            .accessibilityIdentifier("dictation-stop")
            Button {
                text = dictation.stop()
                submit()
            } label: { round("arrow.up") }
                .buttonStyle(.plain)
                .accessibilityLabel("Send")
                .accessibilityIdentifier("dictation-send")
        }
        .padding(.trailing, 6)
        .padding(.bottom, 6)
        .frame(minHeight: 46)
        .transition(.opacity)
    }

    private func round(_ symbol: String) -> some View {
        Image(systemName: symbol).font(.scaled(size: Theme.mac ? 13 : 15, weight: .bold))
            .frame(width: Theme.mac ? 30 : 34, height: Theme.mac ? 30 : 34)
            .foregroundStyle(Theme.ink)
            .background(Circle().fill(Theme.needsYou))
    }

    private func submit() {
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !t.isEmpty || hasFiles, !busy else { return }
        busy = true
        Task {
            if await send(t) { text = "" }
            busy = false
        }
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FeedRowView: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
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
    /// A thread post right under one from the same thread: no connector of its own.
    var continued = false

    var body: some View {
        switch row {
        case .tools(_, let tools):
            if inThread {
                let thread = String(stream.dropFirst("thread:".count))
                let steps = steps(of: tools, thread: thread)
                if nav.compact || !steps.isEmpty {
                    StepRows(tools: tools, thread: thread, steps: steps)
                } else {
                    ToolGroup(tools: tools)
                }
            }
        case .item(let it):
            item(it)
        }
    }

    /// The steps the group's calls made, from the core's steps list.
    private func steps(of tools: [ToolCall], thread: String) -> [StepRowVm] {
        let ids = Set(tools.map(\.id))
        return client.steps(thread).rows.filter { ids.contains($0.call) }
    }

    @ViewBuilder
    // One case per kind of feed item, each a line or two.
    // swiftlint:disable:next cyclomatic_complexity
    private func item(_ it: Item) -> some View {
        switch it {
        case .message(let id, let ts, let author, let authorName, let text, _, _, let outputs, let files, let thread, let threadTitle, let mk):
            if MessageActions.shared.deleting.contains(id) {
                DeletedLine(id: id, leading: author != "human")
            } else if author == "human" {
                let ref = MessageRef(stream: stream, id: id, text: text, mine: true, author: "You", project: project)
                VStack(alignment: .trailing, spacing: 6) {
                    if !files.isEmpty { SentFiles(project: project, files: files) }
                    if !text.isEmpty { YouBubble(text: text, marks: mk, ref: ref) }
                    if mk.hasLine { MarkLine(marks: mk, ref: ref) }
                }
                .frame(maxWidth: .infinity, alignment: .trailing)
            } else {
                let name = author == "thread" ? threadTitle : author == "coordinator" ? "" : authorName
                let ref = MessageRef(stream: stream, id: id, text: text, mine: false, author: name, project: project)
                VStack(alignment: .leading, spacing: 8) {
                    if author == "peer" { Who(name: "from \(authorName) (peer)", ts: ts) }
                    if author == "thread", !inThread, !continued {
                        Connector(thread: thread, title: threadTitle.isEmpty ? "Thread" : threadTitle, meta: postMeta(thread, ts))
                    }
                    Group {
                        if marks.streaming, marks.streamingId == id {
                            StreamingText(text: text, streaming: true)
                        } else {
                            ProseText(text: text, project: project)
                        }
                    }
                    .holdable(text.isEmpty ? nil : ref, marks: mk)
                    .swipeReply(text.isEmpty ? nil : ref)
                    if !mk.chips.isEmpty { ReactionRow(marks: mk, ref: ref) }
                    if mk.hasLine { MarkLine(marks: mk, ref: ref, chips: false) }
                    OutputChips(outputs: outputs, project: project, inThread: inThread)
                    FileChips(project: project, files: files)
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier(author == "thread" ? "thread-post" : "coordinator-message")
            }
        case .you(let id, _, let text, _, let author, let mk, let quote):
            if MessageActions.shared.deleting.contains(id) {
                DeletedLine(id: id, leading: author == "coordinator")
            } else if author == "coordinator" {
                // The coordinator's note to this thread: the receiving side of a relay (design system 62).
                RelayRow(id: id, sent: false, text: text, project: project)
            } else if marks.queued.contains(id) {
                QueuedBubble(text: text)
            } else {
                let ref = MessageRef(stream: stream, id: id, text: text, mine: true, author: "You", project: project)
                VStack(alignment: .trailing, spacing: 6) {
                    if !quote.path.isEmpty { QuoteChip(path: quote.path, from: quote.startLine, to: quote.endLine) }
                    YouBubble(text: text, marks: mk, ref: ref)
                    if mk.hasLine { MarkLine(marks: mk, ref: ref) }
                }
                .frame(maxWidth: .infinity, alignment: .trailing)
            }
        case .agent(let id, _, let text, let mk):
            if MessageActions.shared.deleting.contains(id) {
                DeletedLine(id: id, leading: true)
            } else {
                let ref = MessageRef(stream: stream, id: id, text: text, mine: false, author: live?.thread?.title ?? "the agent", project: project)
                VStack(alignment: .leading, spacing: 8) {
                    StreamingText(text: text, streaming: marks.streaming && marks.streamingId == id, project: project)
                        .accessibilityIdentifier("agent-text")
                        .holdable(text.isEmpty ? nil : ref, marks: mk)
                        .swipeReply(text.isEmpty ? nil : ref)
                    if !mk.chips.isEmpty { ReactionRow(marks: mk, ref: ref) }
                    if mk.hasLine { MarkLine(marks: mk, ref: ref, chips: false) }
                }
            }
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
                                await model.run(
                                    .decisionAnswer(
                                        .with {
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
                    Connector(
                        thread: q.thread, title: q.threadTitle.isEmpty ? "Thread" : q.threadTitle,
                        meta: q.state == "open" ? (q.items.count > 1 ? "\(q.items.count) questions" : Fmt.age(ts)) : Fmt.clock(ts),
                        asking: q.state == "open")
                }
                QuestionPanel(q: q, from: inThread ? "thread" : "chat")
            }
        case .finished(_, let ts, let summary, let failed, let outputs):
            if inThread, failed {
                if live?.thread?.state != "failed" { QuietLine(text: "Stopped · \(Fmt.clock(ts))") }
            } else {
                VStack(alignment: .leading, spacing: 8) {
                    if !summary.isEmpty, failed || !inThread { Markdown(text: summary) }
                    OutputChips(outputs: outputs, project: project, inThread: inThread)
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("finished")
            }
        case .output(_, _, let o):
            OutputChips(outputs: [o], project: project, inThread: inThread)
        case .relay(let id, _, let thread, let title, let text):
            RelayRow(id: id, sent: true, thread: thread, title: title, text: text, project: project)
        case .turnEnd(let id, let ts, let reason):
            switch reason {
            case "", "completed", "end_turn":
                if inThread, !nav.compact, let ms = marks.turnMs[id], ms > 0 { DoneLine(ms: ms) }
            case "interrupted": QuietLine(text: "Stopped · \(Fmt.clock(ts))")
            case "error": EmptyView()
            case "limited": QuietLine(text: "Usage limit reached · \(Fmt.clock(ts))")
            default: QuietLine(text: reason)
            }
        }
    }
}

extension FeedRowView {
    /// A thread post's meta: "step 2 of 5" while the thread works, else the clock time.
    func postMeta(_ thread: String, _ ts: Int64) -> String {
        if let t = client.threads(project).first(where: { $0.id == thread }), t.state == "working", t.planTotal > 0 {
            return "step \(t.planNow) of \(t.planTotal)"
        }
        return Fmt.clock(ts)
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
        if MarkdownBlocks.has(text) {
            MarkdownView(text: text)
        } else {
            InlineMarkdown.text(text)
                .font(Theme.F.chat)
                .lineSpacing(2)
                .foregroundStyle(Theme.text)
                .tint(Theme.text)
                .textSelection(.enabled)
                .textRenderer(TagRenderer())
                .frame(maxWidth: .infinity, alignment: .leading)
        }
    }
}

/// Your message (design system 46), in the accent with its ink words: a quoted reply above the text, and your reactions hanging off its lower edge
/// when no line sits under it.
struct YouBubble: View {
    let text: String
    var marks: MarksVm?
    var ref: MessageRef?

    private var hangs: Bool { marks.map { ref != nil && !$0.hasLine && !$0.chips.isEmpty } ?? false }

    var body: some View {
        HStack {
            Spacer(minLength: Theme.mac ? 120 : 60)
            VStack(alignment: .leading, spacing: 5) {
                if let m = marks, !m.replyMessage.isEmpty {
                    let name = m.replyAuthor == "coordinator" ? "" : m.replyName
                    Group {
                        if name.isEmpty {
                            Text(m.replyExcerpt)
                        } else {
                            Text("\(Text(name).fontWeight(.semibold)) \(Text(m.replyExcerpt))")
                        }
                    }
                    .font(.scaled(size: 16))
                    .foregroundStyle(Theme.onAccent.opacity(0.85))
                    .lineLimit(1)
                    .truncationMode(.tail)
                    .accessibilityIdentifier("quoted-reply")
                }
                Text(text)
                    .font(Theme.F.bubble)
                    .lineSpacing(2)
                    .foregroundStyle(Theme.onAccent)
                    #if os(macOS)
                        .textSelection(.enabled)
                    #endif
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 11)
            .frame(minHeight: 51)
            .background(RoundedRectangle(cornerRadius: Theme.R.bubble, style: .continuous).fill(Theme.accent))
            .messageMenu(ref, marks: marks)
            .swipeReply(ref)
            .overlay(alignment: .bottomLeading) {
                if let m = marks, let ref, !m.hasLine, !m.chips.isEmpty {
                    ReactionRow(marks: m, ref: ref, ring: Theme.bg)
                        .offset(x: 12, y: 16)
                }
            }
        }
        .padding(.bottom, hangs ? 16 : 0)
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

/// What a message or a thread made. A pull request the app knows is its chip; in its own thread the row under the
/// last message has it.
struct OutputChips: View {
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    @Environment(\.gitPlace) private var place
    let outputs: [OutputVm]
    let project: String
    var inThread = false

    var body: some View {
        let shown = inThread ? outputs.filter { place.pulls.opened($0) == nil } : outputs
        if !shown.isEmpty {
            FlowChips {
                ForEach(shown, id: \.name) { o in
                    if let p = place.pulls.named(o) {
                        PullChip(repo: p.repo, number: p.number)
                    } else {
                        Chip(title: o.name) { open(o) }
                            .accessibilityIdentifier("output-chip")
                    }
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
                CodeBlock(
                    header: "\(d.path)   \(Feed.diffStat(d.diff))",
                    lines: d.diff.split(separator: "\n", omittingEmptySubsequences: false)
                        .filter { !$0.hasPrefix("+++") && !$0.hasPrefix("---") && !$0.hasPrefix("@@") }
                        .map { l in
                            (String(l.dropFirst()), l.hasPrefix("+") ? 1 : l.hasPrefix("-") ? -1 : 0)
                        })
            }
            let text = diffs.isEmpty ? tool.text : ""
            if !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                CodeBlock(
                    header: nil,
                    lines: text.trimmingCharacters(in: .newlines)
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
                            .strikethrough(l.1 < 0, color: Theme.overlay(0.25))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 1.5)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(l.1 > 0 ? Theme.overlay(0.09) : Color.clear)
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

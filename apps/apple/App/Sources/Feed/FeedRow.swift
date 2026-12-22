import AppRules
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
    /// label: no pill of their own.
    var tagged: Set<String> = []
    /// A post right under one from the same thread, or the coordinator's under its own: its bubble has no label.
    var continued = false
    /// A thread's report in the project chat, on the iPhone and iPad: what is left of it there.
    var report = Report.none

    var body: some View {
        switch row {
        case .calls(let id, let entries):
            if inThread {
                CallsLine(
                    id: id, entries: entries, thread: String(stream.dropFirst("thread:".count)),
                    inTurn: live?.thread?.inTurn ?? false, blocked: live?.thread?.state == "needs_you")
            }
        case .item(let it):
            item(it)
        }
    }

    @ViewBuilder
    // One case per kind of feed item, each a line or two.
    // swiftlint:disable:next cyclomatic_complexity
    private func item(_ it: Item) -> some View {
        switch it {
        case .message(let id, _, let author, let authorName, let text, _, _, let outputs, let files, let artifacts, _, let threadTitle, let mk):
            if MessageActions.shared.deleting.contains(id) {
                DeletedLine(id: id, leading: author != "human")
            } else if report != .none {
                reported(it)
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
                    if !text.isEmpty {
                        said(it)
                            .messageMenu(ref, marks: mk)
                            .swipeReply(ref)
                            .hoverActions(ref, marks: mk)
                    }
                    if !mk.chips.isEmpty { ReactionRow(marks: mk, ref: ref) }
                    if mk.hasLine { MarkLine(marks: mk, ref: ref, chips: false) }
                    OutputChips(outputs: outputs, project: project, inThread: inThread)
                    FileChips(project: project, files: files)
                    ForEach(artifacts, id: \.name) { ArtifactCard(project: project, ref: $0) }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier(author == "thread" ? "thread-post" : "coordinator-message")
            }
        case .you(let id, _, let text, _, let author, let mk, let quote):
            if MessageActions.shared.deleting.contains(id) {
                DeletedLine(id: id, leading: author == "coordinator")
            } else if author == "coordinator" {
                // The coordinator's note to this thread, where it arrived (design system 67 and 73): a long one folds
                // as the brief does.
                Group {
                    if Voices.on {
                        ToldBubble(id: id, text: text, project: project)
                    } else {
                        GrayBubble {
                            CoordinatorLabel(project: project)
                        } content: {
                            BriefText(id: id, text: text, project: project, more: "note-more")
                        }
                    }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("coordinator-note")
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
                        .hoverActions(text.isEmpty ? nil : ref, marks: mk)
                    if !mk.chips.isEmpty { ReactionRow(marks: mk, ref: ref) }
                    if mk.hasLine { MarkLine(marks: mk, ref: ref, chips: false) }
                }
            }
        case .thought(let id, _, let text):
            if id != marks.openThought { ThoughtRow(text: text, ms: marks.thoughtMs[id] ?? 1000) }
        case .tool:
            EmptyView()
        case .thread(_, _, let t):
            if !inThread, !tagged.contains(t.id) { ThreadPill(thread: t) }
        case .started(let id, let ts, let by, let title, let from, let briefLabel, let brief):
            if inThread {
                ThreadStart(id: id, by: by, title: title, ts: ts, from: from, briefLabel: briefLabel, brief: brief, project: project)
            }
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
                    ThreadLabel(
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
            if !Voices.on {
                RelayRow(id: id, thread: thread, title: title, text: text, project: project)
            } else if inThread, let r = RelayNote(row) {
                SentUpLine(text: r.text, project: project)
            }
        case .artifact(_, _, let a):
            if inThread { ArtifactCard(project: project, ref: ArtifactRefVm(name: a.name, version: a.version, title: a.title, kind: a.kind)) }
        case .turnEnd(_, let ts, let reason):
            switch reason {
            case "", "completed", "end_turn": EmptyView()
            case "interrupted": QuietLine(text: "Stopped · \(Fmt.clock(ts))")
            case "error": EmptyView()
            case "limited": QuietLine(text: "Usage limit reached · \(Fmt.clock(ts))")
            default: QuietLine(text: reason)
            }
        }
    }
}

extension FeedRowView {
    /// What someone says to you: the coordinator in its own voice on the page (design system 73, iPhone and iPad),
    /// anyone else in a gray bubble that says who on top.
    @ViewBuilder
    func said(_ it: Item) -> some View {
        if case .message(let id, let ts, let author, let authorName, let text, _, _, _, _, _, let thread, let threadTitle, _) = it {
            if author == "coordinator", Voices.on {
                CoordinatorVoice(follows: continued) {
                    if marks.streaming, marks.streamingId == id {
                        StreamingText(text: text, streaming: true)
                    } else {
                        ProseText(text: text, project: project)
                    }
                }
            } else {
                GrayBubble {
                    if author == "peer" {
                        Who(name: "from \(authorName) (peer)", ts: ts)
                    } else if author == "thread", !inThread, !continued {
                        postLabel(thread, title: threadTitle, ts: ts)
                    } else if author == "coordinator", !continued {
                        CoordinatorLabel(project: project)
                    }
                } content: {
                    if author == "coordinator", marks.streaming, marks.streamingId == id {
                        StreamingText(text: text, streaming: true, hug: true)
                    } else {
                        ProseText(text: text, project: project, hug: true)
                    }
                }
            }
        }
    }

    /// A thread's report in the project chat: the words are in the thread, so what stays is its line, where no answer
    /// of the coordinator holds it, and what it made.
    @ViewBuilder
    func reported(_ it: Item) -> some View {
        if case .message(let id, let ts, _, _, _, _, _, let outputs, let files, let artifacts, let thread, let title, _) = it {
            VStack(alignment: .leading, spacing: 8) {
                if report == .lone {
                    ThreadLine(target: ThreadTarget(thread: thread, kind: .report, message: id, ts: ts), title: title)
                }
                OutputChips(outputs: outputs, project: project, inThread: inThread)
                FileChips(project: project, files: files)
                ForEach(artifacts, id: \.name) { ArtifactCard(project: project, ref: $0) }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("thread-post")
        }
    }

    /// The label on top of a thread's post: its icon, its name, and "step 2 of 5" while the thread works through a
    /// plan, else the time of the post.
    func postLabel(_ thread: String, title: String, ts: Int64) -> ThreadLabel {
        let t = client.threads(project).first { $0.id == thread }
        var meta = Fmt.clock(ts)
        if let t, t.state == "working", !t.rested, t.planTotal > 0 { meta = "step \(t.planNow) of \(t.planTotal)" }
        return ThreadLabel(
            thread: thread, title: title.isEmpty ? "Thread" : title, meta: meta, live: t?.inTurn ?? false)
    }
}

/// Who wrote a message and when, on top of its bubble: "from Sam (peer) 10:01".
struct Who: View {
    let name: String
    let ts: Int64

    var body: some View {
        HStack(spacing: 6) {
            Text(name).font(.scaled(size: Theme.mac ? 12 : 13, weight: .semibold)).foregroundStyle(Theme.text2)
            Theme.timed(Fmt.clock(ts), Theme.mac ? 11 : 12).font(.scaled(size: Theme.mac ? 11 : 12)).foregroundStyle(Theme.text3)
        }
        .frame(minHeight: 18)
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
                    .font(.small(TextScale.shared.scale == .phone ? 13 : 16))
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
            .frame(minHeight: TextScale.shared.scale == .phone ? 44 : 51)
            .background(BubbleShape.yours.fill(Theme.accent))
            .messageMenu(ref, marks: marks)
            .swipeReply(ref)
            .overlay(alignment: .bottomLeading) {
                if let m = marks, let ref, !m.hasLine, !m.chips.isEmpty {
                    ReactionRow(marks: m, ref: ref, ring: Theme.bg)
                        .offset(x: 12, y: 16)
                }
            }
            // Outside the fill, so a short message's bubble stays as narrow as its words.
            .frame(maxWidth: Voices.on ? 310 : nil, alignment: .trailing)
        }
        .padding(.bottom, hangs ? 16 : 0)
        .padding(.top, Voices.on ? 8 : 0)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("you-message")
        .hoverActions(ref, marks: marks)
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
                        Chip(title: o.name, opens: true) { open(o) }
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

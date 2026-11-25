import ClientKit
import CoreFFI
import SwiftUI

/// Chat and thread feeds: one renderer for every item kind from the core.
struct FeedView: View {
    let items: [Item]
    let stream: String
    let project: String
    var inThread = false

    var body: some View {
        let rows = Feed.rows(items)
        LazyVStack(alignment: .leading, spacing: 12) {
            ForEach(rows) { r in
                FeedRowView(row: r, stream: stream, project: project, inThread: inThread)
            }
        }
        .region("feed")
    }
}

struct FeedRowView: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let row: FeedRow
    let stream: String
    let project: String
    let inThread: Bool

    var body: some View {
        switch row {
        case .tools(_, let tools):
            ToolGroupView(tools: tools)
        case .item(let it):
            item(it)
        }
    }

    @ViewBuilder
    private func item(_ it: Item) -> some View {
        switch it {
        case .message(_, let ts, let author, let authorName, let text, _, _, let outputs):
            if author == "human" {
                YouBubble(text: text)
            } else {
                VStack(alignment: .leading, spacing: 8) {
                    Who(name: author == "peer" ? "from \(authorName) (peer)" : authorName.isEmpty ? "Coordinator" : authorName, ts: ts)
                    Markdown(text: text)
                    OutputChips(outputs: outputs, project: project)
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("coordinator-message")
            }
        case .you(_, _, let text, _):
            YouBubble(text: text)
        case .agent(_, _, let text):
            Markdown(text: text).accessibilityIdentifier("agent-text")
        case .thought:
            EmptyView()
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
            ApprovalPointer(approval: a, inThread: inThread)
        case .question(_, _, let text, let thread):
            VStack(alignment: .leading, spacing: 8) {
                Markdown(text: text)
                if !inThread, !thread.isEmpty {
                    Chip(title: "Answer") { nav.open(.thread(thread)) }
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("question")
        case .finished(_, _, let summary, let failed, let outputs):
            VStack(alignment: .leading, spacing: 8) {
                if !summary.isEmpty, failed || !inThread { Markdown(text: summary) }
                OutputChips(outputs: outputs, project: project)
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("finished")
        case .output(_, _, let o):
            OutputChips(outputs: [o], project: project)
        case .brief(_, let ts, let text, let items):
            VStack(alignment: .leading, spacing: 8) {
                Who(name: text.isEmpty ? "Daily brief" : text, ts: ts)
                ChecklistPin(steps: items)
            }
        case .turnEnd(_, _, let reason):
            if !reason.isEmpty, reason != "completed", reason != "end_turn" { QuietLine(text: reason) }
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
                        Text(thread.stateLine).font(Theme.F.cardMeta)
                            .foregroundStyle(inverted ? Color.black.opacity(0.55) : Theme.text2).lineLimit(1)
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

/// A checklist pinned in a feed: done steps dimmed with a filled mark, the current step ringed in white.
struct ChecklistPin: View {
    let steps: [StepVm]

    var body: some View {
        VStack(alignment: .leading, spacing: Theme.mac ? 8 : 10) {
            ForEach(Array(steps.enumerated()), id: \.offset) { _, s in
                let done = s.state == "done"
                let now = s.state == "now" || s.state == "doing" || s.state == "in_progress"
                HStack(spacing: 10) {
                    ZStack {
                        if done {
                            Circle().fill(Color.white)
                            Image(systemName: "checkmark").font(.system(size: Theme.mac ? 8 : 9, weight: .heavy)).foregroundStyle(.black)
                        } else {
                            Circle().strokeBorder(now ? Color.white : Theme.text3, lineWidth: 1.5)
                        }
                    }
                    .frame(width: Theme.mac ? 16 : 18, height: Theme.mac ? 16 : 18)
                    Text(s.text)
                        .font(.system(size: Theme.mac ? 13 : 15))
                        .foregroundStyle(done ? Theme.text2 : Theme.text)
                }
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: Theme.mac ? 16 : Theme.R.card, style: .continuous).fill(Theme.card))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("checklist")
    }
}

/// Folded tool calls: "Ran 3 commands" with the last command on the right; open to see each one.
struct ToolGroupView: View {
    let tools: [ToolCall]
    @State private var open = false

    var body: some View {
        if let first = tools.first {
            let last = tools.last ?? first
            let cmds = tools.filter(\.isCommand).count
            let label = tools.count == 1 ? first.displayTitle
                : cmds == tools.count ? "Ran \(tools.count) commands" : "Used \(tools.count) tools"
            let res = last.result
            let failed = res.contains("failed") || res.contains("exit")
            VStack(alignment: .leading, spacing: 8) {
                Button {
                    withAnimation(.snappy(duration: 0.2)) { open.toggle() }
                } label: {
                    HStack(spacing: 10) {
                        Text(label)
                            .font(tools.count == 1 && first.isCommand ? .system(size: Theme.mac ? 12.5 : 13, design: .monospaced) : Theme.F.tool)
                            .foregroundStyle(Theme.text)
                            .lineLimit(1)
                        Spacer(minLength: 4)
                        Text([tools.count > 1 ? String(last.displayTitle.prefix(32)) : "", res].filter { !$0.isEmpty }.joined(separator: " · "))
                            .font(.system(size: Theme.mac ? 12.5 : 13, design: .monospaced))
                            .foregroundStyle(failed ? Theme.text : Theme.text2)
                            .lineLimit(1)
                        Image(systemName: open ? "chevron.down" : "chevron.right")
                            .font(.system(size: Theme.mac ? 10 : 12, weight: .semibold))
                            .foregroundStyle(Theme.text2)
                    }
                    .padding(.horizontal, 12)
                    .padding(.vertical, 10)
                    .background(RoundedRectangle(cornerRadius: Theme.R.tool, style: .continuous).fill(Theme.card))
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("tool")
                if open {
                    ForEach(tools) { t in ToolBody(tool: t, several: tools.count > 1) }
                }
            }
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
                if ready {
                    Button(action: submit) {
                        Image(systemName: "arrow.up").font(.system(size: 15, weight: .bold))
                            .frame(width: 32, height: 32)
                            .foregroundStyle(Color.black)
                            .background(Circle().fill(Color.white))
                    }
                    .buttonStyle(.plain)
                    .padding(.bottom, 6)
                    .disabled(busy)
                    .accessibilityIdentifier("send")
                    .keyboardShortcut(.return, modifiers: .command)
                }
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

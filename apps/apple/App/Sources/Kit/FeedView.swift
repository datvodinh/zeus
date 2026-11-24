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
        .accessibilityIdentifier("feed")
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
                VStack(alignment: .leading, spacing: 6) {
                    HStack(spacing: 6) {
                        Text(author == "peer" ? "from \(authorName) (peer)" : authorName.isEmpty ? "Coordinator" : authorName)
                            .font(.subheadline.weight(.semibold))
                        Text(Fmt.clock(ts)).font(.caption).foregroundStyle(Theme.text3)
                    }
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
        case .brief(_, _, let text, let items):
            ChecklistPin(title: text.isEmpty ? "Morning brief" : text, steps: items)
        case .turnEnd(_, _, let reason):
            if !reason.isEmpty, reason != "completed", reason != "end_turn" { QuietLine(text: reason) }
        }
    }
}

struct Markdown: View {
    let text: String

    var body: some View {
        Text((try? AttributedString(markdown: text, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(text))
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct YouBubble: View {
    let text: String

    var body: some View {
        HStack {
            Spacer(minLength: 60)
            Text(text)
                .textSelection(.enabled)
                .padding(.horizontal, 14)
                .padding(.vertical, 9)
                .background(RoundedRectangle(cornerRadius: 18).fill(Theme.surface2))
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("you-message")
    }
}

struct QuietLine: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.footnote)
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity, alignment: .center)
            .accessibilityIdentifier("quiet")
    }
}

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
                        ThreadFace(thread: thread)
                            .frame(width: 84, height: 52)
                            .background(RoundedRectangle(cornerRadius: 8).fill(Theme.surface2))
                            .clipShape(RoundedRectangle(cornerRadius: 8))
                    }
                    VStack(alignment: .leading, spacing: 2) {
                        Text(thread.title).font(.subheadline.weight(.semibold)).lineLimit(1)
                        Text(thread.stateLine).font(.caption)
                            .foregroundStyle(inverted ? Color.black.opacity(0.6) : Theme.text2).lineLimit(1)
                    }
                    Spacer(minLength: 0)
                    Image(systemName: "chevron.right").font(.caption)
                }
                .padding(10)
                .foregroundStyle(inverted ? Color.black : Theme.text)
                .background(RoundedRectangle(cornerRadius: Theme.radius).fill(inverted ? Color.white : Theme.surface))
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
        Button {
            nav.open(.approval(approval.id))
        } label: {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(approval.actionText)
                        .font(approval.isMono ? .system(.subheadline, design: .monospaced) : .subheadline.weight(.semibold))
                        .lineLimit(1)
                    Text(pending && !inThread
                         ? approval.threadTitle + (approval.env == "prod" ? " · production" : "")
                         : statusWord)
                        .font(.caption)
                        .foregroundStyle(pending && !inThread ? Color.black.opacity(0.6) : Theme.text2)
                }
                Spacer(minLength: 0)
                Image(systemName: "chevron.right").font(.caption)
            }
            .padding(10)
            .foregroundStyle(pending && !inThread ? Color.black : Theme.text)
            .background(RoundedRectangle(cornerRadius: Theme.radius).fill(pending && !inThread ? Color.white : Theme.surface))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("approval-pointer")
    }

    private var statusWord: String {
        switch approval.status {
        case "pending": return "Waiting in the Inbox"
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

struct ChecklistPin: View {
    var title = ""
    let steps: [StepVm]

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            if !title.isEmpty { Text(title).font(.subheadline.weight(.semibold)) }
            ForEach(Array(steps.enumerated()), id: \.offset) { _, s in
                HStack(spacing: 8) {
                    Image(systemName: s.state == "done" ? "checkmark.circle.fill"
                          : s.state == "doing" || s.state == "in_progress" ? "circle.dotted" : "circle")
                        .foregroundStyle(s.state == "done" ? Theme.text : Theme.text2)
                    Text(s.text)
                        .font(.subheadline)
                        .foregroundStyle(s.state == "done" ? Theme.text2 : Theme.text)
                }
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("checklist")
    }
}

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
            VStack(alignment: .leading, spacing: 8) {
                Button {
                    open.toggle()
                } label: {
                    HStack(spacing: 8) {
                        Text(label)
                            .font(tools.count == 1 && first.isCommand ? .system(.footnote, design: .monospaced) : .footnote)
                            .lineLimit(1)
                        Spacer(minLength: 4)
                        if tools.count > 1 {
                            Text(String(last.displayTitle.prefix(40)))
                                .font(.system(.caption, design: .monospaced))
                                .foregroundStyle(Theme.text2)
                                .lineLimit(1)
                        }
                        if !res.isEmpty {
                            Text(res).font(.caption)
                                .foregroundStyle(res.contains("failed") || res.contains("exit") ? Theme.danger : Theme.text2)
                        }
                        Image(systemName: open ? "chevron.down" : "chevron.right").font(.caption2)
                    }
                    .padding(.horizontal, 12)
                    .frame(minHeight: 34)
                    .background(RoundedRectangle(cornerRadius: 10).fill(Theme.surface))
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
                        .font(tool.isCommand ? .system(.footnote, design: .monospaced) : .footnote)
                    Spacer()
                    Text(tool.result).font(.caption).foregroundStyle(Theme.text2)
                }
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

struct CodeBlock: View {
    let header: String?
    let lines: [(String, Int)]

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let header {
                Text(header).font(.system(.caption, design: .monospaced)).foregroundStyle(Theme.text2)
                    .padding(.horizontal, 10).padding(.vertical, 6)
            }
            ScrollView(.horizontal) {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(Array(lines.enumerated()), id: \.offset) { _, l in
                        Text(l.0.isEmpty ? " " : l.0)
                            .font(.system(.caption, design: .monospaced))
                            .foregroundStyle(l.1 < 0 ? Theme.danger : Theme.text)
                            .padding(.horizontal, 10)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(l.1 > 0 ? Color.white.opacity(0.08) : Color.clear)
                    }
                }
                .padding(.vertical, 6)
            }
        }
        .background(RoundedRectangle(cornerRadius: 10).fill(Theme.surface))
        .textSelection(.enabled)
    }
}

/// The message box at the bottom of a chat or thread.
struct Composer: View {
    @Environment(Nav.self) private var nav
    var placeholder = "Message"
    let send: (String) async -> Bool
    @State private var text = ""
    @State private var busy = false
    @FocusState private var focused: Bool

    var body: some View {
        HStack(alignment: .bottom, spacing: 8) {
            TextField(placeholder, text: $text, axis: .vertical)
                .lineLimit(1...8)
                .focused($focused)
                .padding(.horizontal, 14)
                .padding(.vertical, 10)
                .onSubmit(submit)
                #if os(macOS)
                .onKeyPress(.return, phases: .down) { press in
                    if press.modifiers.contains(.shift) { return .ignored }
                    submit()
                    return .handled
                }
                #endif
                .accessibilityIdentifier("composer")
            if !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                Button(action: submit) {
                    Image(systemName: "arrow.up").font(.body.weight(.semibold))
                        .frame(width: 30, height: 30)
                        .foregroundStyle(Color.black)
                        .background(Circle().fill(Color.white))
                }
                .buttonStyle(.plain)
                .padding(5)
                .disabled(busy)
                .accessibilityIdentifier("send")
                .keyboardShortcut(.return, modifiers: .command)
            }
        }
        .glassEffect(.regular, in: .rect(cornerRadius: 22))
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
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

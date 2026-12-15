import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One call's page: what it ran and printed, the lines it changed or read, the hosts it reached, or a thought's words.
struct CallPage: View {
    let entry: CallEntry
    let step: StepRowVm?
    let running: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            switch entry {
            case .thought(_, _, let text, _):
                Text(text)
                    .font(.scaled(size: 17))
                    .lineSpacing(3)
                    .foregroundStyle(Theme.text2)
                    .textSelection(.enabled)
                    .padding(.horizontal, 4)
            case .call(let tool):
                sections(tool)
                ForEach(tool.hosts, id: \.self) { note("Reached \($0)").accessibilityIdentifier("call-host") }
                if let why = step?.why, !why.isEmpty { note(why) }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 16)
        .padding(.top, 4)
        .padding(.bottom, 30)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("call-page")
    }

    @ViewBuilder
    private func sections(_ tool: ToolCall) -> some View {
        let fact = tool.fact
        let diffs = tool.content.filter { $0.type == "diff" }
        if !diffs.isEmpty {
            ForEach(diffs, id: \.path) { d in
                let rows = CallText.diff(d.diff)
                CallSection(title: d.path, path: true, extra: CallWords.diffStat(d.diff), mono: true) {
                    CodeRows(rows: rows.map { CodeRows.Row(gutter: $0.sign > 0 ? "+" : $0.sign < 0 ? "\u{2212}" : "", text: $0.text, sign: $0.sign) }, gutter: 14)
                        .accessibilityIdentifier("call-diff")
                }
            }
        } else if fact.kind == "read" {
            let lines = CallText.file(tool.text)
            let numbered = lines.first?.number.isEmpty == false
            CallSection(title: fact.file.isEmpty ? tool.title : fact.file, path: true, extra: CallText.count(lines.count)) {
                CodeRows(rows: lines.map { CodeRows.Row(gutter: $0.number, text: $0.text, sign: 0) }, gutter: numbered ? 40 : 0)
                    .accessibilityIdentifier("call-file")
            }
            if numbered, let first = lines.first, let last = lines.last {
                note("Lines \(first.number)\u{2013}\(last.number)")
            }
        } else {
            let label = ["execute": "Command", "search": "Search", "fetch": "Address"][fact.kind]
            let what = fact.kind == "execute" ? fact.command : fact.object
            if !what.isEmpty {
                CallSection(title: label ?? "", copy: what) {
                    CodeWell(text: what, size: 15, ink: Theme.text).accessibilityIdentifier("call-command")
                }
            }
            if label == nil, !fact.prettyInput.isEmpty {
                CallSection(title: "Input") { CodeWell(text: fact.prettyInput, size: 13, ink: Theme.text2) }
            }
            let lines = CallText.lines(tool.text)
            if !lines.isEmpty || running {
                CallSection(title: fact.kind == "search" ? "Results" : "Output", extra: CallText.count(lines.count)) {
                    CodeWell(text: lines.suffix(CodeRows.cap).joined(separator: "\n"), size: 13, ink: Theme.text2, cursor: running)
                        .accessibilityIdentifier("call-output")
                }
                if lines.count > CodeRows.cap { note("The last \(CodeRows.cap) of \(lines.count) lines") }
            }
        }
    }

    private func note(_ words: String) -> some View {
        Text(words).font(.scaled(size: 15)).foregroundStyle(Theme.text2).padding(.horizontal, 4)
    }
}

/// A titled part of a call's page: the label or the file's path, then a count, a diff's stat or Copy at the far end.
private struct CallSection<Content: View>: View {
    let title: String
    var path = false
    var extra = ""
    var mono = false
    var copy = ""
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 12) {
                Text(title)
                    .font(.scaled(size: path ? 15 : 13, weight: .semibold))
                    .foregroundStyle(path ? Theme.text : Theme.text2)
                    .lineLimit(1)
                    .truncationMode(.head)
                Spacer(minLength: 0)
                if !extra.isEmpty {
                    Text(verbatim: extra).font(mono ? Theme.mono(14) : Font.scaled(size: 13)).foregroundStyle(mono ? Theme.text2 : Theme.text3).lineLimit(1)
                }
                if !copy.isEmpty { CopyButton(text: copy) }
            }
            .frame(minHeight: 20)
            .padding(.horizontal, 4)
            content
        }
    }
}

/// Mono text on the code ground that wraps where it must: a command, an input, what a call printed. A cursor waits
/// under it while the call runs.
private struct CodeWell: View {
    let text: String
    let size: CGFloat
    let ink: Color
    var cursor = false

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if !text.isEmpty {
                Text(verbatim: text)
                    .font(Theme.mono(size))
                    .lineSpacing(size > 14 ? 4 : 3)
                    .foregroundStyle(ink)
                    .textSelection(.enabled)
                    .fixedSize(horizontal: false, vertical: true)
            }
            if cursor { CallCursor() }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.code))
    }
}

/// The block under a running call's output: it blinks until the call ends, and holds still under Reduce Motion.
private struct CallCursor: View {
    @Environment(\.accessibilityReduceMotion) private var still

    var body: some View {
        Rectangle().fill(Theme.text2).frame(width: 7, height: 14)
            .phaseAnimator(still ? [1.0] : [1.0, 0.2]) { block, glow in
                block.opacity(glow)
            } animation: { _ in
                .easeInOut(duration: 0.5)
            }
            .accessibilityHidden(true)
    }
}

/// Lines of code that keep their own breaks and scroll sideways together: a diff with its signs and tints, or a
/// file with its line numbers in a gutter.
private struct CodeRows: View {
    struct Row {
        var gutter: String
        var text: String
        var sign: Int
    }

    /// The most lines a block draws; a longer one says how many it left out.
    static let cap = 400

    let rows: [Row]
    let gutter: CGFloat

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(Array(rows.prefix(Self.cap).enumerated()), id: \.offset) { _, r in
                    HStack(alignment: .firstTextBaseline, spacing: 0) {
                        if gutter > 0 {
                            Text(verbatim: r.gutter)
                                .foregroundStyle(Theme.text3)
                                .frame(width: gutter, alignment: r.sign == 0 && gutter > 14 ? .trailing : .leading)
                                .padding(.trailing, gutter > 14 ? 12 : 0)
                        }
                        Text(verbatim: r.text.isEmpty ? " " : r.text).foregroundStyle(Theme.text)
                    }
                    .padding(.horizontal, 14)
                    .frame(minHeight: 22)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(r.sign > 0 ? Theme.diffAdded : r.sign < 0 ? Theme.diffRemoved : Color.clear)
                }
                if rows.count > Self.cap {
                    Text("The first \(Self.cap) of \(rows.count) lines").foregroundStyle(Theme.text3).padding(.horizontal, 14).frame(minHeight: 22)
                }
            }
            .font(Theme.mono(13))
            .fixedSize(horizontal: true, vertical: false)
            .padding(.vertical, 8)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.code)
        .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
        .textSelection(.enabled)
    }
}

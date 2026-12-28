import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct StepBody: View {
    let entry: CallEntry
    let step: StepRowVm?
    let live: FeedLive
    let thread: String
    /// What stands beside it in its row.
    var beside: CGFloat = 0
    static let tail = 14

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            switch entry {
            case .thought(_, _, let text, _): Text(verbatim: text).modifier(StepWords()).foregroundStyle(Theme.text2)
            case .call(let call):
                if let step, step.hasPicture { StepPicture(thread: thread, step: step) }
                StepContent(call: call, runs: live.inTurn && call.running)
                if let why = step?.why, !why.isEmpty { note(why) }
                ForEach(call.hosts, id: \.self) { note("Reached \($0)").accessibilityIdentifier("call-host") }
            }
        }
        .modifier(KeepsLines(beside: beside, cuts: true))
        .modifier(PointedWords())
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("call-page")
    }

    private func note(_ words: String) -> some View {
        Text(words).words(.small).foregroundStyle(Theme.text2).padding(.horizontal, 6)
    }
}

private struct StepWords: ViewModifier {
    func body(content: Content) -> some View {
        let size = TextScale.shared.font(Kit.pick(15, pad: 15, mac: 13))
        content
            .font(.system(size: size, weight: Kit.reading))
            .lineSpacing(Kit.pick(3, pad: 3, mac: 3.5))
            .fixedSize(horizontal: false, vertical: true)
            .modifier(Selects())
    }
}

private struct StepContent: View {
    let call: ToolCall
    let runs: Bool

    var body: some View {
        let fact = call.fact
        let diffs = call.content.filter { $0.type == "diff" }
        if !diffs.isEmpty {
            ForEach(diffs, id: \.path) { diff in
                FileBlock(path: diffs.count > 1 ? diff.path : "", lines: Self.patch(diff.diff), plain: !diff.diff.contains("@@"), most: 28)
                    .accessibilityIdentifier("call-diff")
            }
        } else {
            switch fact.kind {
            case "read": read(fact)
            case "execute": Printed(head: fact.command, sign: true, text: call.text, runs: runs)
            case "search", "fetch": Printed(head: fact.object, text: call.text, runs: runs)
            case "computer": Printed(text: call.text, runs: runs)
            default: Printed(head: fact.prettyInput, text: call.text, runs: runs)
            }
        }
    }

    private func read(_ fact: CallFact) -> some View {
        let lines = CallText.file(call.text)
        let counted = lines.first?.number.isEmpty == false
        let shown = lines.map { line in
            let n = Int32(line.number) ?? 0
            return PatchLine(kind: .same, old: n, new: n, text: line.text)
        }
        return FileBlock(path: fact.file, lines: shown, plain: !counted, most: StepBody.tail).accessibilityIdentifier("call-file")
    }

    private static func patch(_ diff: String) -> [PatchLine] {
        let lines = diff.split(separator: "\n", omittingEmptySubsequences: false).filter { !$0.hasPrefix("+++") && !$0.hasPrefix("---") }
        return Patch.lines(lines.joined(separator: "\n"))
    }
}

private struct BlockGround: ViewModifier {
    @Environment(\.ground) private var ground
    @Environment(\.onCard) private var onCard

    func body(content: Content) -> some View {
        let shape = Theme.rounded(Kit.now.radius.inner)
        content.background(onCard ? Theme.well : ground.fill, in: shape).clipShape(shape)
    }
}

private struct ShowAll: View {
    let count: Int
    let action: () -> Void

    var body: some View {
        Button("Show All \(count) Lines", action: action)
            .buttonStyle(.lightPress)
            .font(.system(size: TextScale.shared.font(Kit.pick(13, pad: 13, mac: 12)), weight: .semibold))
            .foregroundStyle(Theme.text)
            .padding(.vertical, 4)
            .accessibilityIdentifier("call-all")
    }
}

private struct FileBlock: View {
    let path: String
    let lines: [PatchLine]
    let plain: Bool
    let most: Int
    @State private var all = false

    var body: some View {
        let cut = !all && lines.count > most + 2
        VStack(alignment: .leading, spacing: 0) {
            if !path.isEmpty {
                Text(path).words(.small, .semibold).foregroundStyle(Theme.text2).lineLimit(1).truncationMode(.head)
                    .padding(EdgeInsets(top: 1, leading: 14, bottom: 5, trailing: 14))
            }
            CodeLines(lines: cut ? Array(lines.prefix(most)) : lines, plain: plain)
            if cut { ShowAll(count: lines.count) { all = true }.padding(EdgeInsets(top: 2, leading: 14, bottom: 0, trailing: 14)) }
        }
        .padding(.vertical, 8)
        .frame(maxWidth: .infinity, alignment: .leading)
        .modifier(BlockGround())
        .accessibilityElement(children: .contain)
    }
}

private struct Printed: View {
    var head = ""
    var sign = false
    let text: String
    let runs: Bool
    @State private var all = false

    var body: some View {
        let lines = CallText.lines(text)
        let cut = !all && lines.count > StepBody.tail + 2
        if !head.isEmpty || !lines.isEmpty {
            VStack(alignment: .leading, spacing: 6) {
                if !head.isEmpty {
                    words(sign ? Text("\(Text(verbatim: "$ ").foregroundStyle(Theme.text3))\(Text(verbatim: head))") : Text(verbatim: head))
                        .foregroundStyle(Theme.text)
                        .padding(.trailing, 28)
                        .overlay(alignment: .topTrailing) {
                            CopyIcon(text: head).offset(x: Kit.pick(9, pad: 9, mac: 8), y: Kit.pick(-6, pad: -6, mac: -4))
                        }
                        .accessibilityIdentifier("call-command")
                }
                if !lines.isEmpty {
                    VStack(alignment: .leading, spacing: 0) {
                        if cut { ShowAll(count: lines.count) { all = true } }
                        ForEach(chunks(cut ? Array(lines.suffix(StepBody.tail)) : lines), id: \.offset) { words(Text(verbatim: $0.text)) }
                    }
                    .foregroundStyle(Theme.text2)
                    .accessibilityElement(children: .contain)
                    .accessibilityIdentifier("call-output")
                }
            }
            .padding(.horizontal, Kit.pick(15, pad: 15, mac: 14))
            .padding(.vertical, Kit.pick(11, pad: 10, mac: 8))
            .frame(maxWidth: .infinity, alignment: .leading)
            .modifier(BlockGround())
        }
    }

    private func words(_ text: Text) -> some View {
        let size = TextScale.shared.font(Kit.pick(13, pad: 13, mac: 12))
        let leading = max(0, (CGFloat(Kit.pick(20, pad: 20, mac: 18)) * TextScale.shared.factor).rounded() - size * 1.32)
        return
            text
            .font(Theme.code(size))
            .tracking(size * -0.02)
            .lineSpacing(leading)
            .padding(.vertical, leading / 2)
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: .leading)
            .modifier(Selects())
    }

    private func chunks(_ lines: [String]) -> [(offset: Int, text: String)] {
        stride(from: 0, to: lines.count, by: 200).map { at in
            (at, lines[at..<min(at + 200, lines.count)].joined(separator: "\n"))
        }
    }
}

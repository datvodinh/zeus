import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One call in a group's list: its glyph on the rail, what it did over what it acted on, and its result. The running
/// one has the dots and a clock; a failed one a red x.
struct CallRow: View {
    let entry: CallEntry
    let step: StepRowVm?
    let live: CallLive
    let now: Int64
    let on: Bool
    let last: Bool
    let action: () -> Void

    var body: some View {
        let tool = entry.call
        let running = live.inTurn && tool?.running == true
        let failed = !running && (tool?.fact.failed == true || step?.status == "failed")
        let title = Self.title(entry, step, running: running)
        let computer = step?.kind == "computer" || tool?.fact.kind == "computer"
        Button(action: action) {
            HStack(alignment: .top, spacing: 12) {
                glyph(tool, running: running, failed: failed)
                    .frame(width: 28, height: 24)
                VStack(alignment: .leading, spacing: 1) {
                    Text(title)
                        .font(.scaled(size: 17))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    sub(tool, title)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                meta(tool, running: running, failed: failed)
                Image(systemName: "chevron.right")
                    .font(.scaled(size: 11, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .frame(height: 24)
                    .accessibilityHidden(true)
            }
            .padding(10)
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(on ? Theme.overlay(0.09) : Color.clear))
            .background(alignment: .topLeading) {
                if !last {
                    RoundedRectangle(cornerRadius: 1).fill(Theme.text4)
                        .frame(width: 2)
                        .padding(.top, 40)
                        .padding(.bottom, -6)
                        .padding(.leading, 23)
                        .accessibilityHidden(true)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .padding(.horizontal, -10)
        .accessibilityElement(children: .combine)
        .accessibilityLabel(failed ? "\(title), failed" : title)
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier(computer ? "step-computer" : "call-row")
    }

    /// A row's words: a thought's time, a computer step's own label, else the call's title, each in the right tense.
    static func title(_ entry: CallEntry, _ step: StepRowVm?, running: Bool) -> String {
        switch entry {
        case .thought(_, _, _, let ms): return "Thought for \(CallWords.span(ms ?? 1000))"
        case .call(let tool):
            if let step, step.kind == "computer" { return CallWords.tense(step.label, now: running) }
            return CallWords.title(tool.fact, now: running)
        }
    }

    @ViewBuilder
    private func glyph(_ tool: ToolCall?, running: Bool, failed: Bool) -> some View {
        if running, !live.blocked {
            Dots(size: 4)
        } else if failed {
            Image(systemName: "xmark").font(.scaled(size: 16, weight: .semibold)).foregroundStyle(Theme.danger).accessibilityHidden(true)
        } else {
            Image(systemName: tool.map(Act.symbol) ?? "bubble.left")
                .font(.scaled(size: 17))
                .foregroundStyle(Theme.text2)
                .accessibilityHidden(true)
        }
    }

    /// Under the title: the command, path or pattern in mono, or a thought's first words.
    @ViewBuilder
    private func sub(_ tool: ToolCall?, _ title: String) -> some View {
        if let tool {
            let what = tool.fact.object
            if !what.isEmpty, what != title {
                Text(what).font(Theme.mono(13.5)).foregroundStyle(Theme.text3).lineLimit(1).truncationMode(.middle)
            }
        } else if case .thought(_, _, let text, _) = entry, !text.isEmpty {
            Text(text).font(.scaled(size: 15)).foregroundStyle(Theme.text3).lineLimit(1)
        }
    }

    @ViewBuilder
    private func meta(_ tool: ToolCall?, running: Bool, failed: Bool) -> some View {
        if let tool {
            if running {
                Text(verbatim: CallWords.clock(now - tool.tsMs)).font(Theme.mono(14)).foregroundStyle(Theme.text3).frame(height: 24)
            } else {
                let result = CallWords.result(tool.fact)
                let words = result.isEmpty && failed ? "failed" : result
                if !words.isEmpty {
                    Text(verbatim: words)
                        .font(words.hasPrefix("+") ? Theme.mono(14) : Font.scaled(size: 15))
                        .foregroundStyle(failed ? Theme.danger : Theme.text3)
                        .lineLimit(1)
                        .frame(height: 24)
                }
            }
        }
    }
}

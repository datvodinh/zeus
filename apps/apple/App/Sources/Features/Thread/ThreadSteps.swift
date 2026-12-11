import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// iPhone, iPad and Mac: a thread's tool calls as step rows (design system 24). The rows come from the core's steps
/// list, each with the call it came with; a group whose calls made no step yet (an older thread, a call still running)
/// keeps the call's own row.
struct StepRows: View {
    @Environment(Client.self) private var client
    let tools: [ToolCall]
    var thread = ""
    var steps: [StepRowVm] = []

    var body: some View {
        VStack(spacing: 0) {
            if steps.isEmpty {
                ForEach(tools) { StepRow(tool: $0) }
            } else {
                ForEach(steps, id: \.index) { s in
                    ThreadStepRow(step: s, tool: tools.first { $0.id == s.call })
                }
                ForEach(tools.filter { t in t.running && !steps.contains { $0.call == t.id } }) { StepRow(tool: $0) }
            }
        }
        .task(id: steps.last?.index) {
            guard !thread.isEmpty, !steps.isEmpty else { return }
            await StepPaging.shared.page(client, thread, first: false)
        }
    }
}

/// One step from the steps list: the time in mono, its glyph, the label; a failed step's × in red. A computer step
/// shows the screen as it was (Look back); a tool step opens what its call showed, as the call's row does.
struct ThreadStepRow: View {
    let step: StepRowVm
    let tool: ToolCall?
    @State private var open = false
    @Environment(\.lookBack) private var lookBack
    @Environment(\.lookingAt) private var lookingAt

    var body: some View {
        let failed = step.status == "failed"
        let picked = lookingAt == step.index || open
        VStack(alignment: .leading, spacing: 0) {
            Button {
                if step.kind == "computer" {
                    lookBack?(step)
                } else if tool != nil {
                    withAnimation(.spring(duration: 0.3)) { open.toggle() }
                }
            } label: {
                HStack(spacing: 8) {
                    Text(verbatim: StepTime.of(step.atMs))
                        .font(Theme.mono(15))
                        .foregroundStyle(Theme.text3)
                        .frame(width: 52, alignment: .leading)
                    Image(systemName: failed ? "xmark" : step.kind == "computer" ? "cursorarrow" : tool.map(Act.symbol) ?? "terminal")
                        .font(.scaled(size: 16))
                        .foregroundStyle(failed ? Theme.danger : Theme.text2)
                        .frame(width: 22)
                    Text(step.label)
                        .font(.scaled(size: 19))
                        .foregroundStyle(picked ? Theme.text : Theme.text2)
                        .lineLimit(1)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
                .padding(.horizontal, 10)
                .frame(height: 44)
                .background(
                    RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(picked ? Theme.bg3 : Color.clear)
                )
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(failed ? "\(step.label), failed" : step.label)
            if open, let tool {
                ToolBody(tool: tool, several: false)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 8)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(step.kind == "computer" ? "step-computer" : "step-row")
    }
}

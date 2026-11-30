import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Consecutive tool calls: a summary header that opens to one row per call. The group with a running call is open.
struct ToolGroup: View {
    let tools: [ToolCall]
    @State private var choice: Bool?
    @State private var lingering = false

    var body: some View {
        let running = tools.contains(where: \.running)
        let open = choice ?? (running || lingering)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                withAnimation(.spring(duration: 0.3)) { choice = !open }
            } label: {
                HStack(spacing: 10) {
                    Text(Act.summary(tools))
                        .font(.scaled(size: Theme.mac ? 13 : 15))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    Spacer(minLength: 4)
                    Image(systemName: open ? "chevron.down" : "chevron.right")
                        .font(.scaled(size: Theme.mac ? 10 : 11, weight: .semibold))
                        .foregroundStyle(Theme.text3)
                }
                .padding(.horizontal, Theme.mac ? 10 : 14)
                .frame(height: Theme.mac ? 32 : 46)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("tool")
            if open {
                ForEach(tools) { t in
                    Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, Theme.mac ? 34 : 40)
                    ToolRow(tool: t)
                }
            }
        }
        .background(
            RoundedRectangle(cornerRadius: Theme.mac ? 12 : 18, style: .continuous)
                .fill(Theme.mac ? Color.white.opacity(0.06) : Theme.bg2)
        )
        .onChange(of: running) { _, now in
            guard !now, choice == nil else { return }
            lingering = true
            Task {
                try? await Task.sleep(for: .milliseconds(600))
                withAnimation(.spring(duration: 0.3)) { lingering = false }
            }
        }
    }
}

/// iPhone: a thread's tool calls as step rows (design system 24), one per call.
struct StepRows: View {
    let tools: [ToolCall]

    var body: some View {
        VStack(spacing: 0) {
            ForEach(tools) { StepRow(tool: $0) }
        }
    }
}

/// One step: the time in mono, the call's glyph, what it did; the running one in text color with the pulse dot. A tap
/// opens what the call showed under it.
struct StepRow: View {
    let tool: ToolCall
    @State private var open = false
    @Environment(\.toolsBlocked) private var blocked

    var body: some View {
        let moving = tool.running && !blocked
        let failed = tool.status == "failed" || (tool.isCommand && tool.exitCode != 0 && !tool.running)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                if !tool.running { withAnimation(.spring(duration: 0.3)) { open.toggle() } }
            } label: {
                HStack(spacing: 8) {
                    Text(verbatim: Date(timeIntervalSince1970: Double(tool.tsMs) / 1000).formatted(.dateTime.hour(.twoDigits(amPM: .omitted)).minute(.twoDigits)))
                        .font(Theme.mono(15))
                        .foregroundStyle(moving ? Theme.text : Theme.text3)
                        .frame(width: 52, alignment: .leading)
                    Group {
                        if moving {
                            MarkGlyph(mark: .running)
                        } else if tool.running {
                            Circle().fill(Theme.text4).frame(width: 7, height: 7)
                        } else {
                            Image(systemName: failed ? "xmark" : Act.symbol(tool))
                                .font(.scaled(size: 16))
                                .foregroundStyle(failed ? Theme.danger : Theme.text2)
                        }
                    }
                    .frame(width: 22)
                    Text(Act.step(tool))
                        .font(.scaled(size: 19, weight: moving ? .semibold : .regular))
                        .foregroundStyle(moving || open ? Theme.text : Theme.text2)
                        .lineLimit(1)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
                .padding(.horizontal, 10)
                .frame(height: 44)
                .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(open ? Theme.bg3 : Color.clear))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            if open {
                ToolBody(tool: tool, several: false)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 8)
            }
        }
        .animation(.easeOut(duration: 0.25), value: tool.running)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("step-row")
    }
}

extension EnvironmentValues {
    /// The thread waits on you: a call still in flight is held, not running.
    @Entry var toolsBlocked = false
}

/// One tool call: glyph, verb, object, result. A running command shows its last lines in a fixed peek.
struct ToolRow: View {
    let tool: ToolCall
    var standalone = false
    @State private var open = false
    @Environment(\.toolsBlocked) private var blocked

    var body: some View {
        let held = tool.running && blocked
        let moving = tool.running && !blocked
        let v = Act.verb(tool.category, tool.native)
        let failed = tool.status == "failed" || (tool.isCommand && tool.exitCode != 0 && !tool.running)
        let result = resultText(failed: failed)
        VStack(alignment: .leading, spacing: 0) {
            Button {
                if !tool.running { withAnimation(.spring(duration: 0.3)) { open.toggle() } }
            } label: {
                HStack(spacing: 8) {
                    ZStack {
                        if held {
                            Circle().fill(Theme.text4).frame(width: 7, height: 7)
                        } else if moving {
                            Spinner(size: Theme.mac ? 10 : 12)
                        } else {
                            Image(systemName: failed ? "xmark" : "checkmark")
                                .font(.scaled(size: Theme.mac ? 9 : 10, weight: .bold))
                                .foregroundStyle(failed ? Theme.danger : Theme.text3)
                                .contentTransition(.symbolEffect(.replace))
                        }
                    }
                    .frame(width: 16)
                    Text(held ? "Waiting" : tool.running ? v.present : v.past)
                        .font(.scaled(size: Theme.mac ? 12.5 : 14))
                        .shimmer(moving)
                    Text(object)
                        .font(.scaled(size: Theme.mac ? 12 : 13, design: .monospaced))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                        .truncationMode(.middle)
                    Spacer(minLength: 6)
                    if held {
                        EmptyView()
                    } else if moving {
                        TimelineView(.periodic(from: .now, by: 1)) { tl in
                            Text(Act.elapsed(Int64(tl.date.timeIntervalSince1970 * 1000) - tool.tsMs))
                                .font(.scaled(size: Theme.mac ? 12 : 13).monospacedDigit())
                                .foregroundStyle(Theme.text3)
                        }
                    } else if !result.isEmpty {
                        Text(result)
                            .font(.scaled(size: Theme.mac ? 12 : 13))
                            .foregroundStyle(failed && result.contains("fail") ? Theme.danger : Theme.text3)
                            .lineLimit(1)
                    }
                }
                .padding(.horizontal, Theme.mac ? 10 : 14)
                .frame(height: Theme.mac ? 28 : 42)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            if moving, tool.isCommand {
                OutputPeek(text: tool.text)
                    .padding(.leading, Theme.mac ? 34 : 38)
                    .padding(.trailing, 14)
                    .padding(.bottom, 8)
                    .transition(.opacity)
            }
            if open {
                ToolBody(tool: tool, several: false)
                    .padding(.horizontal, Theme.mac ? 8 : 10)
                    .padding(.bottom, 10)
            }
        }
        .animation(.easeOut(duration: 0.25), value: tool.running)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("tool-row")
    }

    private var object: String { Act.object(tool) }

    private func resultText(failed: Bool) -> String {
        let r = tool.result
        if r == "Running" { return "" }
        if failed, r.isEmpty { return "failed" }
        return r
    }
}

/// The last lines of a running command in a fixed window: older lines fade out at the top, the newest is brighter.
struct OutputPeek: View {
    let text: String

    var body: some View {
        let lines = text.trimmingCharacters(in: .whitespacesAndNewlines)
            .split(separator: "\n", omittingEmptySubsequences: false).suffix(3).map(String.init)
        VStack(alignment: .leading, spacing: 1) {
            Spacer(minLength: 0)
            ForEach(Array(lines.enumerated()), id: \.offset) { i, l in
                Text(l.isEmpty ? " " : l)
                    .font(.scaled(size: Theme.mac ? 11.5 : 12, design: .monospaced))
                    .foregroundStyle(i == lines.count - 1 ? Theme.text2 : Theme.text3)
                    .lineLimit(1)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottomLeading)
        .frame(height: Theme.mac ? 38 : 44)
        .clipped()
        .mask(
            LinearGradient(
                stops: [.init(color: .clear, location: 0), .init(color: .black, location: 0.45)],
                startPoint: .top, endPoint: .bottom)
        )
        .accessibilityIdentifier("output-peek")
    }
}

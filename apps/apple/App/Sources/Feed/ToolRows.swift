import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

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
                                .accessibilityLabel(failed ? "Failed" : "")
                                .accessibilityHidden(!failed)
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

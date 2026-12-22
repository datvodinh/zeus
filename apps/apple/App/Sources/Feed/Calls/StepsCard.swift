import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A group of steps unfolded under its line on the iPhone and iPad (design system 66): one card of rows, steps of
/// one kind in a row merged ("Read 5 files"). A tap on a row opens it in place, one at a time.
struct StepsCard: View {
    @Environment(Client.self) private var client
    let entries: [CallEntry]
    let thread: String
    let inTurn: Bool
    let blocked: Bool
    let focus: CallsFocus

    var body: some View {
        let steps = Dictionary(
            client.steps(thread).rows.filter { !$0.call.isEmpty }.map { ($0.call, $0) }, uniquingKeysWith: { _, last in last })
        let calls = entries.compactMap(\.call)
        let inputs = calls.map { c -> StepRows.Input in
            let step = steps[c.id]
            return StepRows.Input(id: c.id, fact: c.fact, computerLabel: step?.kind == "computer" ? step?.label ?? "" : "")
        }
        let rows = StepRows.merge(inputs, inTurn: inTurn)
        let byId = Dictionary(calls.map { ($0.id, $0) }, uniquingKeysWith: { first, _ in first })
        let running = inTurn && calls.contains { $0.running }
        TimelineView(.periodic(from: .now, by: running ? 1 : 30)) { tl in
            let now = Int64(tl.date.timeIntervalSince1970 * 1000)
            VStack(spacing: 0) {
                if rows.isEmpty { thoughts }
                ForEach(Array(rows.enumerated()), id: \.offset) { _, row in
                    StepRowView(
                        row: row, calls: byId, steps: steps, thread: thread, now: now, live: CallLive(inTurn: inTurn, blocked: blocked),
                        focus: focus)
                }
            }
            .padding(.vertical, 4)
        }
        .frame(maxWidth: .infinity)
        .background(RoundedRectangle(cornerRadius: 21, style: .continuous).fill(Theme.bg2))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("steps-card")
    }

    /// A group of thoughts and no calls: each thought's words.
    private var thoughts: some View {
        ForEach(entries) { e in
            if case .thought(_, _, let text, _) = e, !text.isEmpty {
                Text(text)
                    .font(.scaled(size: 16, weight: .medium))
                    .foregroundStyle(Theme.text2)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 10)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
    }
}

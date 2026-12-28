import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct StepRow: View {
    @Environment(OpenSteps.self) private var opened
    let entry: CallEntry
    let step: StepRowVm?
    let live: FeedLive
    let thread: String
    var inset: CGFloat = 0

    var body: some View {
        let call = entry.call
        let runs = live.inTurn && call?.running == true
        let side: CGFloat = call == nil ? 18 : 12
        VStack(spacing: 0) {
            FoldButton(open: opened.binding(entry.id)) {
                StepHead(
                    words: call.map { CallWords.title($0.fact, now: runs) } ?? "Thought", runs: runs, moves: runs && !live.blocked,
                    failed: call?.fact.failed == true
                ) {
                    aside(runs: runs)
                }
            }
            .buttonStyle(.lightRow)
            .accessibilityIdentifier("call-row")
            Unfold(open: opened.has(entry.id)) {
                StepBody(entry: entry, step: step, live: live, thread: thread, beside: inset + 2 * side)
                    .padding(.horizontal, side)
                    .padding(.top, 2)
                    .padding(.bottom, entry.call == nil ? 14 : 10)
            }
        }
    }

    @ViewBuilder private func aside(runs: Bool) -> some View {
        if runs, !live.blocked {
            TimelineView(.periodic(from: .now, by: 1)) { time in
                Text(CallWords.clock(Int64(time.date.timeIntervalSince1970 * 1000) - entry.tsMs))
            }
            .foregroundStyle(Theme.text3)
        } else {
            let bad = entry.call.map { CallWords.failure($0.fact) } ?? ""
            Text(bad.isEmpty ? done : bad).foregroundStyle(bad.isEmpty ? Theme.text3 : Theme.danger)
        }
    }

    private var done: String {
        switch entry {
        case .call(let call):
            let changed = CallWords.changed(call.fact.diff)
            if !changed.isEmpty { return changed }
            let ms = step.map { $0.atMs - call.tsMs } ?? 0
            return ms > 0 ? Fmt.took(ms) : ""
        case .thought(_, _, _, let ms): return Fmt.took(ms ?? 1000)
        }
    }
}

struct StepRun: View {
    @Environment(OpenSteps.self) private var opened
    let id: String
    let entries: [CallEntry]
    let steps: [String: StepRowVm]
    let live: FeedLive
    let thread: String

    var body: some View {
        let facts = entries.compactMap { $0.call?.fact }
        let inset: CGFloat = Kit.pick(30, pad: 14, mac: 14)
        VStack(spacing: 0) {
            FoldButton(open: opened.binding(id)) {
                StepHead(words: CallWords.summary(facts)) {
                    Text(CallWords.changed(facts.map(\.diff).joined(separator: "\n"))).foregroundStyle(Theme.text3)
                }
            }
            .buttonStyle(.lightRow)
            .accessibilityIdentifier("call-group")
            Unfold(open: opened.has(id)) {
                VStack(spacing: 0) {
                    ForEach(entries) { StepRow(entry: $0, step: steps[$0.id], live: live, thread: thread, inset: inset) }
                }
                .padding(.leading, inset)
            }
        }
        .onAppear { if entries.contains(where: { opened.has($0.id) }) { opened.set(id, true) } }
    }
}

private struct StepHead<Aside: View>: View {
    let words: String
    var runs = false
    var moves = false
    var failed = false
    @ViewBuilder let aside: Aside

    var body: some View {
        HStack(spacing: Kit.wide ? 14 : 12) {
            if !Kit.wide { StepMark(runs: moves, failed: failed).frame(width: 18) }
            Text(words)
                .foregroundStyle(runs ? Theme.text : Theme.text2)
                .frame(maxWidth: .infinity, alignment: .leading)
            aside.monospacedDigit().layoutPriority(1)
        }
        .font(.system(size: TextScale.shared.font(Kit.pick(15, pad: 15, mac: 13)), weight: .medium))
        .lineLimit(1)
        .padding(.horizontal, Kit.pick(18, pad: 16, mac: 14))
        .frame(minHeight: Kit.pick(40, pad: 38, mac: 28))
    }
}

private struct StepMark: View {
    let runs: Bool
    let failed: Bool

    var body: some View {
        ZStack {
            if runs {
                Circle().fill(Theme.text).frame(width: 7, height: 7).transition(.scale.combined(with: .opacity))
            } else {
                Image(systemName: failed ? "xmark" : "checkmark")
                    .font(.drawn(13, failed ? .bold : .semibold))
                    .foregroundStyle(failed ? Theme.danger : Theme.text3)
                    .transition(.scale(scale: 0.4).combined(with: .opacity))
            }
        }
        .animation(.snap, value: runs)
        .accessibilityHidden(true)
    }
}

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct StepRow: View {
    let entry: CallEntry
    let step: StepRowVm?
    let live: FeedLive
    let thread: String
    @State private var open = false

    var body: some View {
        let call = entry.call
        let runs = live.inTurn && call?.running == true
        VStack(spacing: 0) {
            FoldButton(open: $open) {
                HStack(spacing: 14) {
                    Text(call.map { CallWords.title($0.fact, now: runs) } ?? "Thought")
                        .foregroundStyle(runs ? Theme.text : Theme.text2)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    aside(runs: runs)
                        .monospacedDigit()
                        .layoutPriority(1)
                }
                .font(.system(size: size, weight: .medium))
                .lineLimit(1)
                .padding(.horizontal, Kit.pick(18, pad: 16, mac: 14))
                .frame(minHeight: Kit.pick(40, pad: 38, mac: 28))
            }
            .buttonStyle(.row)
            .accessibilityIdentifier("call-row")
            Unfold(open: open) {
                StepBody(entry: entry, step: step, live: live, thread: thread)
                    .padding(.horizontal, entry.call == nil ? 18 : 12)
                    .padding(.top, 2)
                    .padding(.bottom, entry.call == nil ? 14 : 10)
            }
        }
    }

    private var size: CGFloat { TextScale.shared.font(Kit.pick(15, pad: 15, mac: 13)) }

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

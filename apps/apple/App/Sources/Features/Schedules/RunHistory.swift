import AppRules
import DesignSystem
import SwiftUI

struct RunHistory: View {
    @Environment(\.ground) private var ground
    let runs: [ScheduleRun]
    private static let shown = 14

    var body: some View {
        let ended = runs.filter { !$0.isLive }
        if let last = ended.first {
            let bars = Array(ended.prefix(Self.shown).reversed())
            VStack(spacing: 10) {
                chart(bars, last)
                HStack(spacing: 12) {
                    Text(Fmt.count(bars.count, "run"))
                    Spacer(minLength: 0)
                    Text("\(Fmt.dayTime(last.at)), \(last.result.lowercased())").lineLimit(1)
                }
                .words(.small)
                .monospacedDigit()
                .foregroundStyle(Theme.text3)
            }
            .padding(.horizontal, Kit.pick(18, pad: 16, mac: 14))
            .padding(.top, Kit.pick(20, pad: 16, mac: 14))
            .padding(.bottom, Kit.pick(18, pad: 14, mac: 12))
            .card()
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("run-history")
        }
    }

    private func chart(_ bars: [ScheduleRun], _ last: ScheduleRun) -> some View {
        let high: CGFloat = Kit.pick(104, pad: 92, mac: 76)
        let longest = max(1, bars.map(\.lasted).max() ?? 1)
        return HStack(alignment: .bottom, spacing: 0) {
            ForEach(Array(bars.enumerated()), id: \.element.id) { i, run in
                if i > 0 { Spacer(minLength: Kit.pick(6, pad: 6, mac: 5)) }
                Theme.rounded(Kit.pick(6, pad: 5, mac: 3))
                    .fill(run.isBad ? Theme.danger : run.id == last.id ? Theme.text : ground == .pane ? Theme.fill : Theme.bg4)
                    .frame(maxWidth: 24)
                    .frame(height: max(high * 0.12, high * CGFloat(run.lasted) / CGFloat(longest)))
            }
        }
        .frame(height: high, alignment: .bottom)
        .padding(.horizontal, 2)
        .accessibilityHidden(true)
    }
}

import AppRules
import DesignSystem
import SwiftUI

struct QuietLine: View {
    private let words: String
    private let action: (() -> Void)?

    init(_ words: String, action: (() -> Void)? = nil) {
        self.words = words
        self.action = action
    }

    var body: some View {
        if let action {
            Button(action: action) { line(.semibold).contentShape(Rectangle()) }
                .buttonStyle(.lightPress)
                .frame(maxWidth: .infinity)
        } else {
            line(.medium).frame(maxWidth: .infinity)
        }
    }

    private func line(_ weight: Font.Weight) -> some View {
        Text(verbatim: words)
            .words(.small, weight)
            .foregroundStyle(Theme.text3)
            .multilineTextAlignment(.center)
            .balanced()
            .modifier(StandsStill(cuts: true))
            .padding(.horizontal, 12)
            .padding(.vertical, 2)
    }
}

struct TimeLine: View {
    let at: Int64
    let first: Bool

    var body: some View {
        Text(Fmt.dayTime(at))
            .words(.small)
            .monospacedDigit()
            .foregroundStyle(Theme.text3)
            .padding(.top, first ? 6 : Kit.pick(30, pad: 24, mac: 24))
            .padding(.bottom, 2)
            .frame(maxWidth: .infinity)
            .accessibilityIdentifier("time-mark")
    }
}

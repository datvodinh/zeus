import DesignSystem
import SwiftUI

/// The one command (with its code) that pairs a computer, for Mac, Linux or Windows.
struct PairCommand: View {
    @Bindable var pair: PairCode
    @Environment(\.groupFill) private var fill

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Picker("System", selection: $pair.system) {
                ForEach(PairCode.System.allCases, id: \.self) { Text($0.rawValue) }
            }
            .formSegments()
            .accessibilityIdentifier("pair-os")
            Text(words)
                .font(Theme.mono(15))
                .lineSpacing(CGFloat(7).grown)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityIdentifier("command")
                .padding(.horizontal, 18)
                .padding(.vertical, 16)
                .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(fill ?? Theme.group))
        }
        .region("pair-command")
    }

    /// The command in text2 with its pairing code in semibold white.
    private var words: AttributedString {
        var a = AttributedString(pair.command)
        a.foregroundColor = Theme.text2
        if !pair.code.isEmpty, let r = a.range(of: pair.code) {
            a[r].foregroundColor = Theme.text
            a[r].font = Theme.mono(15, .semibold)
        }
        return a
    }
}

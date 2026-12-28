import DesignSystem
import SwiftUI

struct BigCode: View {
    let code: String
    var roomy = false
    /// Where it is all that a page is about.
    var big = false
    var id = "fingerprint"

    var body: some View {
        let size = big ? TextScale.shared.font(Kit.pick(34, pad: 34, mac: 30)) : Role.title.size
        Text(verbatim: code)
            .font(Theme.code(size))
            .tracking(big ? size * 0.06 : 0.4)
            .foregroundStyle(Theme.text)
            .lineLimit(1)
            .minimumScaleFactor(0.6)
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, minHeight: big ? size * 1.25 : Role.title.line)
            .padding(.horizontal, 10)
            .padding(.vertical, roomy ? Kit.pick(26, pad: 18, mac: 18) : big ? Kit.pick(18, pad: 18, mac: 15) : 18)
            .background(Theme.well, in: Theme.rounded(Kit.now.radius.card))
            .accessibilityIdentifier(id)
    }
}

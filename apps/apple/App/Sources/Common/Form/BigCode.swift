import DesignSystem
import SwiftUI

struct BigCode: View {
    let code: String
    var roomy = false
    var id = "fingerprint"

    var body: some View {
        Text(verbatim: code)
            .font(Theme.code(Role.title.size))
            .tracking(0.4)
            .foregroundStyle(Theme.text)
            .lineLimit(1)
            .minimumScaleFactor(0.6)
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, minHeight: Role.title.line)
            .padding(.horizontal, 10)
            .padding(.vertical, roomy ? Kit.pick(26, pad: 18, mac: 18) : 18)
            .background(Theme.well, in: Theme.rounded(Kit.now.radius.card))
            .accessibilityIdentifier(id)
    }
}

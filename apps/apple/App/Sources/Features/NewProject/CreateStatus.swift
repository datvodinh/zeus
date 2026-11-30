import DesignSystem
import SwiftUI

/// The line over Create, always there: what went wrong, when something did.
struct CreateStatus: View {
    let failed: Bool

    var body: some View {
        HStack(spacing: 8) {
            if failed {
                MarkGlyph(mark: .failed)
                Text("Couldn\u{2019}t create the project").lineLimit(1)
            }
        }
        .font(.scaled(size: 16))
        .foregroundStyle(Theme.text2)
        .frame(maxWidth: .infinity)
        .frame(height: CGFloat(22).grown)
        .accessibilityElement(children: .combine)
        .accessibilityHidden(!failed)
        .accessibilityIdentifier("create-failed")
    }
}

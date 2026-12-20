import DesignSystem
import SwiftUI

/// The line over Create, always there: what went wrong, when something did.
struct CreateStatus: View {
    /// Why Create failed, in words; empty when it did not.
    let failed: String

    var body: some View {
        HStack(spacing: 8) {
            if !failed.isEmpty {
                MarkGlyph(mark: .failed)
                Text(failed).lineLimit(1)
            }
        }
        .font(.scaled(size: 16))
        .foregroundStyle(Theme.text2)
        .frame(maxWidth: .infinity, alignment: DeskLook.pointer ? .leading : .center)
        .frame(height: CGFloat(22).grown)
        .accessibilityElement(children: .combine)
        .accessibilityHidden(failed.isEmpty)
        .accessibilityIdentifier("create-failed")
    }
}

import DesignSystem
import SwiftUI

/// The reserved line over the pinned buttons: waiting (or the words given), or what went wrong.
struct PairStatus: View {
    var waiting = false
    var error = ""
    var text: String?

    var body: some View {
        HStack(spacing: 8) {
            if !error.isEmpty {
                MarkGlyph(mark: .failed)
                Text(error).lineLimit(1).truncationMode(.tail)
            } else if waiting {
                PulseDot()
                Text(text ?? "Waiting for your computer").lineLimit(1)
            }
        }
        .font(.scaled(size: 16))
        .foregroundStyle(Theme.text2)
        .frame(maxWidth: .infinity, alignment: DeskLook.pointer ? .leading : .center)
        .frame(height: CGFloat(22).grown)
        .accessibilityElement(children: .combine)
        .accessibilityHidden(error.isEmpty && !waiting)
        .accessibilityIdentifier(error.isEmpty ? "pair-waiting" : "pair-error")
    }
}

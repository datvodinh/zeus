import DesignSystem
import SwiftUI

/// A message from the coordinator (design system 67): a bubble of the page's second gray on the leading side, as
/// wide as its words and never wider than the column. Tables and code inside keep their own blocks. An agent's own
/// writing in a thread is never a bubble: a thread reads as a document, and only messages are bubbles.
struct GrayBubble<Content: View>: View {
    /// What names it above the words inside a thread ("Coordinator", "Coordinator's brief"). The chat needs none:
    /// every gray bubble there is the coordinator's.
    var label = ""
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if !label.isEmpty {
                Text(label)
                    .font(.scaled(size: 13, weight: .semibold))
                    .foregroundStyle(Theme.text2)
                    .accessibilityIdentifier("bubble-label")
            }
            content
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 11)
        .background(RoundedRectangle(cornerRadius: Theme.R.bubble, style: .continuous).fill(Theme.bg2))
    }
}

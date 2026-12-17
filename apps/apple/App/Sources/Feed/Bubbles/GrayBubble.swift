import DesignSystem
import SwiftUI

/// A message from anyone but you (design system 67 and 68): a bubble of the page's second gray on the leading side,
/// as wide as its words and never wider than the column. Tables and code inside keep their own blocks. An agent's
/// own writing in its thread is never a bubble: a thread reads as a document, and only messages are bubbles.
struct GrayBubble<Head: View, Content: View>: View {
    /// What names it above the words inside a thread ("Coordinator", "Coordinator's brief"). The coordinator's own
    /// bubble in the chat needs none.
    var label = ""
    /// A line of its own on top instead of a word: a thread's label, where a message went.
    let head: Head
    let content: Content

    init(label: String = "", @ViewBuilder head: () -> Head, @ViewBuilder content: () -> Content) {
        self.label = label
        self.head = head()
        self.content = content()
    }

    var body: some View {
        HugColumn(spacing: 4) {
            if !label.isEmpty {
                Text(label)
                    .font(.scaled(size: 13, weight: .semibold))
                    .foregroundStyle(Theme.text2)
                    .accessibilityIdentifier("bubble-label")
            }
            head
            content
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 11)
        .background(RoundedRectangle(cornerRadius: Theme.R.bubble, style: .continuous).fill(Theme.bg2))
    }
}

extension GrayBubble where Head == EmptyView {
    init(label: String = "", @ViewBuilder content: () -> Content) {
        self.init(label: label, head: { EmptyView() }, content: content)
    }
}

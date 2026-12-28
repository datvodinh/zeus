import DesignSystem
import SwiftUI

/// What a thread sent to its project, on the thread's own page.
struct Relay: View {
    let text: String
    @State private var open = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            FoldLine(words: "Sent to the project", open: $open).accessibilityIdentifier("relay-sent")
            Unfold(open: open, gap: Kit.pick(12, pad: 14, mac: 14)) { sent }
        }
    }

    private var sent: some View {
        let side: CGFloat = Kit.pick(18, pad: 16, mac: 14)
        return MarkdownText(text)
            .environment(\.onCard, true)
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("relay-body")
            .modifier(KeepsLines(beside: 2 * side))
            .padding(.horizontal, side)
            .padding(.top, Kit.pick(14, pad: 11, mac: 9))
            .padding(.bottom, Kit.pick(16, pad: 14, mac: 12))
            .card(words: true)
    }
}

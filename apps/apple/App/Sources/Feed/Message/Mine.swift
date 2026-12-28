import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Mine: View {
    let m: MessageRef
    var marks: MarksVm?
    var quote = ""
    var waits = false
    var post: Outbox.Item?

    var body: some View {
        if !quote.isEmpty {
            Text(quote)
                .words(.small)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .frame(maxWidth: 270, alignment: .trailing)
                .padding(.trailing, 6)
                .padding(.bottom, -6)
                .frame(maxWidth: .infinity, alignment: .trailing)
                .accessibilityIdentifier("quote-chip")
        }
        MineBubble {
            if let marks, !marks.replyMessage.isEmpty { ReplyQuote(marks: marks) }
            InlineText(text: m.text, typed: true).reads()
        }
        .modifier(Acts(m: m, marks: marks, post: post, at: .mine))
        .waiting(waits)
        .region(post == nil ? "you-message" : "pending-message")
        if let marks, marks.hasLine { MarkLine(marks: marks) }
    }
}

struct MineBubble<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 0) { content }
            .modifier(StandsStill())
            .foregroundStyle(Theme.onAccent)
            .environment(\.ink, Theme.onAccent)
            .padding(.horizontal, Kit.pick(16, pad: 16, mac: 14))
            .padding(.vertical, Kit.pick(9.5, pad: 9.5, mac: 8))
            .modifier(CutsWords())
            .background(Theme.accent, in: Theme.rounded(Kit.now.radius.card))
    }
}

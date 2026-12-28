import CoreFFI
import DesignSystem
import SwiftUI

struct Says: View {
    let m: MessageRef
    var marks: MarksVm?
    var plain = false
    var speaker: Speaker?
    var id = ""

    var body: some View {
        if plain {
            inside.modifier(StandsStill(cuts: true)).padding(.horizontal, 2).modifier(Acts(m: m, marks: marks, at: .plain)).region(id)
        } else {
            SaysCard { inside }.modifier(Acts(m: m, marks: marks, at: .card)).region(id)
        }
        if let marks, marks.hasLine { MarkLine(marks: marks, theirs: true) }
    }

    @ViewBuilder private var inside: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let speaker { speaker }
            if let marks, !marks.replyMessage.isEmpty { ReplyQuote(marks: marks) }
            MarkdownText(m.text)
        }
    }
}

struct SaysCard<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        let side: CGFloat = Kit.pick(18, pad: 16, mac: 14)
        content
            .environment(\.onCard, true)
            .foregroundStyle(Theme.text)
            .modifier(KeepsLines(beside: 2 * side))
            .padding(.horizontal, side)
            .padding(.top, Kit.pick(14, pad: 10, mac: 8))
            .padding(.bottom, Kit.pick(15, pad: 10, mac: 8))
            .card(words: true)
    }
}

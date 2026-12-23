import CoreFFI
import DesignSystem
import SwiftUI

struct Says: View {
    @Environment(\.ground) private var ground
    let m: MessageRef
    var marks: MarksVm?
    var plain = false
    var speaker: Speaker?

    var body: some View {
        if plain {
            inside.padding(.horizontal, 2).modifier(Acts(m: m, marks: marks, at: .plain))
        } else {
            SaysCard { inside }.modifier(Acts(m: m, marks: marks, at: .card))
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
    @Environment(\.ground) private var ground
    @ViewBuilder let content: Content

    var body: some View {
        let hugs = Kit.wide && ground != .pane
        content
            .environment(\.onCard, true)
            .environment(\.hugs, hugs)
            .foregroundStyle(Theme.text)
            .frame(maxWidth: hugs ? nil : .infinity, alignment: .leading)
            .padding(.horizontal, Kit.pick(18, pad: 16, mac: 14))
            .padding(.top, Kit.pick(14, pad: 10, mac: 8))
            .padding(.bottom, Kit.pick(15, pad: 10, mac: 8))
            .card()
    }
}

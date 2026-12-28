import AppRules
import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct Talk: View {
    @Environment(AppModel.self) private var model
    let comments: [ArtifactCommentVm]
    let thread: String
    let look: Look?
    let named: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            ForEach(comments, id: \.id) { c in
                VStack(alignment: .leading, spacing: 8) {
                    said(c, mine: c.authorName.isEmpty || c.authorName == model.authState?.name)
                    ForEach(c.answers, id: \.id) { x in
                        SaysCard(row: MarkdownBlocks.isRow(x.text)) { MarkdownText(x.text) }
                            .accessibilityElement(children: .contain)
                            .accessibilityIdentifier("comment-answer")
                    }
                    if c.answeredIn > 0 { under("Changed in v\(c.answeredIn)") }
                    if let look, c.toAgent, !c.answered { works(look) }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("comment-thread")
    }

    @ViewBuilder private func said(_ c: ArtifactCommentVm, mine: Bool) -> some View {
        let about = [named && !c.anchor.isEmpty ? c.label : "", c.toAgent ? "" : "Note", Fmt.mark(c.createdMs)].filter { !$0.isEmpty }
        if mine {
            Sided(.trailing, part: 0.88) { MineBubble { InlineText(text: c.text, typed: true).reads() } }
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("comment")
            under(about.joined(separator: ", "), mine: true)
        } else {
            SaysCard {
                VStack(alignment: .leading, spacing: 0) {
                    Text(c.authorName).words(.small, .semibold).foregroundStyle(Theme.text2)
                    InlineText(text: c.text, typed: true).reads()
                }
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("comment")
            under(about.joined(separator: ", "))
        }
    }

    private func under(_ words: String, mine: Bool = false) -> some View {
        Text(words)
            .words(.small, .medium)
            .foregroundStyle(Theme.text3)
            .padding(.leading, mine ? 0 : 14)
            .padding(.trailing, mine ? 4 : 0)
            .padding(.top, -3)
            .frame(maxWidth: .infinity, alignment: mine ? .trailing : .leading)
    }

    private func works(_ look: Look) -> some View {
        HStack(spacing: Kit.pick(15, pad: 15, mac: 13)) {
            Face(look, doing: .write, size: Kit.pick(40, pad: 40, mac: 34), label: "")
            Text("\(thread) is on it").words(.sub, .medium).foregroundStyle(Theme.text).lineLimit(1)
        }
        .accessibilityElement(children: .combine)
    }
}

import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Answered: View {
    let q: QuestionVm
    let from: AskPlace
    var speaker: Speaker?

    var body: some View {
        let answers = Answers.shared
        let held = answers.held(q.id)
        let waits = q.state == "open" && answers.waits(q.id)
        Group {
            if q.state == "closed" {
                QuietLine(q.closedLine(from)).accessibilityIdentifier("question-closed")
            } else if let given = q.state == "answered" ? q.answers : held {
                VStack(alignment: .leading, spacing: Kit.pick(12, pad: 14, mac: 14)) {
                    ForEach(Array(q.items.indices), id: \.self) { i in
                        AnsweredPair(q: q, i: i, answer: given.indices.contains(i) ? given[i] : nil, plain: from == .thread, speaker: i == 0 ? speaker : nil)
                    }
                    if waits {
                        Under {
                            Button {
                                answers.undo(q.id)
                            } label: {
                                Text("Undo").fontWeight(.semibold).padding(8).contentShape(Rectangle()).padding(-8)
                            }
                            .buttonStyle(.press)
                            .accessibilityIdentifier("question-undo")
                        }
                    }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("question")
                .accessibilityValue(waits ? "held" : "answered")
            }
        }
        .onChange(of: q.state) { _, state in if state != "open", answers.waits(q.id) { answers.undo(q.id) } }
    }
}

private struct AnsweredPair: View {
    let q: QuestionVm
    let i: Int
    let answer: AnswerVm?
    let plain: Bool
    let speaker: Speaker?
    @Environment(\.ground) private var ground
    @State private var open = false

    var body: some View {
        if plain {
            asked.padding(.horizontal, 2)
        } else {
            Sided(.leading, less: Kit.wide && ground != .pane ? 118 : 0) { SaysCard { asked } }
        }
        Sided(.trailing, most: Kit.wide ? .infinity : 312, part: Kit.wide ? 0.72 : 0.88) {
            MineBubble { InlineText(text: q.said(i, answer), typed: true).reads() }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("question-answered")
    }

    private var asked: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let speaker { speaker }
            FoldButton(open: $open) {
                Text(verbatim: Fmt.nice(q.items[i].prompt))
                    .reads()
                    .multilineTextAlignment(.leading)
                    .fixedSize(horizontal: false, vertical: true)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.press)
            .accessibilityIdentifier("question-fold")
            Unfold(open: open, gap: 8) { offered }
        }
    }

    private var offered: some View {
        VStack(alignment: .leading, spacing: 6) {
            if !q.detail.isEmpty { CommandBox(text: q.detail).padding(.bottom, 2) }
            ForEach(Array(q.items[i].options.enumerated()), id: \.offset) { n, option in
                let on = answer?.chosen.contains(Int32(n)) == true
                HStack(spacing: 8) {
                    Text(verbatim: Fmt.nice(option.label)).words(.sub).frame(maxWidth: .infinity, alignment: .leading)
                    if on { Image(systemName: "checkmark").font(.drawn(12, .bold)).accessibilityHidden(true) }
                }
                .foregroundStyle(on ? Theme.text : Theme.text2)
                .accessibilityElement(children: .combine)
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
    }
}

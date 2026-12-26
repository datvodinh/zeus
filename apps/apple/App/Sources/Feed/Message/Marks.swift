import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

extension MarksVm {
    struct Chip: Hashable {
        let emoji: String
        let count: Int
        let mine: Bool
    }

    func given(_ emoji: String) -> Bool { reactions.contains { $0.emoji == emoji && $0.by == "human" } }

    var chips: [Chip] {
        MessageActions.reactions.compactMap { emoji in
            let n = reactions.count { $0.emoji == emoji }
            return n == 0 ? nil : Chip(emoji: emoji, count: n, mine: given(emoji))
        }
    }

    var hasLine: Bool { editedMs > 0 || !forwardedTo.isEmpty || !forwardedFrom.isEmpty }
}

struct Reactions: View {
    @Environment(AppModel.self) private var model
    @Environment(\.ground) private var ground
    let m: MessageRef
    let marks: MarksVm

    var body: some View {
        let ring: CGFloat = Kit.pointer ? 2 : 3
        HStack(spacing: Kit.pointer ? 4 : 5) {
            ForEach(marks.chips, id: \.emoji) { chip in
                Button {
                    if chip.mine { MessageActions.shared.react(m, chip.emoji, on: false, model: model) }
                } label: {
                    Text(verbatim: chip.count > 1 ? "\(chip.emoji) \(chip.count)" : chip.emoji)
                        .font(.system(size: Kit.pointer ? 11 : 14, weight: .medium))
                        .monospacedDigit()
                        .contentTransition(.numericText())
                }
                .buttonStyle(.press)
                .transition(.scale(scale: 0.6).combined(with: .opacity))
                .accessibilityLabel(chip.mine ? "\(chip.emoji), yours" : chip.emoji)
                .accessibilityIdentifier("reaction")
            }
        }
        .foregroundStyle(Theme.text)
        .padding(.horizontal, Kit.pointer ? 5 : 7)
        .frame(height: Kit.pointer ? 20 : 26)
        .background(Theme.bg3, in: .capsule)
        .background { Capsule().fill(ground.back).padding(-ring) }
        .fixedSize()
        .animation(.snap, value: marks.chips)
    }
}

struct Hangs: ViewModifier {
    enum Corner { case mine, card, plain }

    let m: MessageRef
    let marks: MarksVm?
    let at: Corner

    func body(content: Content) -> some View {
        let on = marks?.chips.isEmpty == false
        content
            .overlay(alignment: at == .card ? .bottomTrailing : .bottomLeading) {
                if on, let marks {
                    Reactions(m: m, marks: marks)
                        .offset(x: side, y: Kit.pointer ? 10 : 13)
                        .transition(.scale(scale: 0.6).combined(with: .opacity))
                }
            }
            .padding(.bottom, on ? 14 : 0)
            .animation(.snap, value: on)
    }

    private var side: CGFloat {
        switch at {
        case .mine: Kit.pointer ? -8 : -10
        case .card: Kit.pointer ? 8 : -10
        case .plain: 0
        }
    }
}

struct Under<Content: View>: View {
    var theirs = false
    var first = false
    @ViewBuilder let content: Content

    var body: some View {
        content
            .words(.small)
            .foregroundStyle(Theme.text2)
            .lineLimit(1)
            .padding(.leading, theirs ? 18 : 0)
            .padding(.trailing, theirs ? 0 : 4)
            .padding(.top, first ? 0 : -6)
            .frame(maxWidth: .infinity, alignment: theirs ? .leading : .trailing)
    }
}

struct MarkLine: View {
    @Environment(Nav.self) private var nav: Nav?
    let marks: MarksVm
    var theirs = false

    var body: some View {
        let edited = marks.editedMs > 0
        Under(theirs: theirs) {
            if !marks.forwardedTo.isEmpty {
                Button {
                    nav?.open(.thread(marks.forwardedTo))
                } label: {
                    words(edited, "to", marks.forwardedToTitle.isEmpty ? "a thread" : marks.forwardedToTitle)
                }
                .buttonStyle(.press)
                .accessibilityIdentifier("forwarded-to")
            } else if !marks.forwardedFrom.isEmpty {
                words(edited, "from", marks.forwardedFromTitle.isEmpty ? "the project\u{2019}s chat" : marks.forwardedFromTitle)
                    .accessibilityIdentifier("forwarded-from")
            } else {
                Text("Edited")
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("message-marks")
    }

    private func words(_ edited: Bool, _ way: String, _ name: String) -> Text {
        Text("\(edited ? "Edited, forwarded" : "Forwarded") \(way) \(Text(name).fontWeight(.semibold))")
    }
}

struct ReplyQuote: View {
    let marks: MarksVm

    var body: some View {
        let name = marks.replyAuthor == "coordinator" ? "" : marks.replyName
        Text([name, marks.replyExcerpt].filter { !$0.isEmpty }.joined(separator: ": "))
            .words(.sub, .medium)
            .opacity(0.65)
            .lineLimit(1)
            .padding(.bottom, 2)
            .accessibilityIdentifier("quoted-reply")
    }
}

struct DeletedLine: View {
    @Environment(\.feedStand) private var stand
    let id: String
    let theirs: Bool

    var body: some View {
        Under(theirs: theirs, first: true) {
            HStack(spacing: 4) {
                Text("Deleted")
                Button {
                    stand?.yours()
                    MessageActions.shared.undo(id)
                } label: {
                    Text("Undo").fontWeight(.semibold).padding(8).contentShape(Rectangle()).padding(-8)
                }
                .buttonStyle(.press)
                .accessibilityIdentifier("undo-delete")
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("deleted-message")
    }
}

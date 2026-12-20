import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// An answered question as one line (design system 71): the question in small, the answer under it.
/// Undo stands at the right for the five seconds the answer is held, then a chevron that shows the options again.
struct FoldedQuestion: View {
    let q: QuestionVm
    /// chat, thread or inbox: where this copy of the panel is.
    let from: String
    let shown: [AnswerVm]
    var undo: (() -> Void)?
    let open: () -> Void

    var body: some View {
        let closed = q.state == "closed"
        let rows = closed ? Array(q.items.indices.prefix(1)) : Array(q.items.indices)
        HStack(spacing: 8) {
            VStack(alignment: .leading, spacing: 8) {
                ForEach(rows, id: \.self) { i in
                    line(q.folded(i, shown.indices.contains(i) ? shown[i] : nil), closed: closed)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
            .onTapGesture { if undo == nil { open() } }
            .accessibilityAddTraits(.isButton)
            if let undo {
                Button("Undo", action: undo)
                    .font(.scaled(size: 16, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 14)
                    .frame(height: 36)
                    .background(Capsule().fill(Theme.bg4))
                    .buttonStyle(.plain)
                    .transition(.opacity)
                    .accessibilityIdentifier("question-undo")
            } else {
                Button(action: open) {
                    Image(systemName: "chevron.down")
                        .font(.scaled(size: 14, weight: .semibold))
                        .foregroundStyle(Theme.text3)
                        .frame(width: 36, height: 36)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Show the options")
                .accessibilityIdentifier("question-fold")
            }
        }
        .padding(.leading, 16)
        .padding(.trailing, undo == nil ? 4 : 8)
        .padding(.vertical, 8)
        .animation(.fade, value: undo == nil)
    }

    private func line(_ f: QuestionFold.Line, closed: Bool) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(f.small)
                .font(.scaled(size: 15))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
            if closed {
                Text(QuestionFold.closed(answeredFrom: q.answeredFrom, from: from))
                    .font(.scaled(size: 19))
                    .foregroundStyle(Theme.text2)
                    .accessibilityIdentifier("question-closed")
            } else {
                HStack(spacing: 8) {
                    Image(systemName: f.no ? "xmark" : "checkmark")
                        .font(.scaled(size: 15, weight: .semibold))
                        .accessibilityHidden(true)
                    Text(f.said)
                        .font(.scaled(size: 19, weight: .semibold))
                        .lineLimit(1)
                }
                .foregroundStyle(Theme.text)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("question-answered")
            }
        }
    }
}

import DesignSystem
import SwiftUI

/// What this thread was told, inside the thread (design system 67 and 73), its brief first: a bubble on the right in
/// the fourth gray, its words in rounded semibold, and under it who said it. A long one folds to six lines.
struct ToldBubble: View {
    let id: String
    let text: String
    let project: String
    var by = "Coordinator"
    /// The Show more button's name for the UI tests.
    var more = "note-more"

    var body: some View {
        VStack(alignment: .trailing, spacing: 4) {
            HStack(spacing: 0) {
                Spacer(minLength: 48)
                BriefText(id: id, text: text, project: project, more: more)
                    .environment(\.voice, true)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 11)
                    .background(BubbleShape.told.fill(Theme.bg4))
            }
            Text(by)
                .font(.small(14))
                .foregroundStyle(Theme.text2)
                .accessibilityIdentifier("bubble-label")
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
        .padding(.top, 8)
    }
}

/// What the thread sent the coordinator, inside the thread: its plain words, and under them where they went.
struct SentUpLine: View {
    let text: String
    let project: String

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            ProseText(text: text, project: project)
            Text("Sent to the coordinator")
                .font(.small(14))
                .foregroundStyle(Theme.text2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("relay-sent")
    }
}

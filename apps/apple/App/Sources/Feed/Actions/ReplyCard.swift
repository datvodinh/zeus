import DesignSystem
import SwiftUI

/// The message you are replying to, inside the composer (design system 06): a reply arrow, the message's first line
/// and an × that cancels the reply. The same card for your own messages, the coordinator's and a thread's.
struct ReplyCard: View {
    let ref: MessageRef
    let cancel: () -> Void

    var body: some View {
        HStack(spacing: 10) {
            Image(systemName: "arrowshape.turn.up.left.fill")
                .font(.scaled(size: 14, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .accessibilityLabel("Replying to")
            Text(Self.firstLine(ref.text))
                .font(.scaled(size: 15))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .truncationMode(.tail)
                .frame(maxWidth: .infinity, alignment: .leading)
            Button(action: cancel) {
                Image(systemName: "xmark").font(.scaled(size: 12, weight: .bold)).foregroundStyle(Theme.text2)
                    .frame(width: 28, height: 28)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Cancel")
        }
        .padding(.leading, 12)
        .padding(.trailing, 6)
        .frame(minHeight: 40)
        .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.overlay(0.1)))
        .accessibilityIdentifier("reply-chip")
    }

    static func firstLine(_ text: String) -> String {
        Prose.plain(text).split(separator: "\n", omittingEmptySubsequences: true).first.map(String.init) ?? ""
    }
}

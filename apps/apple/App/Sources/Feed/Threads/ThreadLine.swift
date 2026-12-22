import AppRules
import DesignSystem
import SwiftUI

/// A small line under the coordinator's answer (design system 62): "From <thread> ›" for what a thread reported and
/// "Sent to <thread> ›" for what the coordinator sent it. A tap opens that thread on that message.
struct ThreadLine: View {
    @Environment(Nav.self) private var nav
    let target: ThreadTarget
    let title: String

    private var lead: String { target.kind == .report ? "From" : "Sent to" }
    private var name: String { title.isEmpty ? "Thread" : title }

    var body: some View {
        Button {
            nav.openThread(target.thread, at: target)
        } label: {
            HStack(alignment: .firstTextBaseline, spacing: 4) {
                Text("\(lead) \(name)")
                    .multilineTextAlignment(.leading)
                Image(systemName: "chevron.right")
                    .font(.small(12, weight: .semibold))
                    .accessibilityHidden(true)
            }
            .font(.small(14, weight: .medium))
            .foregroundStyle(Theme.text2)
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, 16)
            .frame(maxWidth: .infinity, minHeight: 36, alignment: .leading)
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .accessibilityLabel("\(lead) \(name)")
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier(target.kind == .report ? "from-line" : "sent-line")
    }
}

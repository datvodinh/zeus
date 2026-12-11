import DesignSystem
import SwiftUI

/// Three first messages in one panel over the input bar: a tap sends the line.
struct FirstMessages: View {
    let starts: [String]
    let send: (String) -> Void

    var body: some View {
        VStack(spacing: 0) {
            ForEach(starts, id: \.self) { line in
                Button {
                    send(line)
                } label: {
                    HStack(spacing: 12) {
                        Text(line).font(.scaled(size: 19)).foregroundStyle(Theme.text).lineLimit(2).multilineTextAlignment(.leading)
                        Spacer(minLength: 8)
                        Image(systemName: "arrow.up").font(.scaled(size: 18)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                    }
                    .padding(.horizontal, 16)
                    .frame(minHeight: CGFloat(56).grown)
                    .contentShape(Rectangle())
                }
                .buttonStyle(PressDim())
                .accessibilityIdentifier("first-message")
            }
        }
        .padding(8)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.bg2))
        .opacity(starts.isEmpty ? 0 : 1)
        .region("first-messages")
    }
}

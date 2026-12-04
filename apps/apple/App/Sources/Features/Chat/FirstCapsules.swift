#if os(macOS)
    import DesignSystem
    import SwiftUI

    /// The Mac's three first messages: capsules that hug their words, centered over the input bar.
    struct FirstCapsules: View {
        let starts: [String]
        let send: (String) -> Void

        var body: some View {
            HStack(spacing: 8) {
                ForEach(starts, id: \.self) { line in
                    Button {
                        send(line)
                    } label: {
                        Text(line)
                            .font(.mac(size: 16))
                            .foregroundStyle(Theme.text)
                            .lineLimit(1)
                            .padding(.horizontal, 18)
                            .frame(height: 40)
                            .background(Capsule().fill(Theme.bg2))
                            .contentShape(Capsule())
                    }
                    .buttonStyle(PressDim())
                    .accessibilityIdentifier("first-message")
                }
            }
            .region("first-messages")
        }
    }
#endif

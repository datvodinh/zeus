import Components
import DesignSystem
import Mochi
import SwiftUI

struct TitleCapsule: View {
    let name: String
    var look: Look?
    var mood: Mood?
    var extra = ""
    var label = ""
    var id = "title"
    var action: (() -> Void)?

    var body: some View {
        if let action {
            Button(action: action) { words }
                .buttonStyle(.press)
                .glassEffect(.regular.interactive(), in: .capsule)
                .accessibilityLabel(label.isEmpty ? name : label)
                .accessibilityIdentifier(id)
        } else {
            words
                .glassEffect(.regular, in: .capsule)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier(id)
        }
    }

    private var words: some View {
        AtMost(252) { line }
            .frame(height: 44)
            .contentShape(Capsule())
    }

    private var line: some View {
        HStack(spacing: 8) {
            if let look { Face(look, mood: mood, size: 32) }
            Text(name).font(.role(.strong)).foregroundStyle(Theme.text).lineLimit(1)
            if !extra.isEmpty {
                Text(extra).font(.role(.strong)).monospacedDigit().foregroundStyle(Theme.text2).fixedSize()
            }
        }
        .padding(.leading, look == nil ? 18 : 6)
        .padding(.trailing, look == nil ? 18 : 16)
    }
}

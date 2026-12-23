import Components
import Mochi
import SwiftUI

public struct Nothing<Below: View>: View {
    private let words: String
    private let look: Look?
    private let mood: Mood
    private let item: String?
    private let size: CGFloat?
    private let below: Below

    public init(
        _ words: String, look: Look? = nil, mood: Mood = .ready, item: String? = nil, size: CGFloat? = nil,
        @ViewBuilder below: () -> Below = { EmptyView() }
    ) {
        self.words = words
        self.look = look
        self.mood = mood
        self.item = item
        self.size = size
        self.below = below()
    }

    public var body: some View {
        VStack(spacing: 0) {
            Face(look, mood: mood, size: size ?? (look == nil ? Kit.pick(200, pad: 170, mac: 150) : Kit.pick(128, pad: 120, mac: 110)),
                seat: look == nil ? .large : .whole, item: item)
            Text(words)
                .words(.name)
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .padding(.top, 22)
            below.padding(.top, 20)
        }
        .padding(.horizontal, 24)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("empty")
    }
}

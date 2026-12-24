import Components
import Mochi
import SwiftUI

public enum NothingPlace: Sendable { case high, rest, middle, bare }

public struct Nothing<Below: View>: View {
    @Environment(\.asForm) private var asForm
    private let words: String
    private let look: Look?
    private let mood: Mood
    private let item: String?
    private let size: CGFloat?
    private let place: NothingPlace
    private let below: Below

    public init(
        _ words: String, look: Look? = nil, mood: Mood = .ready, item: String? = nil, size: CGFloat? = nil, place: NothingPlace = .high,
        @ViewBuilder below: () -> Below = { EmptyView() }
    ) {
        self.words = words
        self.look = look
        self.mood = mood
        self.item = item
        self.size = size
        self.place = place
        self.below = below()
    }

    public var body: some View {
        let bare = asForm || place == .bare
        VStack(spacing: 0) {
            if !bare { above }
            hello
            if !bare { under }
        }
        .padding(.horizontal, 24)
        .frame(maxWidth: .infinity, maxHeight: bare ? nil : .infinity)
        .modifier(MidColumn(on: !bare && Kit.wide && place != .high))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("empty")
    }

    private var hello: some View {
        VStack(spacing: 0) {
            Face(
                look, mood: mood, size: size ?? (look == nil ? Kit.pick(200, pad: 170, mac: 170) : Kit.pick(128, pad: 120, mac: 110)),
                seat: look == nil ? .large : .whole, item: item)
            Text(words)
                .words(.name)
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .balanced()
                .padding(.top, Kit.pick(22, pad: 14, mac: 14))
            below.padding(.top, asForm ? 14 : 20)
        }
        .padding(.top, asForm ? -12 : 0)
        .padding(.bottom, asForm ? 26 : 0)
    }

    @ViewBuilder private var above: some View {
        if place == .high { Color.clear.frame(maxHeight: Kit.wide ? 120 : 132) } else { Spacer(minLength: 0) }
    }

    @ViewBuilder private var under: some View {
        Spacer(minLength: 0)
        if place == .rest, !Kit.wide { Color.clear.frame(maxHeight: 112) }
    }
}

private struct MidColumn: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        content
            .padding(.bottom, on ? 40 : 0)
            .ignoresSafeArea(.container, edges: on ? .top : [])
    }
}

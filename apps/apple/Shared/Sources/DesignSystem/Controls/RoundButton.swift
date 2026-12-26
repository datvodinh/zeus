import SwiftUI

public struct RoundButton: View {
    public enum Back: Sendable { case glass, fill, main, none }

    private let icon: String
    private let label: String
    private let back: Back
    private let size: CGFloat?
    private let action: () -> Void
    @State private var over = false
    @Environment(\.isEnabled) private var enabled

    public init(_ icon: String, label: String, back: Back = .none, size: CGFloat? = nil, action: @escaping () -> Void) {
        self.icon = icon
        self.label = label
        self.back = back
        self.size = size
        self.action = action
    }

    public var body: some View {
        let side = size ?? (back == .glass ? Kit.pick(44, pad: 44, mac: 40) : Kit.now.press)
        Button(action: action) {
            Image(systemName: icon)
                .font(.system(size: Kit.pick(17, pad: back == .none ? 13 : 17, mac: 13), weight: .semibold))
                .foregroundStyle(ink)
                .contentTransition(.symbolEffect(.replace))
                .frame(width: side, height: side)
                .background { ground }
                .contentShape(Circle())
        }
        .buttonStyle(.press)
        .modifier(OnGlass(on: back == .glass))
        .opacity(enabled ? 1 : 0.4)
        .onHover { over = $0 && Kit.pointer }
        .accessibilityLabel(label)
        .help(Kit.pointer ? label : "")
    }

    private var ink: Color {
        switch back {
        case .main: Theme.onAccent
        case .none: Kit.wide && !over ? Theme.text2 : Theme.text
        case .glass, .fill: Theme.text
        }
    }

    @ViewBuilder private var ground: some View {
        switch back {
        case .fill: Circle().fill(Theme.fill)
        case .main: Circle().fill(Theme.accent)
        case .none: Circle().fill(over ? Theme.lens : .clear)
        case .glass: EmptyView()
        }
    }
}

private struct OnGlass: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        if on { content.glassEffect(.regular.interactive(), in: .circle) } else { content }
    }
}

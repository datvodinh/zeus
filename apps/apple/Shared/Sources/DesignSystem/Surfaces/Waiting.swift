import SwiftUI

private struct Waiting: ViewModifier {
    @Environment(\.colorScheme) private var scheme
    let on: Bool

    func body(content: Content) -> some View {
        content.opacity(on ? scheme == .dark ? 0.5 : 0.6 : 1).animation(.fade, value: on)
    }
}

extension View {
    public func waiting(_ on: Bool) -> some View { modifier(Waiting(on: on)) }

    public func going(_ on: Bool) -> some View { opacity(on ? 0.5 : 1).animation(on ? .fade.delay(0.3) : .fade, value: on) }
}

import DesignSystem
import SwiftUI

private struct Titled: ViewModifier {
    let title: String
    @Environment(\.connecting) private var connecting

    func body(content: Content) -> some View {
        content
            .navigationTitle(connecting ? "Connecting" : title)
            .inlineTitle()
            .overlay(alignment: .top) { if connecting { Color.clear.frame(width: 1, height: 1).region("offline") } }
    }
}

extension View {
    func titled(_ title: String) -> some View { modifier(Titled(title: title)) }
}

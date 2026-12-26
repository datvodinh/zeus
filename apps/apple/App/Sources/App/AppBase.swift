import DesignSystem
import SwiftUI

struct AppBase: ViewModifier {
    func body(content: Content) -> some View { content.modifier(AppStyle()).modifier(AppLook()) }
}

/// How everything looks unless it says otherwise. A view that starts a tree of its own needs it said again.
struct AppStyle: ViewModifier {
    func body(content: Content) -> some View {
        content
            .tint(Theme.text)
            .toggleStyle(.app)
            .foregroundStyle(Theme.text)
            .scrollEdgeEffectStyle(.soft, for: .all)
            .modifier(TextSized())
    }
}

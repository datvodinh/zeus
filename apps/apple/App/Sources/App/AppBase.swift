import DesignSystem
import SwiftUI

struct AppBase: ViewModifier {
    func body(content: Content) -> some View {
        content
            .tint(Theme.text)
            .toggleStyle(.app)
            .foregroundStyle(Theme.text)
            .scrollEdgeEffectStyle(.soft, for: .all)
            .modifier(AppLook())
            .modifier(TextSized())
    }
}

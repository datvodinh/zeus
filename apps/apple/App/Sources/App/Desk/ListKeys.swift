import DesignSystem
import SwiftUI

/// Up and Down go from one row of the list beside the strip to the next.
struct ListKeys: ViewModifier {
    @Environment(Nav.self) private var nav
    @FocusState private var focused: Bool
    let names: [String]
    let shown: String?
    let opens: (String) -> Void

    func body(content: Content) -> some View {
        content
            .focusable()
            .focusEffectDisabled()
            .focused($focused)
            .onKeyPress(.downArrow) { move(1) }
            .onKeyPress(.upArrow) { move(-1) }
            .onAppear { focused = Kit.pointer }
            .onChange(of: shown) { _, _ in focused = Kit.pointer }
    }

    private func move(_ by: Int) -> KeyPress.Result {
        guard nav.sideShown else { return .ignored }
        guard let shown, let at = names.firstIndex(of: shown), names.indices.contains(at + by) else { return .handled }
        opens(names[at + by])
        return .handled
    }
}

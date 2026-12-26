import ClientKit
import DesignSystem
import SwiftUI

struct PlanOver: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.slim) private var slim
    let id: String
    let tv: ThreadView
    let asks: Bool
    @State private var room: CGFloat = 800

    var body: some View {
        let open = nav.threadPlan == id && !tv.plan.isEmpty
        ZStack(alignment: Kit.wide && !slim ? .topLeading : .top) {
            if open {
                let look = model.look(tv.thread?.project ?? "")
                (Kit.wide ? Color.clear : Theme.bg.opacity(0.67))
                    .ignoresSafeArea()
                    .contentShape(Rectangle())
                    .onTapGesture(perform: close)
                    .accessibilityAction(.default, close)
                    .accessibilityLabel("Close")
                    .accessibilityIdentifier("plan-close")
                    .accessibilityAddTraits(.isButton)
                    .transition(.opacity)
                Group {
                    if Kit.wide { PlanPanel(tv: tv, look: look, most: room * 0.6) } else { PlanCard(tv: tv, look: look, asks: asks, close: close) }
                }
                .transition(.scale(scale: 0.94, anchor: .top).combined(with: .opacity))
                .onExit(close)
            }
        }
        .onGeometryChange(for: CGFloat.self) {
            $0.size.height
        } action: {
            if $0 > 0 { room = $0 }
        }
        .animation(open ? .travel : .settle, value: open)
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: open) { _, now in now && !nav.desk }
        #endif
    }

    private func close() { nav.threadPlan = nil }
}

private struct OnExit: ViewModifier {
    let action: () -> Void

    func body(content: Content) -> some View {
        #if os(macOS)
            content.onExitCommand(perform: action)
        #else
            content.background {
                Button("Close", action: action).keyboardShortcut(.escape, modifiers: []).frame(width: 0, height: 0).opacity(0).accessibilityHidden(true)
            }
        #endif
    }
}

extension View {
    fileprivate func onExit(_ action: @escaping () -> Void) -> some View { modifier(OnExit(action: action)) }
}

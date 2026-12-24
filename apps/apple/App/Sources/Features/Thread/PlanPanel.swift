import ClientKit
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct PlanPanel: View {
    @Environment(\.slim) private var slim
    let tv: ThreadView
    let look: Look
    let close: () -> Void
    @State private var high: CGFloat = 0
    @State private var room: CGFloat = 800

    var body: some View {
        let shape = Theme.rounded(Kit.pick(Kit.now.radius.card, pad: 22, mac: 18))
        ZStack(alignment: Kit.wide && !slim ? .topLeading : .top) {
            (Kit.wide ? Color.clear : Theme.dim)
                .ignoresSafeArea()
                .contentShape(Rectangle())
                .onTapGesture(perform: close)
                .accessibilityAction(.default, close)
                .accessibilityLabel("Close")
                .accessibilityIdentifier("plan-close")
                .accessibilityAddTraits(.isButton)
                .transition(.opacity)
            ScrollView {
                VStack(spacing: 0) {
                    ForEach(Array(tv.plan.enumerated()), id: \.offset) { i, step in row(step, i) }
                }
                .padding(Kit.pick(EdgeInsets(top: 12, leading: 0, bottom: 12, trailing: 0), pad: inset, mac: inset))
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    high = $0
                }
            }
            .scrollBounceBehavior(.basedOnSize)
            .scrollIndicators(.never)
            .frame(height: min(max(high, 1), room * 0.6))
            .background(Kit.wide ? Theme.glassMenu : Theme.glassAsk, in: shape)
            .clipShape(shape)
            .glassEffect(.regular, in: shape)
            .frame(maxWidth: Kit.wide ? slim ? .infinity : 372 : 480)
            .padding(.horizontal, Kit.wide ? 10 : 16)
            .padding(.top, Kit.pick(4, pad: 0, mac: -4))
            .transition(.scale(scale: 0.94, anchor: .top).combined(with: .opacity))
            .region("plan-panel")
        }
        .onGeometryChange(for: CGFloat.self) {
            $0.size.height
        } action: {
            room = $0
        }
        .onExit(close)
    }

    private var inset: EdgeInsets { EdgeInsets(top: 8, leading: 8, bottom: 8, trailing: 8) }

    private func row(_ step: StepVm, _ i: Int) -> some View {
        let done = step.state == "done"
        let now = !done && i + 1 == tv.step?.at
        return HStack(spacing: 12) {
            Text(verbatim: step.text)
                .words(.body, now ? .semibold : nil)
                .foregroundStyle(done ? Theme.text3 : now ? Theme.text : Theme.text2)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
            if done {
                Image(systemName: "checkmark").font(.drawn(Kit.pick(15, pad: 14, mac: 11), .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            } else if now, tv.thread?.phase() == .busy {
                Face(look, mood: Work(words: step.text).mood, size: Kit.pick(34, pad: 30, mac: 24))
                    .padding(EdgeInsets(top: -6, leading: 0, bottom: -6, trailing: -4))
            }
        }
        .padding(.horizontal, Kit.pick(20, pad: 12, mac: 10))
        .padding(.vertical, Kit.pick(8, pad: 8, mac: 5))
        .frame(minHeight: CGFloat(Kit.pick(44, pad: 40, mac: 28)).grown)
        .accessibilityElement(children: .combine)
        .accessibilityValue(done ? "done" : now ? "now" : "todo")
        .accessibilityIdentifier("plan-step")
    }
}

struct PlanOver: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        ZStack {
            if let id = nav.threadPlan, !nav.desk {
                let tv = client.thread(id)
                PlanPanel(tv: tv, look: model.look(tv.thread?.project ?? "")) { withAnimation(.settle) { nav.threadPlan = nil } }
            }
        }
        .animation(.settle, value: nav.threadPlan)
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: nav.threadPlan != nil) { _, now in now }
        #endif
    }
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

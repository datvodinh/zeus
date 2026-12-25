import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadTop: ViewModifier {
    @Environment(Nav.self) private var nav
    let id: String
    let tv: ThreadView
    let asks: Bool
    let on: Bool

    func body(content: Content) -> some View {
        if on {
            content.safeAreaBar(edge: .top, spacing: 0) { top }
        } else {
            content
        }
    }

    private var top: some View {
        let phase = tv.thread?.phase(asked: asks)
        return VStack(spacing: 8) {
            status(phase).opacity(nav.threadPlan == id ? 0 : 1).animation(.fade, value: nav.threadPlan == id)
            if let phase, ScreenStrip.shows(tv, phase) {
                ScreenStrip(tv: tv, phase: phase).transition(.scale(scale: 0.96, anchor: .top).combined(with: .opacity))
            }
        }
        .animation(.settle, value: phase.map { ScreenStrip.shows(tv, $0) })
        .padding(.horizontal, 16)
        .padding(.bottom, 6)
        .frame(maxWidth: .infinity)
    }

    private func status(_ phase: ThreadIs?) -> some View {
        let words = phase.flatMap { tv.thread?.status($0, on: tv.machine, step: tv.stepWords) } ?? ""
        return Text(verbatim: words)
            .words(.sub, phase == .asks ? .semibold : nil)
            .monospacedDigit()
            .foregroundStyle(phase == .asks ? Theme.text : Theme.text2)
            .lineLimit(1)
            .contentTransition(.opacity)
            .animation(.fade, value: words)
            .frame(minHeight: 22)
            .accessibilityIdentifier("thread-status")
    }
}

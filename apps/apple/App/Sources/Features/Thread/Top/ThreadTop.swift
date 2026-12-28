import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadTop: ViewModifier {
    @Environment(\.ground) private var ground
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
        return VStack(spacing: 0) {
            if !Kit.wide {
                ThreadStatus(tv: tv, asks: asks)
                    .words(.sub)
                    .frame(minHeight: 22)
                    .padding(.bottom, 6)
                    .opacity(nav.threadPlan == id ? 0 : 1)
                    .animation(.fade, value: nav.threadPlan == id)
            }
            if let phase, ScreenStrip.shows(tv, phase) {
                ScreenStrip(tv: tv, phase: phase)
                    .padding(.top, Kit.pick(2, pad: 4, mac: Kit.paneTop))
                    .padding(.bottom, Kit.pick(6, pad: 6, mac: 8))
                    .transition(.scale(scale: 0.96, anchor: .top).combined(with: .opacity))
            }
        }
        .animation(.settle, value: phase.map { ScreenStrip.shows(tv, $0) })
        .padding(.horizontal, FeedStand.side(slim: true))
        .frame(maxWidth: .infinity)
        .background { if Kit.pointer { ground.back } }
        .background(alignment: .bottom) { if !Kit.wide { TopShade(above: 200).padding(.bottom, -14) } }
    }
}

struct ThreadStatus: View {
    let tv: ThreadView
    let asks: Bool

    var body: some View {
        let phase = tv.thread?.phase(asked: asks)
        let words = tv.status(asks: asks)
        Text(verbatim: words)
            .fontWeight(phase == .asks ? .semibold : nil)
            .monospacedDigit()
            .foregroundStyle(phase == .asks ? Theme.text : Theme.text2)
            .lineLimit(1)
            .contentTransition(.opacity)
            .animation(.fade, value: words)
            .accessibilityIdentifier("thread-status")
    }
}

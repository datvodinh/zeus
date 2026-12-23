import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// Whether a thread's plan is open. Kept outside the thread's screen: opening it draws the header and the dim over
/// the conversation again, and the conversation's own rows are left alone.
@MainActor
@Observable
final class PlanShown {
    private(set) var open = false

    /// Opens as a panel and closes quicker than it came.
    func set(_ open: Bool) {
        guard open != self.open else { return }
        withAnimation(open ? .travel : .settle) { self.open = open }
    }
}

/// The thread page's nav row (design system 41 and 69): back, the capsule with the thread's icon, title and count,
/// then ···, and the status line under the row. A tap on the capsule drops the plan's steps from under it. The Mac's
/// is one row: back, then the title with the status as its second line and the count at the end.
struct ThreadHead: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm
    let tv: ThreadView
    let machine: String
    let plan: PlanShown
    let back: () -> Void

    var body: some View {
        let t = thread
        let count = PlanCount.text(steps: tv.plan.map(\.state), rested: t.rested, now: Int(t.planNow), total: Int(t.planTotal))
        let open = plan.open && !tv.plan.isEmpty
        if DeskLook.pointer {
            HStack(spacing: 4) {
                BackCircle(action: back)
                title(t, count: count)
            }
            .overlay(alignment: .top) {
                if open {
                    PlanSteps(steps: tv.plan, rested: t.rested) { plan.set(false) }
                        .padding(.top, 48)
                        .transition(.offset(y: -10).combined(with: .opacity))
                }
            }
            .zIndex(1)
        } else {
            stacked(t, count: count, open: open)
        }
    }

    /// The Mac's title: the thread's name, its status under it, the plan's count at the end. A click drops the plan.
    private func title(_ t: ThreadVm, count: String) -> some View {
        Button {
            guard !tv.plan.isEmpty else { return }
            plan.set(!plan.open)
        } label: {
            HStack(spacing: 8) {
                VStack(alignment: .leading, spacing: 0) {
                    Text(t.title).font(.mac(size: DeskLook.text, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    ThreadStatus(thread: t, tv: tv, machine: machine, inline: true)
                }
                Spacer(minLength: 0)
                if !count.isEmpty {
                    Text(verbatim: count).font(Theme.mono(14)).foregroundStyle(Theme.text3)
                        .contentTransition(.numericText())
                        .transition(.opacity)
                }
            }
            .padding(.horizontal, 8)
            .frame(maxWidth: .infinity, minHeight: 40)
            .deskRowFill()
        }
        .buttonStyle(.plain)
        .help(tv.plan.isEmpty ? "" : "Show the Plan")
        .animation(.fade, value: count)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("thread-capsule")
    }

    private func stacked(_ t: ThreadVm, count: String, open: Bool) -> some View {
        VStack(spacing: 6) {
            GlassEffectContainer(spacing: 8) {
                HStack(spacing: 8) {
                    BackCircle(action: back)
                    capsule(t, count: count)
                    if !nav.desk { ThreadMore(id: t.id) }
                }
                .overlay(alignment: .top) {
                    if open {
                        PlanSteps(steps: tv.plan, rested: t.rested) { plan.set(false) }
                            .padding(.top, CGFloat(44).kit + 10)
                            .transition(.offset(y: -10).combined(with: .opacity))
                    }
                }
            }
            .zIndex(1)
            ThreadStatus(thread: t, tv: tv, machine: machine)
                .opacity(open ? 0 : 1)
        }
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: open) { _, now in now }
        #endif
    }

    private func capsule(_ t: ThreadVm, count: String) -> some View {
        Button {
            guard !tv.plan.isEmpty else { return }
            plan.set(!plan.open)
        } label: {
            HStack(spacing: 9) {
                ThreadIcon(live: t.inTurn)
                Text(t.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 0)
                if !count.isEmpty {
                    Text(verbatim: count).font(Theme.mono(15)).foregroundStyle(Theme.text3)
                        .contentTransition(.numericText())
                        .transition(.opacity)
                }
            }
            .padding(.leading, 12)
            .padding(.trailing, 14)
            .frame(maxWidth: .infinity, minHeight: CGFloat(44).kit, maxHeight: CGFloat(44).kit)
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .capsule)
        .animation(.fade, value: count)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("thread-capsule")
    }
}

/// The dim over a thread's conversation while its plan is open: the page's own color at two thirds, so the steps
/// read against a quiet page, and a touch on it closes the plan. One flat layer: nothing under it is drawn again.
struct PlanScrim: View {
    let plan: PlanShown

    var body: some View {
        if plan.open {
            Theme.bg.opacity(0.67)
                .contentShape(Rectangle())
                .onTapGesture { plan.set(false) }
                .accessibilityHidden(true)
                .transition(.opacity)
        }
    }
}

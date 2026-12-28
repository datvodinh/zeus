import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct ThreadScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    var inbox: InInbox?
    @State private var wide: CGFloat = 402
    @State private var machineWide: CGFloat = 0
    #if os(macOS)
        @Environment(\.kept) private var kept
    #endif

    private var details: Bool { nav.threadDetails == id && inbox == nil }

    var body: some View {
        let tv = client.thread(id)
        Group {
            if tv.loaded, tv.thread == nil {
                Gone(what: .thread).bar(BarName(name: "Thread"))
            } else {
                ZStack {
                    page
                        .opacity(details && Kit.wide ? 0 : 1)
                        .allowsHitTesting(!details || !Kit.wide)
                        .accessibilityHidden(true, isEnabled: details && Kit.wide)
                    if details, Kit.wide {
                        Page { DetailRows(tv: tv) }.transition(.offset(x: 24).combined(with: .opacity)).region("details")
                    }
                }
                .transaction(value: id) { $0.animation = nil }
                .animation(.settle, value: details)
                .onGeometryChange(for: CGFloat.self) {
                    Kit.wide ? 0 : $0.size.width
                } action: {
                    wide = $0
                }
                .bar(title(tv)) {
                    line(tv)
                } buttons: {
                    if let inbox {
                        inbox.menu
                    } else if tv.thread != nil, !details || !Kit.wide {
                        HStack(spacing: Kit.wide ? BarLine.gap : 6) {
                            OnMachine(tv: tv).onGeometryChange(for: CGFloat.self) {
                                $0.size.width
                            } action: {
                                machineWide = $0
                            }
                            ThreadMore(id: id)
                        }
                    }
                }
                .sheetOverKeyboard(isPresented: Binding(get: { details && !Kit.wide }, set: { if !$0 { nav.threadDetails = nil } })) {
                    SheetPage("Details") { DetailRows(tv: client.thread(id)) }.region("details")
                }
            }
        }
        .modifier(ForwardHost())
        .modifier(ThreadTicks(id: id, state: tv.thread?.state, active: tv.thread?.active, loaded: tv.loaded))
        .task(id: "\(id) \(tv.thread?.project ?? "")") {
            let project = tv.thread?.project ?? ""
            await client.watching([Streams.thread(id), Streams.fleet] + (project.isEmpty ? [] : [Streams.chat(project)]))
        }
        .task(id: id) { await StepPaging.shared.page(client, id, first: true) }
        #if DEBUG
            .task(id: id) { if TestLaunch.threadDetails(ProcessInfo.processInfo.environment) { nav.threadDetails = id } }
        #endif
    }

    /// The pane of a Mac keeps the threads you were in, like the chats.
    @ViewBuilder private var page: some View {
        #if os(macOS)
            if let kept, inbox == nil {
                KeptPlace(pages: kept.threads) { MacThread(id: id, around: $0) }
            } else {
                ThreadPage(id: id, inbox: inbox)
            }
        #else
            ThreadPage(id: id, inbox: inbox)
        #endif
    }

    private func title(_ tv: ThreadView) -> BarName {
        if details, Kit.wide { return BarName(name: "Details", action: { press(tv) }, back: { nav.threadDetails = nil }) }
        let opens = inbox != nil || !tv.plan.isEmpty
        return BarName(
            name: tv.thread?.title ?? "", look: Kit.wide && inbox == nil ? nil : model.look(tv.thread?.project ?? ""), extra: tv.step?.short ?? "",
            says: Kit.wide && inbox == nil ? tv.status(asks: tv.items.openQuestions.first != nil) : "",
            id: "thread-capsule", action: opens ? { press(tv) } : nil, back: inbox?.back, feeds: true,
            width: inbox == nil ? min(480, max(120, wide - 172)) : nil, aside: inbox == nil && !tv.runs.isEmpty ? machineWide + BarLine.gap : 0)
    }

    @ViewBuilder private func line(_ tv: ThreadView) -> some View {
        if inbox != nil {
            let project = model.project(tv.thread?.project ?? "")?.name ?? ""
            Text([project, tv.machine.isEmpty ? "" : "on \(tv.machine)"].filter { !$0.isEmpty }.joined(separator: ", "))
        } else if details, Kit.wide {
            Text(tv.thread?.title ?? "")
        } else if tv.thread != nil {
            ThreadStatus(tv: tv, asks: tv.items.openQuestions.first != nil).id(id)
        }
    }

    private func press(_ tv: ThreadView) {
        if inbox != nil {
            nav.open(.thread(id))
            return
        }
        if details {
            nav.threadDetails = nil
            return
        }
        nav.threadPlan = nav.threadPlan == id ? nil : id
    }
}

/// A thread's feed, with what lies over it and the box under it.
struct ThreadPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.slim) private var slim
    let id: String
    var inbox: InInbox?

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let front = tv.items.openQuestions.first
        let beside = slim && front != nil && Answers.shared.front[t?.project ?? ""] == front?.id
        let asks = front != nil
        let inFeed = inbox == nil
        let target = nav.target?.step(thread: id, loaded: tv.loaded, candidates: nav.target?.candidates(tv.items) ?? [])
        Loading(ready: tv.loaded, failed: client.loadFailure("this thread", loaded: tv.loaded, model: model)) {
            FeedScroll(
                stream: Streams.thread(id), items: tv.items,
                last: "\(tv.items.count) \(tv.items.last?.hashValue ?? 0) \(t?.state ?? "") \(t?.active ?? false)",
                reveal: { if case .show(let row)? = target { row } else { nil } }(), revealed: { nav.target = nil }
            ) {
                if let t {
                    FeedView(
                        items: tv.items, stream: Streams.thread(id), project: t.project, look: model.look(t.project),
                        now: .thread(tv, t, asks: asks, beside: beside), live: FeedLive(inTurn: t.active || asks, blocked: asks), loaded: tv.loaded,
                        thread: t, threads: client.threads(t.project), pulls: tv.pulls,
                        endId: inFeed ? t.phase() == .failed ? "failed" : beside ? "" : front?.id ?? "" : ""
                    ) {
                        if !inFeed {
                            if t.phase(asked: asks) != .done { LiveHero(tv: tv) }
                        } else if t.phase() == .failed {
                            FailedCard(id: id, tv: tv)
                        } else if let front, !beside {
                            Ask(q: front, from: .thread).card(Kit.now.radius.ask)
                        }
                    } aside: {
                        ThreadAside(t: t)
                    }
                }
            }
        } skeleton: {
            ThreadBlocks()
        }
        .modifier(ThreadTop(id: id, tv: tv, asks: asks, on: inFeed))
        .accessibilityHidden(true, isEnabled: nav.threadPlan == id && !tv.plan.isEmpty)
        .overlay(alignment: .top) { PlanOver(id: id, tv: tv, asks: asks) }
        .lower {
            if let inbox {
                Dock(asks: true) { inbox.ask }
            } else {
                ThreadDock(id: id, tv: tv)
            }
        }
        .screen()
        .region("thread-feed")
        .onChange(of: target == .drop, initial: true) { _, drop in if drop { nav.target = nil } }
        .onChange(of: tv.plan.isEmpty) { _, empty in if empty, nav.threadPlan == id { nav.threadPlan = nil } }
        .onDisappear { if nav.threadPlan == id { nav.threadPlan = nil } }
    }
}

private struct ThreadAside: View {
    @Environment(AppModel.self) private var model
    let t: ThreadVm

    var body: some View {
        if t.state == "needs_you", !t.signIn.isEmpty {
            OpenSignIn(card: t.signIn)
        } else if t.state == "review_ready" {
            Button("Mark as Done") { Task { await model.act(t.id, "resolve") } }.buttonStyle(.quiet.small).accessibilityIdentifier("resolve-capsule")
        }
    }
}

private struct ThreadTicks: ViewModifier {
    @Environment(AppModel.self) private var model
    let id: String
    let state: String?
    let active: Bool?
    let loaded: Bool

    private struct Stand: Equatable {
        let id: String
        let state: String?
        let active: Bool?
    }

    func body(content: Content) -> some View {
        content.onChange(of: Stand(id: id, state: state, active: active)) { was, now in
            guard was.id == now.id else { return }
            if was.state != now.state, was.state != nil, loaded {
                if now.state == "needs_you" { model.haptic(.warning) } else if now.state == "failed" { model.haptic(.error) }
            }
            if was.active == true, now.active == false, now.state != "failed" { model.haptic(.turnDone) }
        }
    }
}

struct ThreadBlocks: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Spacer(minLength: 0)
            Bone(width: 280, height: 96, radius: Kit.now.radius.card).frame(maxWidth: .infinity, alignment: .trailing)
            Bone(width: 104)
            Bone()
            Bone()
            Bone(width: 210)
        }
        .padding(.horizontal, 16)
        .padding(.bottom, 60)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .clipped()
    }
}

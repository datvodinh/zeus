import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread: the plan, its messages and calls, Pause, and Details. iPhone: a pushed full page (design system 51) with
/// the header capsule and the plan under it (`ThreadHead`), the status line, the screen strip of a thread that
/// drives a screen, and the conversation, each run of calls one line (41, 69, 22, 50, 18 and 66).
struct ThreadScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let id: String
    @State private var plan = PlanShown()
    @State private var look: StepRowVm?
    @State private var marked: FoundRow?

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let project = t?.project ?? ""
        let machine = tv.runs.last?.machineName ?? ""
        let reveal = nav.target?.step(thread: id, loaded: tv.loaded, candidates: nav.target?.candidates(tv.items) ?? [])
        let live = ThreadLive(
            thread: t, plan: tv.plan, machine: machine,
            retry: { Task { await act("retry", undo: false) } }, log: { nav.inspector = true })
        VStack(spacing: 0) {
            if let t {
                ThreadHead(thread: t, tv: tv, machine: machine, plan: plan) { nav.desk ? nav.back() : dismiss() }
                    .padding(.horizontal, Theme.S.edge)
                    .contentShape(Rectangle())
                    .modifier(TouchClosesKeyboard(alone: false))
                    .zIndex(1)
            } else {
                HStack {
                    BackCircle { nav.desk ? nav.back() : dismiss() }
                    Spacer()
                }.padding(.horizontal, Theme.S.edge)
            }
            ZStack(alignment: .top) {
                VStack(spacing: 0) {
                    if let look, tv.loaded {
                        StepLookCard(thread: id, step: look) { self.look = nil }
                            .padding(.horizontal, Theme.S.edge)
                            .padding(.top, 8)
                    } else if tv.loaded, ScreenStrip.shows(tv) {
                        ScreenStrip(tv: tv) { openFrame() }
                            .padding(.horizontal, Theme.S.edge)
                            .padding(.top, 8)
                    }
                    Loading(ready: tv.loaded, failed: client.loadFailure("this thread", loaded: tv.loaded, model: model), eager: true) {
                        FeedScroll(
                            last: "\(tv.items.count):\(tv.items.last?.hashValue ?? 0):\(t?.state ?? ""):\(t?.active ?? false)",
                            fade: true,
                            reveal: { if case .show(let m)? = reveal { m } else { nil } }(),
                            revealed: {
                                marked = FoundRow(id: $0)
                                nav.target = nil
                            }
                        ) {
                            FeedView(items: tv.items, stream: Streams.thread(id), project: project, inThread: true, live: live, pulls: tv.pulls)
                                .environment(\.lookBack, { look = $0 })
                                .environment(\.lookingAt, look?.index)
                        } header: { proxy in
                            FindBar(stream: Streams.thread(id), items: tv.items, proxy: proxy)
                        }
                        .environment(\.foundRow, marked)
                        .modifier(BottomFade(on: true))
                        .region("thread-feed")
                    } skeleton: {
                        ThreadSkeleton()
                    }
                }
                if frameOpen {
                    Color.clear
                        .contentShape(Rectangle())
                        .onTapGesture { closeFrame() }
                        .simultaneousGesture(DragGesture(minimumDistance: 8).onChanged { _ in closeFrame() })
                        .accessibilityHidden(true)
                    LiveFrame(
                        tv: tv, close: closeFrame,
                        pip: {
                            nav.pip = id
                            nav.frame = nil
                            #if os(iOS)
                                // The iPad's desk has no second window: the thread leaves the pane, its screen floats.
                                if nav.desk { nav.back() } else { dismiss() }
                            #endif
                        }
                    )
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 8)
                    .shadow(color: Theme.shadow.opacity(0.55), radius: 22, y: 18)
                    .transition(.scale(scale: 0.25, anchor: .topLeading).combined(with: .opacity))
                }
            }
            .overlay { PlanScrim(plan: plan) }
            .safeAreaBar(edge: .bottom) {
                VStack(spacing: 0) {
                    ConnectionCapsule().padding(.bottom, nav.desk ? 0 : 8)
                    if let t, t.state == "needs_you", !t.signIn.isEmpty {
                        OpenSignIn(thread: t).padding(.top, 6)
                    }
                    Composer(
                        placeholder: "Message thread",
                        project: project.isEmpty ? nil : project, stream: Streams.thread(id),
                        active: t?.inTurn ?? false,
                        stop: {
                            model.haptic(.stop)
                            await act("stop", undo: false)
                        },
                        modelPick: modelPick(t)
                    ) { text, reply in
                        let ok =
                            await model.run(
                                .threadSend(
                                    .with {
                                        $0.thread = id
                                        $0.text = text
                                        $0.replyTo = reply
                                        if let q = Quotes.shared.held[id] { $0.quote = q }
                                    })) != nil
                        if ok {
                            model.haptic(.send)
                            Quotes.shared.held[id] = nil
                        }
                        return ok
                    }
                }
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        .holdHost(project: project)
        .callsHost(thread: id)
        .onChange(of: reveal == .drop, initial: true) { _, drop in if drop { nav.target = nil } }
        .navigationTitle(t?.title ?? "")
        .inlineTitle()
        #if os(iOS)
            // In the desk's pane the bar is the window's toolbar, with this thread's ··· and the threads button.
            .toolbar(nav.desk ? .automatic : .hidden, for: .navigationBar)
        #endif
        .modifier(ThreadDetailsHost(id: id))
        .onDisappear {
            // Left with its frame open: the frame closes, and on the iPhone a working screen floats on.
            guard nav.frame == id, !nav.current.contains(.thread(id)) else { return }
            nav.frame = nil
            if !nav.desk, client.thread(id).thread?.state == "working" { nav.pip = id }
        }
        .task(id: id) { await StepPaging.shared.page(client, id, first: true) }
        #if DEBUG
            .task(id: id) { if TestLaunch.threadDetails(ProcessInfo.processInfo.environment) { nav.inspector = true } }
        #endif
        .onChange(of: tv.plan.isEmpty) { _, empty in if empty { plan.set(false) } }
        .onChange(of: t?.state) { was, now in
            guard was != nil, tv.loaded else { return }
            if now == "needs_you" { model.haptic(.warning) } else if now == "failed" { model.haptic(.error) }
        }
        .onChange(of: t?.inTurn) { was, now in if was == true, now == false, t?.state != "failed" { model.haptic(.turnDone) } }
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: frameOpen) { _, now in now }
        #endif
        .task(id: id) {
            var streams = [Streams.thread(id), Streams.fleet]
            if !project.isEmpty { streams.append(Streams.chat(project)) }
            await client.watching(streams)
        }
    }

    /// The model capsule: this thread's agent and model. A script, a computer-only agent and a resolved thread have none.
    private func modelPick(_ t: ThreadVm?) -> ModelPick? {
        guard let t, ModelPick.threadAgents.contains(t.harness), t.state != "done" else { return nil }
        return ModelPick(harness: t.harness, model: t.model, agents: ModelPick.threadAgents) { harness, m in
            Task {
                await model.run(
                    .threadSetModel(
                        .with {
                            $0.thread = id
                            $0.model = m
                            if harness != t.harness { $0.harness = harness }
                        }))
            }
        }
    }

    private var frameOpen: Bool { nav.frame == id }

    private func openFrame() {
        withAnimation(.panelIn) { nav.frame = id }
    }

    private func closeFrame() {
        guard frameOpen else { return }
        withAnimation(.panelOut) { nav.frame = nil }
    }

    private func act(_ action: String, undo: Bool = true) async {
        await ThreadMore.act(id, action, model: model, undo: undo)
    }
}

/// The thread page's status line (design system 22 and 68): the thread's icon and the current step, "Done · 10:48"
/// once finished.
struct ThreadStatus: View {
    let thread: ThreadVm
    let tv: ThreadView
    let machine: String
    /// The Mac draws it under the thread's title, at the small size and leading.
    var inline = false

    var body: some View {
        let t = thread
        let finished = t.rested
        let words = finished ? ThreadWords.done(t) : ThreadWords.status(t, machine: machine, plan: tv.plan)
        let strong = t.state == "needs_you"
        HStack(spacing: inline ? 4 : 6) {
            ThreadIcon(live: t.inTurn, size: ThreadIcon.label)
            Theme.timed(words, inline ? 14 : 16)
                .font(strong ? Theme.F.status.weight(.semibold) : Theme.F.status)
                .foregroundStyle(strong ? Theme.text : Theme.text2)
                .lineLimit(1)
        }
        .contentTransition(.opacity)
        .animation(.fade, value: words)
        .frame(maxWidth: .infinity, minHeight: inline ? 0 : 24, alignment: inline ? .leading : .center)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("thread-status")
    }
}

/// The back button of a page with its own nav row: a 44 glass circle under a finger, a plain 28 button with a hover
/// fill under the Mac's pointer.
struct BackCircle: View {
    let action: () -> Void

    var body: some View {
        if DeskLook.pointer {
            Button(action: action) {
                Image(systemName: "chevron.left").font(.mac(size: DeskLook.text, weight: .semibold)).foregroundStyle(Theme.text)
                    .frame(width: DeskLook.control, height: DeskLook.control)
                    .deskRowFill()
            }
            .buttonStyle(.plain)
            .help("Back (\u{2318}[)")
            .accessibilityLabel("Back")
            .accessibilityIdentifier("thread-back")
        } else {
            Button(action: action) {
                Image(systemName: "chevron.left").font(.scaled(size: 18, weight: .semibold)).foregroundStyle(Theme.text)
                    .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                    .kitTouch()
            }
            .buttonStyle(.plain)
            .glassEffect(Theme.glass, in: .circle)
            .accessibilityLabel("Back")
            .accessibilityIdentifier("thread-back")
        }
    }
}

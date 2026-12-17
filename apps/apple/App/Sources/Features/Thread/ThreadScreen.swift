import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread: the plan, its messages and calls, Pause, and Details. iPhone: a pushed full page (design system 51) with
/// the header capsule and its plan panel, the status line (the current step), the screen strip of a thread that
/// drives a screen, and the conversation, each run of calls one line (41, 42, 22, 50, 18 and 66).
struct ThreadScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let id: String
    @State private var planOpen = false
    @State private var look: StepRowVm?
    @Namespace private var glass

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let project = t?.project ?? ""
        let machine = tv.runs.last?.machineName ?? ""
        let live = ThreadLive(
            thread: t, plan: tv.plan, machine: machine,
            retry: { Task { await act("retry", undo: false) } }, log: { nav.inspector = true })
        VStack(spacing: 0) {
            if let t {
                VStack(spacing: 6) {
                    header(t, tv: tv)
                    ThreadStatus(thread: t, tv: tv, machine: machine)
                        .opacity(planOpen ? 0 : 1)
                }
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
                            fade: true
                        ) {
                            FeedView(items: tv.items, stream: Streams.thread(id), project: project, inThread: true, live: live, pulls: tv.pulls)
                                .environment(\.lookBack, { look = $0 })
                                .environment(\.lookingAt, look?.index)
                        } header: { proxy in
                            FindBar(stream: Streams.thread(id), items: tv.items, proxy: proxy)
                        }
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
            .overlay {
                if planOpen {
                    Color.clear.contentShape(Rectangle()).onTapGesture { closePlan() }.accessibilityHidden(true)
                }
            }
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
        .callsHost(thread: id) { look = $0 }
        .navigationTitle(t?.title ?? "")
        .inlineTitle()
        #if os(iOS)
            // In the desk's pane the bar is the window's toolbar, with this thread's ··· and the threads button.
            .toolbar(nav.desk ? .automatic : .hidden, for: .navigationBar)
        #endif
        .sheet(isPresented: Binding(get: { nav.inspector && nav.top(.thread(id)) }, set: { if !$0 { nav.inspector = false } })) {
            ThreadInspector(tv: client.thread(id), id: id)
                .navBackground(Theme.bg2)
                .presentationDetents([.medium, .large])
        }
        .onDisappear {
            // Left with its frame open: the frame closes, and on the iPhone a working screen floats on.
            guard nav.frame == id, !nav.current.contains(.thread(id)) else { return }
            nav.frame = nil
            if !nav.desk, client.thread(id).thread?.state == "working" { nav.pip = id }
        }
        .task(id: id) { await StepPaging.shared.page(client, id, first: true) }
        .onChange(of: tv.plan.isEmpty) { _, empty in if empty { planOpen = false } }
        .onChange(of: t?.state) { was, now in
            guard was != nil, tv.loaded else { return }
            if now == "needs_you" { model.haptic(.warning) } else if now == "failed" { model.haptic(.error) }
        }
        .onChange(of: t?.inTurn) { was, now in if was == true, now == false, t?.state != "failed" { model.haptic(.turnDone) } }
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: planOpen) { _, now in now }
            .sensoryFeedback(.impact(weight: .light), trigger: frameOpen) { _, now in now }
        #endif
        .task(id: id) {
            var streams = [Streams.thread(id), Streams.fleet]
            if !project.isEmpty { streams.append(Streams.chat(project)) }
            await client.watching(streams)
        }
    }

    /// "2/5": the step it is on and how many; "4/4" once done; nothing before a plan.
    private func count(_ t: ThreadVm, _ plan: [StepVm]) -> String {
        if !plan.isEmpty {
            let done = plan.filter { $0.state == "done" }.count
            let now = plan.firstIndex(where: PlanCard.isNow).map { $0 + 1 } ?? done
            return "\(now)/\(plan.count)"
        }
        return t.planTotal > 0 ? "\(t.planNow)/\(t.planTotal)" : ""
    }

    /// The header row (design system 41): back, the capsule with the state, title and count, then ···. The plan
    /// panel grows out of the capsule over the row and leaves the thread under it where it is.
    private func header(_ t: ThreadVm, tv: ThreadView) -> some View {
        let n = count(t, tv.plan)
        return GlassEffectContainer(spacing: 8) {
            HStack(spacing: 8) {
                if planOpen {
                    Color.clear.frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                } else {
                    BackCircle { nav.desk ? nav.back() : dismiss() }
                }
                if planOpen {
                    Color.clear.frame(maxWidth: .infinity).frame(height: CGFloat(44).kit)
                } else {
                    Button {
                        guard !tv.plan.isEmpty else { return }
                        withAnimation(.spring(duration: 0.3)) { planOpen = true }
                    } label: {
                        HStack(spacing: 9) {
                            ThreadIcon(look: t.look, live: t.inTurn)
                            Text(t.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                            Spacer(minLength: 0)
                            if !n.isEmpty {
                                Text(verbatim: n).font(Theme.mono(15)).foregroundStyle(Theme.text3)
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
                    .glassEffectID("plan", in: glass)
                    .animation(.easeOut(duration: 0.2), value: n)
                    .accessibilityElement(children: .combine)
                    .accessibilityAddTraits(.isButton)
                    .accessibilityIdentifier("thread-capsule")
                }
                if planOpen {
                    Color.clear.frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                } else if !nav.desk {
                    ThreadMore(id: id)
                }
            }
            .overlay(alignment: .top) {
                if planOpen {
                    PlanPanel(thread: t, steps: tv.plan, count: n, glass: glass, close: closePlan)
                        .padding(.horizontal, 8 - Theme.S.edge)
                }
            }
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

    private func closePlan() {
        withAnimation(.spring(duration: 0.3)) { planOpen = false }
    }

    private var frameOpen: Bool { nav.frame == id }

    private func openFrame() {
        withAnimation(.spring(duration: 0.3)) { nav.frame = id }
    }

    private func closeFrame() {
        guard frameOpen else { return }
        withAnimation(.easeOut(duration: 0.25)) { nav.frame = nil }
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

    var body: some View {
        let t = thread
        let finished = t.rested
        let words = finished ? ThreadWords.done(t) : ThreadWords.status(t, machine: machine, plan: tv.plan)
        let strong = t.state == "needs_you"
        HStack(spacing: 6) {
            ThreadIcon(look: t.look, live: t.inTurn, size: ThreadIcon.label)
            Theme.timed(words, 16)
                .font(strong ? Theme.F.status.weight(.semibold) : Theme.F.status)
                .foregroundStyle(strong ? Theme.text : Theme.text2)
                .lineLimit(1)
        }
        .contentTransition(.opacity)
        .animation(.easeOut(duration: 0.2), value: words)
        .frame(maxWidth: .infinity, minHeight: 24)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("thread-status")
    }
}

/// The 44 glass back circle of a page with its own nav row.
struct BackCircle: View {
    let action: () -> Void

    var body: some View {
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

import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread: its screen, the plan, its steps and messages, Take Over and Pause, and Details. iPhone: a pushed full page
/// (design system 51) with the header capsule and its plan panel, the status line (the current step), the screen strip
/// that opens the live frame over the conversation, and the conversation with its steps (41, 42, 22, 50, 18 and 24).
struct ThreadScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let id: String
    @State private var newThread = false
    @State private var planOpen = false
    @State private var frameOpen = false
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
            if nav.compact, let t {
                VStack(spacing: 6) {
                    header(t, tv: tv)
                    ThreadStatus(thread: t, tv: tv, machine: machine)
                        .opacity(planOpen ? 0 : 1)
                }
                .padding(.horizontal, Theme.S.edge)
                .zIndex(1)
            } else if nav.compact {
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
                    } else if nav.compact, tv.loaded, t != nil {
                        ScreenStrip(tv: tv) { openFrame() }
                            .padding(.horizontal, Theme.S.edge)
                            .padding(.top, 8)
                    }
                    Loading(ready: tv.loaded, failed: client.loadFailure("this thread", loaded: tv.loaded, model: model)) {
                        FeedScroll(
                            last: "\(tv.items.count):\(tv.items.last?.hashValue ?? 0):\(t?.state ?? ""):\(t?.active ?? false)",
                            top: !nav.compact, fade: nav.compact
                        ) {
                            FeedView(items: tv.items, stream: Streams.thread(id), project: project, inThread: true, live: live, pulls: tv.pulls)
                                .environment(\.lookBack, { look = $0 })
                                .environment(\.lookingAt, look?.index)
                        } header: { _ in
                            EmptyView()
                        }
                        .modifier(BottomFade(on: nav.compact))
                        .region("thread-feed")
                    } skeleton: {
                        ThreadSkeleton()
                    }
                }
                if frameOpen, nav.compact {
                    Color.clear
                        .contentShape(Rectangle())
                        .onTapGesture { closeFrame() }
                        .simultaneousGesture(DragGesture(minimumDistance: 8).onChanged { _ in closeFrame() })
                        .accessibilityHidden(true)
                    LiveFrame(
                        tv: tv, close: closeFrame,
                        pip: {
                            nav.pip = id
                            frameOpen = false
                            if !nav.desk { dismiss() }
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
                    Color.clear.contentShape(Rectangle()).onTapGesture { closePlan() }
                }
            }
            .safeAreaBar(edge: .bottom) {
                VStack(spacing: 0) {
                    if nav.compact { ConnectionCapsule().padding(.bottom, nav.desk ? 0 : 8) }
                    if let t, t.state == "needs_you", !t.signIn.isEmpty {
                        OpenSignIn(thread: t).padding(.top, 6)
                    }
                    Composer(
                        placeholder: nav.compact ? "Message thread" : "Message",
                        project: nav.compact && !project.isEmpty ? project : nil, stream: Streams.thread(id),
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
        .navigationTitle(t?.title ?? "")
        .inlineTitle()
        #if os(iOS)
            .toolbar(nav.compact ? .hidden : .automatic, for: .navigationBar)
        #endif
        .connectionCapsule(!nav.compact)
        .toolbar {
            ToolbarItemGroup(placement: .primaryAction) {
                if tv.screen?.live == true, !nav.compact {
                    Button {
                        nav.open(.takeover(id))
                    } label: {
                        Image(systemName: "cursorarrow")
                    }
                    .accessibilityLabel("Take Over")
                }
                if !nav.compact {
                    Button {
                        nav.inspector.toggle()
                    } label: {
                        Image(systemName: "info.circle")
                    }
                    .accessibilityLabel("Details")
                    .accessibilityIdentifier("toggle-details")
                }
                if let t, !nav.compact {
                    Menu {
                        Button("New Thread", systemImage: "plus") { newThread = true }
                            .accessibilityIdentifier("new-thread")
                        if t.state == "done" {
                            Button("Reopen") { Task { await act("reopen") } }.accessibilityIdentifier("reopen")
                        } else {
                            Button("Resolve") { Task { await act("resolve") } }.accessibilityIdentifier("resolve")
                        }
                        #if os(iOS)
                            Button(Follows.shared.ids.contains(id) ? "Stop Following" : "Follow on Lock Screen") {
                                Follows.shared.toggle(id)
                            }
                            .accessibilityIdentifier("follow")
                        #endif
                    } label: {
                        Image(systemName: "ellipsis")
                    }
                    .accessibilityLabel("More")
                    .accessibilityIdentifier("thread-more")
                }
            }
        }
        .modifier(
            WideInspector(on: !nav.compact, shown: Binding(get: { nav.inspector }, set: { nav.inspector = $0 })) {
                ThreadInspector(tv: tv, id: id)
                    .navBackground(Theme.macInspector)
                    .inspectorColumnWidth(min: 300, ideal: 320, max: 420)
            }
        )
        .sheet(isPresented: $newThread) { NewThreadSheet(from: id) }
        .sheet(isPresented: Binding(get: { nav.compact && nav.inspector && nav.top(.thread(id)) }, set: { if !$0 { nav.inspector = false } })) {
            ThreadInspector(tv: client.thread(id), id: id)
                .navBackground(Theme.bg2)
                .presentationDetents([.medium, .large])
        }
        .onDisappear {
            guard nav.compact, !nav.desk, frameOpen, !nav.current.contains(.thread(id)) else { return }
            frameOpen = false
            if client.thread(id).thread?.state == "working" { nav.pip = id }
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
        let glyph: Mark = ThreadWords.finished(t, plan: tv.plan) ? .done : t.state == "working" ? .running : t.mark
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
                            MarkGlyph(mark: glyph)
                            Text(t.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                            Spacer(minLength: 0)
                            if !n.isEmpty {
                                Text(verbatim: n).font(Theme.mono(15)).foregroundStyle(Theme.text3)
                                    .contentTransition(.numericText())
                                    .transition(.opacity)
                            }
                        }
                        .padding(.leading, 15)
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
                    PlanPanel(thread: t, steps: tv.plan, count: n, glyph: glyph, glass: glass, close: closePlan)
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

    private func openFrame() {
        withAnimation(.spring(duration: 0.3)) { frameOpen = true }
    }

    private func closeFrame() {
        guard frameOpen else { return }
        withAnimation(.easeOut(duration: 0.25)) { frameOpen = false }
    }

    private func act(_ action: String, undo: Bool = true) async {
        await ThreadMore.act(id, action, model: model, undo: undo)
    }
}

/// The screen (or terminal) at the top of a thread. On iPhone it sits in a card with a Pause button on the glass.
struct ThreadScreenFace: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let tv: ThreadView
    var card = false
    @State private var controls: CGFloat = 0

    var body: some View {
        let over = ["failed", "done", "review_ready"].contains(tv.thread?.state ?? "")
        let working = card && tv.thread?.state == "working"
        let inset = working && controls > 0 ? controls + 8 : 0
        Group {
            if let sc = tv.screen {
                ScreenView(
                    run: sc.run, on: sc.live, liveBadge: sc.live, caption: sc.caption, driving: sc.driving == "you",
                    radius: card ? Theme.R.card : Theme.R.screen, captionInset: inset
                )
                .onTapGesture { if sc.live, let t = tv.thread { nav.open(.takeover(t.id)) } }
            } else {
                let term = Feed.lastTerminal(tv)
                if !term.caption.isEmpty {
                    TerminalFace(
                        caption: term.caption, lines: term.lines, busy: tv.thread?.inTurn ?? false,
                        radius: card ? Theme.R.card : nil, captionInset: inset)
                } else if card {
                    FrameSkeleton()
                }
            }
        }
        .frame(maxWidth: .infinity)
        .opacity(card && over ? 0.45 : 1)
        .overlay(alignment: .bottomTrailing) {
            if working, let t = tv.thread {
                GlassEffectContainer(spacing: 8) {
                    HStack(spacing: 8) {
                        if t.active {
                            Button {
                                Task {
                                    await model.run(
                                        .threadAct(
                                            .with {
                                                $0.thread = t.id
                                                $0.action = "pause"
                                            }))
                                }
                            } label: {
                                Label("Pause", systemImage: "pause.fill").labelStyle(.titleAndIcon)
                            }
                            .buttonStyle(ClearGlass())
                            .accessibilityIdentifier("pause-thread")
                        }
                        if tv.screen != nil {
                            Button {
                                nav.open(.takeover(t.id))
                            } label: {
                                Label("Take Over", systemImage: "cursorarrow").labelStyle(.titleAndIcon)
                            }
                            .buttonStyle(ClearGlass())
                            .accessibilityIdentifier("take-over")
                        }
                    }
                }
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.width
                } action: {
                    controls = $0
                }
                .padding(10)
            }
        }
    }
}

extension ThreadView {
    /// A thread page before its thread exists (New thread).
    static var empty: ThreadView {
        ThreadView(thread: nil, plan: [], items: [], runs: [], screen: nil, outputs: [], pulls: [], session: "", loaded: true)
    }
}

/// The thread page's status line (design system 22): the current step, "✓ Done · 10:48" once finished.
struct ThreadStatus: View {
    let thread: ThreadVm
    let tv: ThreadView
    let machine: String

    var body: some View {
        let t = thread
        let finished = ThreadWords.finished(t, plan: tv.plan)
        let words = finished ? "Done \u{00B7} \(Fmt.clock(t.updatedMs))" : ThreadWords.status(t, machine: machine, plan: tv.plan)
        StatusWords(
            finished ? .done : t.state == "working" ? .running : t.mark, Theme.timed(words, 16),
            strong: t.state == "needs_you"
        )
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
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .circle)
        .accessibilityLabel("Back")
        .accessibilityIdentifier("thread-back")
    }
}

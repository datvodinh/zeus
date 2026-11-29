import ClientKit
import CoreFFI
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
    @Namespace private var glass

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let project = t?.project ?? ""
        let machine = tv.runs.last?.machineName ?? ""
        let live = ThreadLive(thread: t, plan: tv.plan, machine: machine,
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
                HStack { BackCircle { nav.desk ? nav.back() : dismiss() }; Spacer() }.padding(.horizontal, Theme.S.edge)
            }
            ZStack(alignment: .top) {
                VStack(spacing: 0) {
                    if nav.compact, tv.loaded, t != nil {
                        ScreenStrip(tv: tv) { openFrame() }
                            .padding(.horizontal, Theme.S.edge)
                            .padding(.top, 8)
                    }
                    Loading(ready: tv.loaded, failed: client.loadFailure("this thread", loaded: tv.loaded, model: model)) {
                        FeedScroll(last: "\(tv.items.count):\(tv.items.last?.hashValue ?? 0):\(t?.state ?? ""):\(t?.active ?? false)",
                                   top: !nav.compact, fade: nav.compact) {
                            FeedView(items: tv.items, stream: Streams.thread(id), project: project, inThread: true, live: live)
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
                    LiveFrame(tv: tv, close: closeFrame, pip: {
                        nav.pip = id
                        frameOpen = false
                        if !nav.desk { dismiss() }
                    })
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 8)
                    .shadow(color: .black.opacity(0.55), radius: 22, y: 18)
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
                    if nav.compact { ConnectionCapsule().padding(.bottom, 8) }
                    if let t, t.state == "needs_you", let h = SignIn.shared(t.signIn) {
                        SignInPanel(harness: h).padding(.horizontal, Theme.S.edge).padding(.bottom, 8)
                    } else if let t, t.state == "needs_you", !t.signIn.isEmpty {
                        OpenSignIn(thread: t).padding(.top, 6)
                    }
                    Composer(placeholder: nav.compact ? "Message thread" : "Message",
                             project: nav.compact && !project.isEmpty ? project : nil, stream: Streams.thread(id),
                             active: t?.inTurn ?? false, stop: { model.haptic(.stop); await act("stop", undo: false) }) { text, reply in
                        let ok = await model.run(.threadSend(.with {
                            $0.thread = id
                            $0.text = text
                            $0.replyTo = reply
                        })) != nil
                        if ok { model.haptic(.send) }
                        return ok
                    }
                }
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        .holdHost(layer: "chat", project: project)
        .navigationTitle(t?.title ?? "")
        .inlineTitle()
        #if os(iOS)
        .toolbar(nav.compact ? .hidden : .automatic, for: .navigationBar)
        #endif
        .connectionCapsule(!nav.compact)
        .toolbar {
            ToolbarItemGroup(placement: .primaryAction) {
                if tv.screen?.live == true, !nav.compact {
                    Button { nav.open(.takeover(id)) } label: { Image(systemName: "cursorarrow") }
                        .accessibilityLabel("Take Over")
                }
                if !nav.compact {
                    Button { nav.inspector.toggle() } label: { Image(systemName: "info.circle") }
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
        .modifier(WideInspector(on: !nav.compact, shown: Binding(get: { nav.inspector }, set: { nav.inspector = $0 })) {
            ThreadInspector(tv: tv, id: id)
                .navBackground(Theme.macInspector)
                .inspectorColumnWidth(min: 300, ideal: 320, max: 420)
        })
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
                    .glassEffect(.regular, in: .capsule)
                    .glassEffectID("plan", in: glass)
                    .animation(.easeOut(duration: 0.2), value: n)
                    .accessibilityElement(children: .combine)
                    .accessibilityAddTraits(.isButton)
                    .accessibilityIdentifier("thread-capsule")
                }
                if planOpen {
                    Color.clear.frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                } else {
                    phoneMenu(t, live: tv.screen?.live == true)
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

    /// A sheet opened from the ··· menu waits for the menu to finish closing; presenting during it shows nothing.
    private func afterMenu(_ open: @escaping @MainActor () -> Void) {
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(350))
            open()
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

    /// iPhone: Take Over and Pause, then New Thread and Details, then Resolve and Stop.
    private func phoneMenu(_ t: ThreadVm, live: Bool) -> some View {
        let pausable = t.state == "paused" || (t.state == "working" && t.active)
        return Menu {
            if live || pausable {
                Section {
                    if live {
                        Button("Take Over", systemImage: "cursorarrow") { nav.open(.takeover(id)) }
                            .accessibilityIdentifier("take-over")
                    }
                    if t.state == "paused" {
                        Button("Resume", systemImage: "play") { Task { await act("resume", undo: false) } }
                            .accessibilityIdentifier("resume")
                    } else if t.state == "working", t.active {
                        Button("Pause", systemImage: "pause") { Task { await act("pause", undo: false) } }
                            .accessibilityIdentifier("pause-thread")
                    }
                }
            }
            Section {
                Button("New Thread", systemImage: "plus") { afterMenu { nav.newThreadFrom = id } }
                    .accessibilityIdentifier("new-thread")
                Button("Details", systemImage: "info.circle") { afterMenu { nav.inspector = true } }
                    .accessibilityIdentifier("toggle-details")
                #if os(iOS)
                Button(Follows.shared.ids.contains(id) ? "Stop Following" : "Follow on Lock Screen", systemImage: "lock") {
                    Follows.shared.toggle(id)
                }
                .accessibilityIdentifier("follow")
                #endif
            }
            Section {
                if t.state == "done" {
                    Button("Reopen", systemImage: "arrow.uturn.backward") { Task { await act("reopen") } }.accessibilityIdentifier("reopen")
                } else {
                    Button("Resolve", systemImage: "checkmark") { Task { await act("resolve") } }.accessibilityIdentifier("resolve")
                }
                if ["working", "needs_you", "paused", "review_ready"].contains(t.state) {
                    Button("Stop", systemImage: "stop", role: .destructive) { Task { await act("stop", undo: false) } }
                        .accessibilityIdentifier("stop-thread")
                }
            }
        } label: {
            Image(systemName: "ellipsis").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .glassEffect(.regular, in: .circle)
        .accessibilityLabel("More")
        .accessibilityIdentifier("thread-more")
    }

    private func act(_ action: String, undo: Bool = true) async {
        guard await model.run(.threadAct(.with {
            $0.thread = id
            $0.action = action
        })) != nil else { return }
        if undo {
            model.show(action == "resolve" ? "Resolved" : "Reopened", action: "Undo") {
                Task { await act(action == "resolve" ? "reopen" : "resolve", undo: false) }
            }
        }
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
                ScreenView(run: sc.run, on: sc.live, liveBadge: sc.live, caption: sc.caption, driving: sc.driving == "you",
                           radius: card ? Theme.R.card : Theme.R.screen, captionInset: inset)
                    .onTapGesture { if sc.live, let t = tv.thread { nav.open(.takeover(t.id)) } }
            } else {
                let term = Feed.lastTerminal(tv)
                if !term.caption.isEmpty {
                    TerminalFace(caption: term.caption, lines: term.lines, busy: tv.thread?.inTurn ?? false,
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
                                Task { await model.run(.threadAct(.with { $0.thread = t.id; $0.action = "pause" })) }
                            } label: {
                                Label("Pause", systemImage: "pause.fill").labelStyle(.titleAndIcon)
                            }
                            .buttonStyle(ClearGlass())
                            .accessibilityIdentifier("pause-thread")
                        }
                        if tv.screen != nil {
                            Button { nav.open(.takeover(t.id)) } label: {
                                Label("Take Over", systemImage: "cursorarrow").labelStyle(.titleAndIcon)
                            }
                            .buttonStyle(ClearGlass())
                            .accessibilityIdentifier("take-over")
                        }
                    }
                }
                .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { controls = $0 }
                .padding(10)
            }
        }
    }
}

/// iPhone: the live frame (design system 18), opened from the screen strip over the conversation: a 48 pt top bar with
/// the computer (or Terminal) in a capsule, the screen at its true aspect, then a 48 pt bar with what it does now and
/// three circles: picture in picture, full screen and close. With no frame yet the screen area shimmers.
struct LiveFrame: View {
    let tv: ThreadView
    let close: () -> Void
    let pip: () -> Void
    @State private var full = false

    var body: some View {
        let t = tv.thread
        let term = Feed.lastTerminal(tv)
        let over = ["failed", "done", "review_ready"].contains(t?.state ?? "")
        VStack(spacing: 0) {
            Text(tv.screen == nil && !term.caption.isEmpty ? "Terminal" : tv.runs.last?.machineName ?? "Screen")
                .font(.scaled(size: 17))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .padding(.horizontal, 14)
                .frame(height: 32)
                .background(Capsule().fill(Theme.bg3))
                .frame(maxWidth: .infinity)
                .frame(height: 48)
                .accessibilityIdentifier("frame-app")
            Group {
                if let sc = tv.screen {
                    ScreenView(run: sc.run, on: sc.live, driving: sc.driving == "you", radius: 0)
                        .frame(maxWidth: .infinity)
                        .onTapGesture { full = true }
                } else if !term.caption.isEmpty {
                    TerminalFace(caption: "", lines: term.lines, radius: 0)
                        .onTapGesture { full = true }
                } else {
                    PictureShimmer().aspectRatio(16 / 10, contentMode: .fit)
                }
            }
            .opacity(over ? 0.45 : 1)
            HStack(spacing: 8) {
                HStack(spacing: 7) {
                    if t?.inTurn == true, !over { PulseDot() }
                    Text(ScreenStrip.doing(tv, terminal: term.caption))
                        .font(.scaled(size: 15))
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("frame-caption")
                if t?.state == "working" {
                    circle("pip.enter", label: "Picture in Picture", id: "frame-pip", action: pip)
                }
                circle("arrow.up.left.and.arrow.down.right", label: "Full Screen", id: "frame-full") { full = true }
                    .coverScreen(isPresented: $full, thread: t?.id ?? "") {
                        if let sc = tv.screen {
                            FullScreen(run: sc.run, live: sc.live, caption: ScreenStrip.doing(tv, terminal: term.caption))
                        } else {
                            FullTerminal(lines: term.lines)
                        }
                    }
                circle("xmark", label: "Close", id: "frame-close", action: close)
            }
            .padding(.horizontal, 12)
            .frame(height: 48)
        }
        .background(Theme.bg2)
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .region("thread-frame")
    }

    private func circle(_ symbol: String, label: String, id: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Image(systemName: symbol).font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                .frame(width: 36, height: 36)
        }
        .buttonStyle(.plain)
        .glassEffect(.clear.interactive(), in: .circle)
        .accessibilityLabel(label)
        .accessibilityIdentifier(id)
    }
}

/// iPhone: the screen strip (design system 50) under the status line: the latest picture, where the agent is and what
/// it does, and the open circle. It keeps its 72 pt from the first moment: waiting for a computer, starting the
/// screen, working, waiting on you, failed or done. The whole strip opens the live frame.
struct ScreenStrip: View {
    let tv: ThreadView
    var queued = false
    let open: () -> Void

    var body: some View {
        let t = tv.thread
        let term = Feed.lastTerminal(tv)
        let machine = tv.runs.last?.machineName ?? ""
        let waiting = queued || (machine.isEmpty && tv.screen == nil && term.caption.isEmpty && t?.state == "working")
        let dim = ["needs_you", "failed"].contains(t?.state ?? "")
        let pulse = t?.inTurn == true && !waiting
        Button(action: open) {
            HStack(spacing: 12) {
                picture(term: term, waiting: waiting)
                    .frame(width: 90, height: 56)
                    .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                    .opacity(dim ? 0.35 : 1)
                VStack(alignment: .leading, spacing: 2) {
                    Text(waiting ? "Waiting for a computer" : tv.screen == nil && !term.caption.isEmpty ? "Terminal \u{00B7} \(machine)" : machine)
                        .font(.scaled(size: 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                        .minimumScaleFactor(0.8)
                        .accessibilityIdentifier("strip-where")
                    if !waiting {
                        HStack(spacing: 7) {
                            if pulse { PulseDot() }
                            Text(words(term: term.caption))
                                .font(.scaled(size: 16))
                                .foregroundStyle(Theme.text2)
                                .lineLimit(1)
                        }
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("strip-doing")
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Image(systemName: "arrow.up.left.and.arrow.down.right")
                    .font(.scaled(size: 18))
                    .foregroundStyle(Theme.text)
                    .frame(width: 36, height: 36)
                    .background(Circle().fill(Color.white.opacity(0.1)))
                    .padding(.trailing, 4)
            }
            .padding(8)
            .frame(height: 72)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.bg2))
            .contentShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        }
        .buttonStyle(.plain)
        .disabled(queued)
        .accessibilityLabel("Open the screen")
        .accessibilityIdentifier("open-screen")
        .region("screen-strip")
    }

    @ViewBuilder
    private func picture(term: (caption: String, lines: [String]), waiting: Bool) -> some View {
        if let sc = tv.screen {
            ScreenView(run: sc.run, on: sc.live, radius: 0, fill: true)
                .frame(width: 90, height: 56)
                .background(Theme.bg3)
                .allowsHitTesting(false)
        } else if !term.caption.isEmpty {
            VStack(alignment: .leading, spacing: 1) {
                ForEach(Array(term.lines.suffix(6).enumerated()), id: \.offset) { _, l in
                    Text(verbatim: l).font(.system(size: 5, design: .monospaced)).foregroundStyle(Theme.text2).lineLimit(1)
                }
            }
            .padding(6)
            .frame(width: 90, height: 56, alignment: .topLeading)
            .background(Theme.bg3)
            .accessibilityHidden(true)
        } else if waiting || tv.thread?.state != "working" {
            Theme.bg3
        } else {
            PictureShimmer()
        }
    }

    private func words(term: String) -> String {
        guard let t = tv.thread else { return "" }
        switch t.state {
        case "needs_you": return "Waiting"
        case "failed":
            let now = tv.plan.firstIndex(where: PlanCard.isNow).map { $0 + 1 } ?? Int(t.planNow)
            let total = tv.plan.isEmpty ? Int(t.planTotal) : tv.plan.count
            return total > 0 ? "Stopped at step \(max(now, 1)) of \(total)" : "Stopped"
        case "working", "paused":
            if tv.screen == nil, term.isEmpty, ScreenStrip.lastTool(tv) == nil { return "Starting the screen" }
            if ThreadWords.finished(t, plan: tv.plan), let last = ScreenStrip.lastTool(tv) { return Act.step(last) }
            return Self.doing(tv, terminal: term)
        default:
            if let last = ScreenStrip.lastTool(tv) { return Act.step(last) }
            return Self.doing(tv, terminal: term)
        }
    }

    /// What the agent does now: the screen's caption, the terminal's, the last tool call, or the plan's current step.
    static func doing(_ tv: ThreadView, terminal: String) -> String {
        if let c = tv.screen?.caption, !c.isEmpty { return c }
        if !terminal.isEmpty { return terminal }
        if let t = lastTool(tv) { return Act.step(t) }
        return tv.plan.first(where: PlanCard.isNow)?.text ?? tv.thread?.planStep ?? ""
    }

    static func lastTool(_ tv: ThreadView) -> ToolCall? {
        for row in Feed.rows(tv.items).reversed() {
            if case .tools(_, let list) = row, let t = list.last(where: { !$0.native.hasPrefix("mcp__") }) { return t }
        }
        return nil
    }
}

extension ThreadView {
    /// A thread page before its thread exists (New thread).
    static var empty: ThreadView {
        ThreadView(thread: nil, plan: [], items: [], runs: [], screen: nil, outputs: [], session: "", loaded: true)
    }
}

/// The 1.6 s opacity shimmer on a #2f2f33 block, where a picture will be.
struct PictureShimmer: View {
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var dim = false

    var body: some View {
        Theme.bg3
            .opacity(dim ? 0.45 : 1)
            .onAppear {
                guard !still else { return }
                withAnimation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true)) { dim = true }
            }
            .accessibilityHidden(true)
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
        StatusWords(finished ? .done : t.state == "working" ? .running : t.mark, Theme.timed(words, 16),
                    strong: t.state == "needs_you")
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
        .glassEffect(.regular, in: .circle)
        .accessibilityLabel("Back")
        .accessibilityIdentifier("thread-back")
    }
}

/// iPhone: New thread from the Overview's plus (design system 51): an empty thread page with the keyboard up. The
/// capsule reads "New thread", the status row stays empty and the strip waits for a computer. The first message starts
/// the thread in the project; its page then takes this one's place. Back with nothing typed leaves nothing behind.
struct NewThreadPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let project: String

    var body: some View {
        VStack(spacing: 0) {
            VStack(spacing: 6) {
                HStack(spacing: 8) {
                    BackCircle { nav.desk ? nav.back() : dismiss() }
                    Text("New thread").font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                        .padding(.horizontal, 15)
                        .frame(maxWidth: .infinity, minHeight: CGFloat(44).kit, maxHeight: CGFloat(44).kit, alignment: .leading)
                        .glassEffect(.regular, in: .capsule)
                        .accessibilityIdentifier("thread-capsule")
                    Color.clear.frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                }
                Color.clear.frame(height: 24)
            }
            .padding(.horizontal, Theme.S.edge)
            ScreenStrip(tv: ThreadView.empty, queued: true) {}
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 8)
            Spacer(minLength: 0)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .safeAreaBar(edge: .bottom) {
            Composer(placeholder: "Message thread", stream: "new-thread:\(project)") { text, _ in
                let r = await model.run(.threadSpawn(.with {
                    $0.project = project
                    $0.goal = text
                }))
                guard case .threadDetail(let d)? = r?.result else { return false }
                model.haptic(.send)
                nav.replaceTop(with: .thread(d.thread.id))
                return true
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        #if os(iOS)
        .toolbar(.hidden, for: .navigationBar)
        #endif
        .onAppear { nav.focusComposer += 1 }
        .region("new-thread-page")
    }
}

/// Mac and iPad: Details as the inspector column. iPhone shows them as a sheet over the thread page.
struct WideInspector<Inspector: View>: ViewModifier {
    let on: Bool
    let shown: Binding<Bool>
    @ViewBuilder let inspector: () -> Inspector

    func body(content: Content) -> some View {
        if on { content.inspector(isPresented: shown, content: inspector) } else { content }
    }
}

extension View {
    /// A full-screen cover on iPhone; on the Mac the thread's screen opens in its own window.
    @ViewBuilder
    func coverScreen(isPresented: Binding<Bool>, thread: String = "", @ViewBuilder content: @escaping () -> some View) -> some View {
        #if os(iOS)
        fullScreenCover(isPresented: isPresented, content: content)
        #else
        modifier(MacScreenOpener(isPresented: isPresented, thread: thread))
        #endif
    }
}

/// A thread's screen filling the display, to watch it; Take Over stays in the thread's menu.
struct FullScreen: View {
    @Environment(\.dismiss) private var dismiss
    let run: String
    let live: Bool
    let caption: String

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Theme.bg.ignoresSafeArea()
            ScreenView(run: run, on: live, caption: caption, radius: 0)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityIdentifier("full-screen-close")
                .padding(16)
        }
        .region("full-screen")
    }
}

/// A terminal frame at full screen: its lines over the page, closed with the xmark.
struct FullTerminal: View {
    @Environment(\.dismiss) private var dismiss
    let lines: [String]

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Theme.bg.ignoresSafeArea()
            TerminalFace(caption: "", lines: lines, radius: 0)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityIdentifier("full-screen-close")
                .padding(16)
        }
        .region("full-screen")
    }
}

/// The plan panel (design system 42): the capsule grown open, its header where the capsule's parts were, then one row
/// per step (done, now, to do). It closes with the X, a tap outside or a drag up.
struct PlanPanel: View {
    let thread: ThreadVm
    let steps: [StepVm]
    let count: String
    let glyph: Mark
    let glass: Namespace.ID
    let close: () -> Void

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 9) {
                MarkGlyph(mark: glyph)
                Text(thread.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 0)
                Text(verbatim: count).font(Theme.mono(15)).foregroundStyle(Theme.text3).padding(.trailing, 13 - 9)
                Button(action: close) {
                    Image(systemName: "xmark").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                        .frame(width: 44, height: 44)
                        .background(Circle().fill(Color.white.opacity(0.1)))
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Close plan")
                .accessibilityIdentifier("plan-close")
            }
            .padding(.leading, 23)
            .padding(.trailing, 8)
            .frame(height: 44)
            ScrollView {
                VStack(spacing: 0) {
                    ForEach(Array(steps.enumerated()), id: \.offset) { _, st in
                        PlanRow(step: st)
                    }
                }
                .padding(.top, 6)
                .padding(.bottom, 14)
            }
            .frame(height: min(CGFloat(steps.count), 8) * 46 + 20)
            .scrollBounceBehavior(.basedOnSize)
        }
        .glassEffect(.regular, in: RoundedRectangle(cornerRadius: 40, style: .continuous))
        .glassEffectID("plan", in: glass)
        .gesture(DragGesture(minimumDistance: 12).onEnded { if $0.translation.height < -30 { close() } })
        .accessibilityElement(children: .contain)
        .region("plan-panel")
    }
}

/// One step: a check on a light circle when done, the pulse dot now, a ring to do.
struct PlanRow: View {
    let step: StepVm
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var pulse = false

    var body: some View {
        let now = PlanCard.isNow(step)
        let done = step.state == "done"
        HStack(spacing: 12) {
            Group {
                if done {
                    Image(systemName: "checkmark").font(.scaled(size: 11, weight: .bold)).foregroundStyle(Theme.text2)
                        .frame(width: 20, height: 20)
                        .background(Circle().fill(Color.white.opacity(0.12)))
                } else if now {
                    Circle().fill(Theme.text).frame(width: 10, height: 10)
                        .background(Circle().stroke(Theme.text.opacity(pulse ? 0 : 0.5), lineWidth: 1.5)
                            .frame(width: pulse ? 22 : 10, height: pulse ? 22 : 10))
                } else {
                    Circle().strokeBorder(Theme.text3, lineWidth: 1.8).frame(width: 18, height: 18)
                }
            }
            .frame(width: 22)
            .transition(.opacity)
            Text(step.text)
                .font(.scaled(size: 19, weight: now ? .semibold : .regular))
                .foregroundStyle(now ? Theme.text : Theme.text2)
                .lineLimit(1)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 19)
        .frame(height: 46)
        .animation(.easeOut(duration: 0.2), value: step.state)
        .accessibilityElement(children: .combine)
        .accessibilityValue(done ? "Done" : now ? "Now" : "To do")
        .accessibilityIdentifier("plan-step")
        .onAppear {
            guard now, !still else { return }
            withAnimation(.easeOut(duration: 1.4).repeatForever(autoreverses: false)) { pulse = true }
        }
    }
}

/// iPhone: a thread's live screen floating over the app in a corner you drag it to; a tap opens the thread.
struct PipScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var corner = Alignment.topTrailing
    @State private var drag = CGSize.zero

    var body: some View {
        let tv = client.thread(id)
        let now = tv.plan.firstIndex(where: PlanCard.isNow)
        GeometryReader { g in
            VStack(alignment: .leading, spacing: 0) {
                if let sc = tv.screen {
                    ScreenView(run: sc.run, on: sc.live, radius: 0)
                } else {
                    Rectangle().fill(Theme.bg3).aspectRatio(16 / 10, contentMode: .fit)
                }
                HStack(spacing: 6) {
                    if tv.thread?.inTurn == true { PulseDot() }
                    Text(ScreenStrip.doing(tv, terminal: Feed.lastTerminal(tv).caption))
                        .font(.scaled(size: 15)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 0)
                    if let now {
                        Text(verbatim: "\(now + 1)/\(tv.plan.count)").font(Theme.mono(13)).foregroundStyle(Theme.text3)
                    }
                }
                .padding(.horizontal, 10)
                .frame(height: 36)
                .background(Theme.bg2)
            }
            .frame(width: 176)
            .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("pip")
            .shadow(color: .black.opacity(0.4), radius: 16, y: 6)
            .offset(drag)
            .onTapGesture { nav.open(.thread(id)) }
            .gesture(
                DragGesture()
                    .onChanged { drag = $0.translation }
                    .onEnded { e in
                        let start = point(corner, g.size)
                        let end = CGPoint(x: start.x + e.predictedEndTranslation.width, y: start.y + e.predictedEndTranslation.height)
                        withAnimation(.spring(duration: 0.35)) {
                            corner = Alignment(horizontal: end.x < g.size.width / 2 ? .leading : .trailing,
                                               vertical: end.y < g.size.height / 2 ? .top : .bottom)
                            drag = .zero
                        }
                    }
            )
            .contextMenu {
                Button("Close", systemImage: "xmark") { nav.pip = nil }
            }
            .padding(.horizontal, 14)
            .padding(.top, 60)
            .padding(.bottom, 100)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: corner)
        }
        .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
    }

    private func point(_ a: Alignment, _ size: CGSize) -> CGPoint {
        CGPoint(x: a.horizontal == .leading ? 0 : size.width, y: a.vertical == .top ? 0 : size.height)
    }
}

/// Clear glass, only over a live screen: Pause and Take Over.
struct ClearGlass: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.scaled(size: 14, weight: .semibold))
            .foregroundStyle(Color.white)
            .padding(.horizontal, 14)
            .frame(height: 36)
            .glassEffect(.clear.interactive(), in: .capsule)
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
    }
}

struct ThreadInspector: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let tv: ThreadView
    let id: String

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if nav.compact { sheetHeader }
                if !nav.compact { ThreadScreenFace(tv: tv) }
                controls
                DetailsGroup(tv: tv)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 14)
        }
        .scrollContentBackground(.hidden)
        .background {
            if !nav.compact { Theme.macInspector.ignoresSafeArea() }
        }
        .environment(\.groupFill, nav.compact ? Theme.bg3 : nil)
        #if os(iOS)
        .presentationBackground(Theme.bg2)
        #endif
        .region("thread-inspector")
    }

    private var sheetHeader: some View {
        ZStack {
            Text("Details").font(Theme.F.headline)
            HStack {
                Button { nav.inspector = false } label: {
                    Image(systemName: "xmark").font(.scaled(size: 17, weight: .semibold)).frame(width: 44, height: 44)
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .circle)
                .accessibilityLabel("Close")
                Spacer()
            }
        }
        .padding(.bottom, 4)
    }

    @ViewBuilder
    private var controls: some View {
        if let t = tv.thread {
            HStack(spacing: 8) {
                if tv.screen?.live == true {
                    Button { nav.open(.takeover(t.id)) } label: { Text("Take Over").frame(maxWidth: .infinity) }
                        .buttonStyle(.pillPrimary)
                        .accessibilityIdentifier("take-over")
                }
                if t.state == "paused" {
                    Button { act(t.id, "resume") } label: { Text("Resume").frame(maxWidth: .infinity) }
                        .buttonStyle(.pill).accessibilityIdentifier("resume")
                } else if t.state == "working", t.active {
                    Button { act(t.id, "pause") } label: { Text("Pause").frame(maxWidth: .infinity) }
                        .buttonStyle(.pill).accessibilityIdentifier("pause")
                }
            }
        }
    }

    private func act(_ thread: String, _ action: String) {
        Task {
            await model.run(.threadAct(.with {
                $0.thread = thread
                $0.action = action
            }))
        }
    }
}

struct DetailsGroup: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let tv: ThreadView

    private static let inboundWord = ["accept": "Accept", "ask": "Ask", "refuse": "Refuse"]

    var body: some View {
        if let t = tv.thread {
            let env = t.needsEnv.isEmpty ? "dev" : t.needsEnv
            let inherited = model.settings?.envInbound[env].flatMap { $0.isEmpty ? nil : $0 } ?? (env == "prod" ? "ask" : "accept")
            let last = tv.runs.last
            let current = t.model.isEmpty ? (last?.model ?? "") : t.model
            Group2(head: nav.compact ? nil : "Details") {
                Cell("Running on", value: last?.machineName ?? "—")
                if let moved = moved() {
                    Sep()
                    Cell("Moved from \(moved.0) to \(moved.1)").accessibilityIdentifier("moved")
                }
                Sep()
                Cell("Agent", value: Fmt.harness(t.harness))
                Sep()
                ModelCell(harness: t.harness, selected: current, retired: true) { m in
                    Task { await model.run(.threadSetModel(.with { $0.thread = t.id; $0.model = m })) }
                }
                Sep()
                Cell("State", value: stateWord(t))
                Sep()
                Cell(label: "Thread messages") {
                    Picker("Thread messages", selection: Binding(get: { t.inbound }, set: { v in
                        Task { await model.run(.threadSetInbound(.with { $0.thread = t.id; $0.inbound = v })) }
                    })) {
                        Text("\(Self.inboundWord[inherited] ?? inherited) · \(Fmt.env(env))").tag("")
                        ForEach(["accept", "ask", "refuse"], id: \.self) { Text(Self.inboundWord[$0] ?? $0).tag($0) }
                    }
                    .labelsHidden()
                    .pickerStyle(.menu)
                    .fixedSize()
                    .accessibilityIdentifier("inbound")
                }
            }
            .region("details")
            if !tv.runs.isEmpty {
                Group2(head: "Runs") {
                    ForEach(Array(tv.runs.enumerated()), id: \.element.id) { i, r in
                        if i > 0 { Sep() }
                        Cell(r.machineName, sub: "\(Fmt.clock(r.startedMs)) – \(r.endedMs > 0 ? Fmt.clock(r.endedMs) : "now")")
                    }
                }
            }
        }
    }

    private func stateWord(_ t: ThreadVm) -> String {
        switch t.state {
        case "working": return t.active ? "Working" : "Idle"
        case "needs_you": return "Needs you"
        case "review_ready": return "Review ready"
        case "done": return "Done"
        case "failed": return "Failed"
        case "paused": return "Paused"
        default: return t.state.capitalized
        }
    }

    private func moved() -> (String, String)? {
        let names = tv.runs.map(\.machineName)
        for i in stride(from: names.count - 1, to: 0, by: -1) where !names[i].isEmpty && !names[i - 1].isEmpty && names[i] != names[i - 1] {
            return (names[i - 1], names[i])
        }
        return nil
    }
}

/// You drive a thread's screen: the Control view on its agent's desktop; the agent waits until you hand it back.
struct TakeoverScreen: View {
    @Environment(Client.self) private var client
    let id: String

    var body: some View {
        let run = client.thread(id).screen?.run ?? ""
        ControlScreen(desktop: Client.runKey(run))
            .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
    }
}

/// A thread while it loads: the screen card, the checklist card, then conversation lines.
/// The live screen's place before its first frame: the tile at 16:10, its opacity breathing over 1.6 s.
struct FrameSkeleton: View {
    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var dim = false

    var body: some View {
        RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous)
            .fill(Color.white.opacity(0.08))
            .aspectRatio(16 / 10, contentMode: .fit)
            .opacity(dim ? 0.4 : 1)
            .onAppear {
                guard !reduce else { return }
                withAnimation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true)) { dim = true }
            }
            .accessibilityHidden(true)
            .region("frame-skeleton")
    }
}

struct ThreadSkeleton: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: nav.compact ? 10 : 18) {
                if nav.compact {
                    SkeletonBlock(radius: 22).frame(maxWidth: .infinity).frame(height: 72)
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach([190, 150, 210, 170], id: \.self) { w in
                            HStack(spacing: 8) {
                                SkeletonBar(width: 40).frame(width: 52, alignment: .leading)
                                SkeletonBlock(radius: 9).frame(width: 18, height: 18).frame(width: 22)
                                SkeletonBar(width: CGFloat(w))
                            }
                            .padding(.horizontal, 10)
                            .frame(height: 44)
                        }
                    }
                } else {
                    GhostWindow().frame(maxWidth: .infinity).aspectRatio(16 / 10, contentMode: .fit)
                    VStack(alignment: .leading, spacing: 12) {
                        ForEach([170, 210, 140], id: \.self) { w in
                            HStack(spacing: 10) {
                                SkeletonBlock(radius: 9).frame(width: 18, height: 18)
                                SkeletonBar(width: CGFloat(w))
                            }
                        }
                    }
                    .padding(16)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
                    VStack(alignment: .leading, spacing: 8) {
                        SkeletonBar(width: 280)
                        SkeletonBar(width: 250)
                        SkeletonBar(width: 120)
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 8)
        }
    }
}

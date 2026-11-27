import ClientKit
import CoreFFI
import SwiftUI

/// iPhone: a thread as a sheet over the page you were on, with its own stack for the plan and Take Over.
struct ThreadSheet: View {
    @Environment(Nav.self) private var nav
    let id: String

    var body: some View {
        @Bindable var nav = nav
        NavigationStack(path: $nav.threadPath) {
            ThreadScreen(id: id)
                .navigationDestination(for: Route.self) { RouteView(route: $0) }
        }
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .sheet(item: Binding(get: { nav.approval.map(SheetKey.init) }, set: { nav.approval = $0?.id })) { k in
            ApprovalSheet(id: k.id)
        }
        .region("thread-sheet")
    }
}

/// A thread: its screen, the plan, its steps and messages, Take Over and Pause, and Details. iPhone: a sheet with the
/// status line, the live frame and the plan bar over the steps (design system, Thread).
struct ThreadScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var planVisible = true
    @State private var newThread = false

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let project = t?.project ?? ""
        let live = ThreadLive(thread: t, plan: tv.plan, machine: tv.runs.last?.machineName ?? "",
                              retry: { Task { await act("retry", undo: false) } }, log: { nav.inspector = true })
        VStack(spacing: 0) {
            if nav.compact, tv.loaded, let t {
                VStack(spacing: 10) {
                    Button { nav.inspector = true } label: {
                        StatusWords(t.mark, statusLine(t, machine: tv.runs.last?.machineName ?? ""))
                            .frame(maxWidth: .infinity, minHeight: 22)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("thread-status")
                    ThreadFrame(tv: tv)
                        .fixedSize(horizontal: false, vertical: true)
                    if !tv.plan.isEmpty {
                        PlanBar(steps: tv.plan) { nav.open(.plan(id)) }
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, -2)
                .padding(.bottom, 4)
            }
            Loading(ready: tv.loaded, failed: client.loadFailure("this thread", loaded: tv.loaded, model: model)) {
                FeedScroll(last: "\(tv.items.count):\(tv.items.last?.hashValue ?? 0):\(t?.state ?? ""):\(t?.active ?? false)", top: true, fade: nav.compact) {
                    if !nav.compact, !tv.plan.isEmpty {
                        PlanCard(steps: tv.plan, failed: t?.state == "failed", needsYou: t?.state == "needs_you")
                            .id("plan")
                            .onScrollVisibilityChange(threshold: 0.05) { planVisible = $0 }
                    }
                    FeedView(items: tv.items, stream: Streams.thread(id), project: project, inThread: true, live: live)
                } header: { proxy in
                    if !nav.compact, !planVisible, let now = tv.plan.firstIndex(where: PlanCard.isNow) {
                        Button {
                            withAnimation(.spring(duration: 0.4)) { proxy.scrollTo("plan", anchor: .top) }
                        } label: {
                            ActivityCapsule(text: tv.plan[now].text, count: "\(now + 1)/\(tv.plan.count)",
                                            spinning: t?.inTurn ?? false)
                        }
                        .buttonStyle(.plain)
                        .transition(.opacity.combined(with: .scale(scale: 0.95)))
                        .accessibilityIdentifier("plan-capsule")
                    }
                }
                .animation(.easeOut(duration: 0.2), value: planVisible)
                .region("thread-feed")
            } skeleton: {
                ThreadSkeleton()
            }
            .safeAreaBar(edge: .bottom) {
                VStack(spacing: 0) {
                    if nav.compact { ConnectionCapsule().padding(.bottom, 8) }
                    if let t, t.state == "needs_you", !t.signIn.isEmpty {
                        OpenSignIn(thread: t).padding(.top, 6)
                    }
                    Composer(placeholder: nav.compact ? "Message thread" : "Message",
                             project: nav.compact && !project.isEmpty ? project : nil, active: t?.inTurn ?? false, stop: { model.haptic(.stop); await act("stop", undo: false) }) { text in
                        let ok = await model.run(.threadSend(.with {
                            $0.thread = id
                            $0.text = text
                        })) != nil
                        if ok { model.haptic(.send) }
                        return ok
                    }
                }
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(t?.title ?? "")
        .inlineTitle()
        .connectionCapsule(!nav.compact)
        .toolbar {
            if nav.compact {
                ToolbarItem(placement: .cancellationAction) {
                    Button { nav.threadSheet = nil } label: { Image(systemName: "xmark") }
                        .accessibilityLabel("Close")
                        .accessibilityIdentifier("thread-close")
                }
                if let t {
                    ToolbarItem(placement: .primaryAction) { phoneMenu(t, live: tv.screen?.live == true) }
                }
            }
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
        .inspector(isPresented: Binding(get: { nav.inspector }, set: { nav.inspector = $0 })) {
            ThreadInspector(tv: tv, id: id)
                .navBackground(nav.compact ? Theme.bg2 : Theme.macInspector)
                .inspectorColumnWidth(min: 300, ideal: 320, max: 420)
                .presentationDetents([.medium, .large])
        }
        .sheet(isPresented: $newThread) { NewThreadSheet(from: id) }
        .onAppear { if nav.compact { nav.inspector = false } }
        .onChange(of: t?.state) { was, now in
            guard was != nil, tv.loaded else { return }
            if now == "needs_you" { model.haptic(.warning) } else if now == "failed" { model.haptic(.error) }
        }
        .onChange(of: t?.inTurn) { was, now in if was == true, now == false, t?.state != "failed" { model.haptic(.turnDone) } }
        .task(id: id) {
            var streams = [Streams.thread(id), Streams.fleet]
            if !project.isEmpty { streams.append(Streams.chat(project)) }
            await client.watching(streams)
        }
    }

    /// iPhone: Take Over and Pause, then New Thread and Details, then Resolve and Stop.
    private func phoneMenu(_ t: ThreadVm, live: Bool) -> some View {
        Menu {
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
            Section {
                Button("New Thread", systemImage: "plus") { newThread = true }
                    .accessibilityIdentifier("new-thread")
                Button("Details", systemImage: "info.circle") { nav.inspector = true }
                    .accessibilityIdentifier("toggle-details")
                #if os(iOS)
                Button(Follows.shared.ids.contains(id) ? "Stop Following" : "Follow on Lock Screen", systemImage: "bell") {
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
            Image(systemName: "ellipsis")
        }
        .accessibilityLabel("More")
        .accessibilityIdentifier("thread-more")
    }

    /// "■ Needs you · linux-02 · Claude Sonnet 5": the state, where it runs and which model; a thread that needs you
    /// says so in text color.
    private func statusLine(_ t: ThreadVm, machine: String) -> Text {
        if client.fleet().desktops.contains(where: { $0.thread == t.id && $0.driver == "you" }) {
            return Text("Waiting for you to hand back")
        }
        let state = ["working": t.inTurn ? "Working" : "Waiting", "needs_you": "Needs you", "done": "Done", "review_ready": "Review ready",
                     "failed": "Failed", "paused": "Paused"][t.state] ?? t.state
        let rest = [machine, t.model.isEmpty ? Fmt.harness(t.harness) : Fmt.model(t.model)].filter { !$0.isEmpty }
        let head = t.state == "needs_you" ? Text(state).foregroundStyle(Theme.text).fontWeight(.semibold) : Text(state)
        return rest.isEmpty ? head : Text("\(head) \u{00B7} \(rest.joined(separator: " \u{00B7} "))")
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

/// iPhone: the thread's screen as the frame itself, radius 14, over a 48 pt bar: what it does now, then picture in
/// picture and full screen. A code thread shows its last terminal lines in the same frame.
struct ThreadFrame: View {
    @Environment(Nav.self) private var nav
    let tv: ThreadView
    @State private var full = false

    var body: some View {
        let t = tv.thread
        let term = Feed.lastTerminal(tv)
        let over = ["failed", "done", "review_ready"].contains(t?.state ?? "")
        if tv.screen != nil || !term.caption.isEmpty {
            VStack(spacing: 0) {
                Group {
                    if let sc = tv.screen {
                        ScreenView(run: sc.run, on: sc.live, driving: sc.driving == "you", radius: 0)
                            .frame(maxWidth: .infinity)
                            .onTapGesture { full = true }
                    } else {
                        TerminalFace(caption: "", lines: term.lines, radius: 0)
                    }
                }
                .opacity(over ? 0.45 : 1)
                HStack(spacing: 8) {
                    HStack(spacing: 7) {
                        if t?.inTurn == true, !over { Spinner(size: 12, line: 1.5) }
                        Text(caption(term.caption))
                            .font(.scaled(size: 15))
                            .foregroundStyle(Theme.text2)
                            .lineLimit(1)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("frame-caption")
                    if let sc = tv.screen, let t {
                        circle("pip", label: "Picture in Picture", id: "frame-pip") {
                            nav.pip = t.id
                            nav.threadSheet = nil
                        }
                        circle("arrow.up.left.and.arrow.down.right", label: "Full Screen", id: "frame-full") { full = true }
                            .coverScreen(isPresented: $full) { FullScreen(run: sc.run, live: sc.live, caption: caption(term.caption)) }
                    }
                }
                .padding(.horizontal, 12)
                .frame(height: 48)
                .background(Theme.bg2)
            }
            .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
            .region("thread-frame")
        } else if t?.state == "working" {
            FrameSkeleton()
        }
    }

    /// What the screen shows now: the screen's caption, the terminal's, or the plan's current step.
    private func caption(_ terminal: String) -> String {
        if let c = tv.screen?.caption, !c.isEmpty { return c }
        if !terminal.isEmpty { return terminal }
        return tv.plan.first(where: PlanCard.isNow)?.text ?? ""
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

extension View {
    /// A full-screen cover on iPhone; a sheet where there is none (Mac).
    @ViewBuilder
    func coverScreen(isPresented: Binding<Bool>, @ViewBuilder content: @escaping () -> some View) -> some View {
        #if os(iOS)
        fullScreenCover(isPresented: isPresented, content: content)
        #else
        sheet(isPresented: isPresented, content: content)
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

/// The plan bar (design system 23): a segment per step, the current step's title, "2 of 5" and a chevron that
/// pushes the whole plan.
struct PlanBar: View {
    let steps: [StepVm]
    let open: () -> Void
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var dim = false

    var body: some View {
        let now = steps.firstIndex(where: PlanCard.isNow)
        let i = now ?? (steps.allSatisfy { $0.state == "done" } ? steps.count - 1 : (steps.firstIndex { $0.state != "done" } ?? 0))
        Button(action: open) {
            VStack(alignment: .leading, spacing: 12) {
                HStack(spacing: 4) {
                    ForEach(Array(steps.enumerated()), id: \.offset) { k, st in
                        Capsule()
                            .fill(k == i && now != nil ? Theme.text : st.state == "done" ? Theme.text2 : Theme.bg4)
                            .frame(height: 4)
                            .opacity(k == i && now != nil && dim ? 0.45 : 1)
                    }
                }
                HStack(spacing: 10) {
                    Text(steps.indices.contains(i) ? steps[i].text : "")
                        .font(.scaled(size: 19, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    Text("\(Text(verbatim: "\(i + 1)").font(Theme.mono(16))) of \(Text(verbatim: "\(steps.count)").font(Theme.mono(16)))")
                        .font(.scaled(size: 16))
                        .foregroundStyle(Theme.text2)
                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                }
            }
            .padding(.horizontal, 16)
            .padding(.top, 12)
            .padding(.bottom, 14)
            .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
            .contentShape(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous))
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("plan-bar")
        .onAppear {
            guard !still else { return }
            withAnimation(.easeInOut(duration: 0.8).repeatForever(autoreverses: true)) { dim = true }
        }
    }
}

/// The whole plan, pushed from the plan bar: done, now, needs you and next.
struct PlanScreen: View {
    @Environment(Client.self) private var client
    let id: String

    var body: some View {
        let tv = client.thread(id)
        ScrollView {
            PlanCard(steps: tv.plan, failed: tv.thread?.state == "failed", needsYou: tv.thread?.state == "needs_you")
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 8)
        }
        .screen()
        .navigationTitle("Plan")
        .inlineTitle()
        .region("plan")
        .task(id: id) { await client.watching([Streams.thread(id)]) }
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
                    if tv.thread?.inTurn == true { Spinner(size: 10, line: 1.4) }
                    Text(tv.screen?.caption.isEmpty == false ? tv.screen!.caption : now.map { tv.plan[$0].text } ?? tv.thread?.title ?? "")
                        .font(.scaled(size: 13, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    Spacer(minLength: 0)
                    if let now {
                        Text(verbatim: "\(now + 1)/\(tv.plan.count)").font(Theme.mono(12)).foregroundStyle(Theme.text2)
                    }
                }
                .padding(.horizontal, 10)
                .frame(height: 30)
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
            let models = Fmt.modelsByProvider[t.provider] ?? []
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
                Cell(label: "Model") {
                    if models.isEmpty {
                        Text(Fmt.model(current))
                    } else {
                        Picker("Model", selection: Binding(get: { current }, set: { m in
                            Task { await model.run(.threadSetModel(.with { $0.thread = t.id; $0.model = m })) }
                        })) {
                            ForEach(Array(Set([current] + models)).filter { !$0.isEmpty }.sorted(), id: \.self) {
                                Text(Fmt.model($0)).tag($0)
                            }
                        }
                        .labelsHidden()
                        .pickerStyle(.menu)
                        .fixedSize()
                        .accessibilityIdentifier("model")
                    }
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
                    SkeletonBar(width: 220).frame(maxWidth: .infinity)
                    VStack(spacing: 0) {
                        GhostWindow().frame(maxWidth: .infinity).aspectRatio(16 / 10, contentMode: .fit)
                        HStack { SkeletonBar(width: 150); Spacer() }.padding(.horizontal, 12).frame(height: 48).background(Theme.bg2)
                    }
                    .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                    VStack(alignment: .leading, spacing: 14) {
                        HStack(spacing: 4) { ForEach(0..<5, id: \.self) { _ in Capsule().fill(Theme.bg4).frame(height: 4) } }
                        SkeletonBar(size: .title, width: 200)
                    }
                    .padding(.horizontal, 16).padding(.top, 12).padding(.bottom, 14)
                    .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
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

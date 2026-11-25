import ClientKit
import CoreFFI
import SwiftUI

/// A thread: checklist, conversation with folded tool calls, live screen with Take Over and Pause, and Details.
struct ThreadScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var planVisible = true

    var body: some View {
        let tv = client.thread(id)
        let t = tv.thread
        let project = t?.project ?? ""
        let live = ThreadLive(thread: t, plan: tv.plan, machine: tv.runs.last?.machineName ?? "",
                              retry: { Task { await act("retry", undo: false) } }, log: { nav.inspector = true })
        VStack(spacing: 0) {
            if nav.compact, tv.loaded, let t {
                VStack(spacing: 12) {
                    Button { nav.inspector = true } label: {
                        StatusWords(t.mark, statusLine(t, machine: tv.runs.last?.machineName ?? ""))
                            .frame(minHeight: 22)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("thread-status")
                    ThreadScreenFace(tv: tv, card: true)
                        .fixedSize(horizontal: false, vertical: true)
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 4)
                .padding(.bottom, 4)
            }
            Loading(ready: tv.loaded, failed: client.loadFailure("this thread", loaded: tv.loaded, model: model)) {
                FeedScroll(last: "\(tv.items.count):\(tv.items.last?.hashValue ?? 0):\(t?.state ?? ""):\(t?.active ?? false)", top: true) {
                    if !tv.plan.isEmpty {
                        PlanCard(steps: tv.plan, failed: t?.state == "failed", needsYou: t?.state == "needs_you")
                            .padding(.top, nav.compact ? 14 : 0)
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
                    if let t, t.state == "needs_you", !t.signIn.isEmpty {
                        OpenSignIn(thread: t).padding(.top, 6)
                    }
                    Composer(project: nav.compact && !project.isEmpty ? project : nil, active: t?.inTurn ?? false, stop: { model.haptic(.stop); await act("stop", undo: false) }) { text in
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
        .connectionUnderBar()
        .toolbar {
            if nav.compact, let t {
                ToolbarItem(placement: .principal) {
                    Button { nav.inspector = true } label: {
                        Text(t.title).font(Theme.F.name).lineLimit(1).padding(.horizontal, 14).frame(height: 36)
                    }
                    .buttonStyle(.plain)
                    .glassEffect(.regular.interactive(), in: .capsule)
                    .frame(maxWidth: 230)
                    .accessibilityIdentifier("thread-title-capsule")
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
                if let t {
                    Menu {
                        if nav.compact {
                            Button("Details", systemImage: "info.circle") { nav.inspector = true }
                                .accessibilityIdentifier("toggle-details")
                        }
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
        .onAppear { if nav.compact { nav.inspector = false } }
        .onChange(of: t?.state) { was, now in
            guard was != nil, tv.loaded else { return }
            if now == "needs_you" { model.haptic(.warning) } else if now == "failed" { model.haptic(.error) }
        }
        .onChange(of: t?.inTurn) { was, now in if was == true, now == false, t?.state != "failed" { model.haptic(.turnDone) } }
        .task(id: id) {
            var streams = [Streams.thread(id)]
            if !project.isEmpty { streams.append(Streams.chat(project)) }
            await client.watching(streams)
        }
    }

    /// "Working · mac-studio · Claude Sonnet 5": the state, where it runs and which model.
    private func statusLine(_ t: ThreadVm, machine: String) -> String {
        let state = ["working": t.inTurn ? "Working" : "Waiting", "needs_you": "Needs you", "done": "Done", "review_ready": "Review ready",
                     "failed": "Failed", "paused": "Paused"][t.state] ?? t.state
        return [state, machine, t.model.isEmpty ? Fmt.harness(t.harness) : Fmt.model(t.model)].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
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
        let project = tv.thread?.project ?? ""
        let kids = project.isEmpty ? [] : client.threads(project).filter { $0.parent == id }
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if nav.compact { sheetHeader }
                if !nav.compact { ThreadScreenFace(tv: tv) }
                controls
                if !kids.isEmpty {
                    Header(text: "Sub-agents")
                    LazyVGrid(columns: [GridItem(.flexible(), spacing: 10), GridItem(.flexible())], spacing: 10) {
                        ForEach(kids) { ThreadCard(thread: $0) }
                    }
                }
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

/// You drive the screen; the agent waits until you hand it back.
struct TakeoverScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String

    var body: some View {
        let tv = client.thread(id)
        let run = tv.screen?.run ?? ""
        VStack {
            if !run.isEmpty {
                ScreenView(run: run, on: true, liveBadge: true, driving: true, radius: Theme.R.card) { e in
                    Task {
                        await model.run(.screenInput(.with {
                            $0.run = run
                            $0.action = e.action
                            $0.x = Int32(e.x)
                            $0.y = Int32(e.y)
                            $0.text = e.text
                            $0.dy = Int32(e.dy)
                        }))
                    }
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, Theme.mac ? 24 : 8)
        .padding(.top, 4)
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(Theme.mac ? tv.thread?.title ?? "" : "")
        .inlineTitle()
        .navigationBarBackButtonHidden()
        .toolbar {
            ToolbarItem(placement: .navigation) {
                Button("Hand Back") { Task { await handBack(run) } }
                    .buttonStyle(.pillPrimary)
                    .accessibilityIdentifier("hand-back")
            }
            ToolbarItem(placement: .primaryAction) {
                Button {
                    Task {
                        await model.run(.threadAct(.with { $0.thread = id; $0.action = "pause" }))
                        await handBack(run)
                    }
                } label: { Image(systemName: "pause.fill") }
                    .accessibilityLabel("Pause")
            }
        }
        .task(id: run) {
            guard !run.isEmpty else { return }
            await model.run(.screenControl(.with { $0.run = run; $0.takeOver = true }))
        }
        .task(id: id) { await client.watching([Streams.thread(id)]) }
    }

    private func handBack(_ run: String) async {
        if !run.isEmpty { await model.run(.screenControl(.with { $0.run = run; $0.takeOver = false })) }
        nav.back()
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
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 18) {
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
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 8)
        }
    }
}

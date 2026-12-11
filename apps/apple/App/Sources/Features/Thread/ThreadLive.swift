import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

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
                        .accessibilityAddTraits(.isButton)
                } else if !term.caption.isEmpty {
                    TerminalFace(caption: "", lines: term.lines, radius: 0)
                        .onTapGesture { full = true }
                        .accessibilityAddTraits(.isButton)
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
                    .background(Circle().fill(Theme.overlay(0.1)))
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
            if tv.screen == nil, term.isEmpty, Self.lastTool(tv) == nil { return "Starting the screen" }
            if ThreadWords.finished(t, plan: tv.plan), let last = Self.lastTool(tv) { return Act.step(last) }
            return Self.doing(tv, terminal: term)
        default:
            if let last = Self.lastTool(tv) { return Act.step(last) }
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
            .shadow(color: Theme.shadow.opacity(0.4), radius: 16, y: 6)
            .offset(drag)
            .onTapGesture { nav.open(.thread(id)) }
            .gesture(
                DragGesture()
                    .onChanged { drag = $0.translation }
                    .onEnded { e in
                        let start = point(corner, g.size)
                        let end = CGPoint(x: start.x + e.predictedEndTranslation.width, y: start.y + e.predictedEndTranslation.height)
                        withAnimation(.spring(duration: 0.35)) {
                            corner = Alignment(
                                horizontal: end.x < g.size.width / 2 ? .leading : .trailing,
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

/// Clear glass, only over a live screen: Pause.
struct ClearGlass: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.scaled(size: 14, weight: .semibold))
            .foregroundStyle(Theme.onPicture)
            .padding(.horizontal, 14)
            .frame(height: 36)
            .glassEffect(.clear.interactive(), in: .capsule)
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
    }
}

/// A thread while it loads: the screen card, the checklist card, then conversation lines.
/// The live screen's place before its first frame: the tile at 16:10, its opacity breathing over 1.6 s.
struct FrameSkeleton: View {
    @Environment(\.accessibilityReduceMotion) private var reduce
    @State private var dim = false

    var body: some View {
        RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous)
            .fill(Theme.overlay(0.08))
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

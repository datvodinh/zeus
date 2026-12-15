import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A group's calls: the list on a rail, and each call's own page under one head (back, the title over its line,
/// close). The phone's sheet and the desk's popover both show it.
struct CallsPanel: View {
    @Environment(Client.self) private var client
    let entries: [CallEntry]
    let thread: String
    let focus: CallsFocus
    let inTurn: Bool
    let blocked: Bool
    let sheet: Bool
    let lookBack: ((StepRowVm) -> Void)?
    @State private var height: CGFloat = 0
    @FocusState private var keys: Bool

    var body: some View {
        let steps = Dictionary(client.steps(thread).rows.filter { !$0.call.isEmpty }.map { ($0.call, $0) }, uniquingKeysWith: { _, last in last })
        let page = entries.first { $0.id == focus.call }
        let live = CallLive(inTurn: inTurn, blocked: blocked)
        let running = inTurn && entries.contains { $0.call?.running == true }
        VStack(spacing: 0) {
            TimelineView(.periodic(from: .now, by: running ? 1 : 30)) { tl in
                let now = Int64(tl.date.timeIntervalSince1970 * 1000)
                CallsHead(
                    entries: entries, page: page, step: page.flatMap { steps[$0.id] }, live: live, now: now,
                    backs: page != nil && !alone, closes: sheet, back: { show(nil) }, close: { focus.close() })
            }
            .padding(.top, sheet ? 10 : 0)
            ScrollView {
                Group {
                    if let page {
                        CallPage(entry: page, step: steps[page.id], running: inTurn && page.call?.running == true)
                            .id(page.id)
                    } else {
                        list(steps, live, running)
                    }
                }
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    height = $0
                }
            }
            .scrollBounceBehavior(.basedOnSize)
            .frame(height: sheet ? nil : min(max(height, 60), 500))
        }
        .frame(maxHeight: sheet ? .infinity : nil, alignment: .top)
        .focusable(!sheet, interactions: .edit)
        .focusEffectDisabled()
        .focused($keys)
        .onKeyPress(.downArrow) { move(1) }
        .onKeyPress(.upArrow) { move(-1) }
        .onKeyPress(.return) { enter() }
        .onKeyPress(.rightArrow) { enter() }
        .onKeyPress(.leftArrow) { leave() }
        .onAppear { if !sheet { keys = true } }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("calls-panel")
    }

    /// The group opened on its one call: that page has no list to go back to.
    private var alone: Bool { focus.solo && entries.count <= 1 }

    private func list(_ steps: [String: StepRowVm], _ live: CallLive, _ running: Bool) -> some View {
        TimelineView(.periodic(from: .now, by: running ? 1 : 30)) { tl in
            VStack(spacing: 0) {
                ForEach(Array(entries.enumerated()), id: \.element.id) { n, e in
                    CallRow(
                        entry: e, step: steps[e.id], live: live, now: Int64(tl.date.timeIntervalSince1970 * 1000),
                        on: n == focus.selected, last: n == entries.count - 1
                    ) {
                        pick(e, steps[e.id])
                    }
                }
            }
            .padding(.horizontal, sheet ? 20 : 12)
            .padding(.top, 2)
            .padding(.bottom, sheet ? 28 : 10)
        }
    }

    /// A computer step's row shows the screen as it was instead of a page.
    private func pick(_ e: CallEntry, _ step: StepRowVm?) {
        if let step, step.kind == "computer", let lookBack {
            focus.close()
            lookBack(step)
        } else {
            show(e.id)
        }
    }

    private func show(_ call: String?) {
        withAnimation(.snappy(duration: 0.26)) {
            if call == nil { focus.selected = entries.firstIndex { $0.id == focus.call } ?? -1 }
            focus.call = call
        }
    }

    private func move(_ step: Int) -> KeyPress.Result {
        guard focus.call == nil, !entries.isEmpty else { return .ignored }
        let from = focus.selected < 0 ? (step > 0 ? -1 : 0) : focus.selected
        focus.selected = (from + step + entries.count) % entries.count
        return .handled
    }

    private func enter() -> KeyPress.Result {
        guard focus.call == nil, entries.indices.contains(focus.selected) else { return .ignored }
        let e = entries[focus.selected]
        pick(e, client.steps(thread).rows.first { $0.call == e.id })
        return .handled
    }

    private func leave() -> KeyPress.Result {
        guard focus.call != nil, !alone else { return .ignored }
        show(nil)
        return .handled
    }
}

/// Whether a turn runs in the thread, and whether it waits on you: a call in flight is then held, not running.
struct CallLive {
    var inTurn = false
    var blocked = false
}

/// The head of a group's panel: back on a call's page, the title over a line of times, and close on the sheet.
private struct CallsHead: View {
    let entries: [CallEntry]
    let page: CallEntry?
    let step: StepRowVm?
    let live: CallLive
    let now: Int64
    let backs: Bool
    let closes: Bool
    let back: () -> Void
    let close: () -> Void

    var body: some View {
        HStack(spacing: 8) {
            circle("chevron.left", "Back", "calls-back", on: backs, back)
            VStack(spacing: 0) {
                Text(title)
                    .font(.scaled(size: 17, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .accessibilityIdentifier("calls-title")
                sub.font(.scaled(size: 13)).foregroundStyle(Theme.text2).lineLimit(1).accessibilityIdentifier("calls-sub")
            }
            .frame(maxWidth: .infinity)
            circle("xmark", "Close", "calls-close", on: closes, close)
        }
        .padding(.horizontal, 14)
        .frame(height: 58)
    }

    @ViewBuilder
    private func circle(_ symbol: String, _ label: String, _ id: String, on: Bool, _ action: @escaping () -> Void) -> some View {
        if on {
            Button(action: action) {
                Image(systemName: symbol)
                    .font(.scaled(size: 16, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .frame(width: 44, height: 44)
                    .background(Circle().fill(Theme.overlay(0.08)))
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(label)
            .accessibilityIdentifier(id)
        } else {
            Color.clear.frame(width: 44, height: 44)
        }
    }

    private var title: String {
        guard let page else { return CallWords.line(entries.map(\.words), inTurn: false, blocked: false)?.words ?? "" }
        return CallRow.title(page, step, running: live.inTurn && page.call?.running == true)
    }

    /// The line under the title: the group's times and what still runs or failed, or one call's time and how long.
    private var sub: Text {
        let dot = " \u{00B7} "
        guard let page else {
            let first = Fmt.clock(entries.first?.tsMs ?? 0)
            let last = Fmt.clock(entries.last?.tsMs ?? 0)
            let line = CallWords.line(entries.map(\.words), inTurn: live.inTurn, blocked: live.blocked)
            var out = Text(verbatim: first == last ? first : "\(first) \u{2013} \(last)")
            if line?.running == true { out = Text("\(out)\(Text(verbatim: dot))Running") }
            if let failed = line?.failed, !failed.isEmpty {
                out = Text("\(out)\(Text(verbatim: dot))\(Text(failed).foregroundStyle(Theme.danger))")
            }
            return out
        }
        guard let tool = page.call else { return Text(verbatim: Fmt.clock(page.tsMs)) }
        if live.inTurn, tool.running { return Text(verbatim: "Running\(dot)\(CallWords.clock(now - tool.tsMs))") }
        let took = step.map { $0.atMs > tool.tsMs ? dot + CallWords.duration($0.atMs - tool.tsMs) : "" } ?? ""
        let when = Text(verbatim: Fmt.clock(tool.tsMs) + took)
        guard tool.fact.failed || step?.status == "failed" else { return when }
        let exit = tool.exitCode != 0 ? "\(dot)exit \(tool.exitCode)" : ""
        return Text("\(Text(verbatim: "Failed\(exit)").foregroundStyle(Theme.danger))\(Text(verbatim: dot))\(when)")
    }
}

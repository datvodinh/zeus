import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// A message you can act on (design system 45): its stream and id, its text, whether you wrote it, and who a reply to it
/// names ("Reply to Fix currency").
struct MessageRef: Equatable, Identifiable {
    let stream: String
    let id: String
    let text: String
    let mine: Bool
    let author: String
    let project: String
}

/// What the hold menu, the input bar and the forward sheet share: the held message, the one being edited or replied
/// to, and the deletes waiting out their five seconds of Undo (design system 45 to 48).
@MainActor
@Observable
final class MessageActions {
    static let shared = MessageActions()
    nonisolated static let reactions = ["👍", "❤️", "⚠️", "🎉", "👀"]

    var held: MessageRef?
    var heldFrame = CGRect.zero
    var heldIn = ""
    var heldMarks: MarksVm?
    var editing: MessageRef?
    var replying: MessageRef?
    var forwarding: MessageRef?
    private(set) var deleting: Set<String> = []
    private(set) var deleted: Set<String> = []
    @ObservationIgnored private var timers: [String: Task<Void, Never>] = [:]

    func hold(_ m: MessageRef, frame: CGRect, marks: MarksVm?, in layer: String) {
        heldFrame = frame
        heldMarks = marks
        heldIn = layer
        withAnimation(.spring(duration: 0.25)) { held = m }
    }

    func release() {
        withAnimation(.spring(duration: 0.25)) { held = nil }
    }

    func react(_ m: MessageRef, _ emoji: String, on: Bool, model: AppModel) {
        Task {
            await model.run(
                .messageReact(
                    .with {
                        $0.stream = m.stream
                        $0.message = m.id
                        $0.emoji = emoji
                        $0.on = on
                    }))
        }
    }

    /// Hides the message at once and sends the delete after five seconds, unless Undo comes first.
    func delete(_ m: MessageRef, model: AppModel) {
        if editing?.id == m.id { editing = nil }
        if replying?.id == m.id { replying = nil }
        withAnimation(.easeOut(duration: 0.25)) { _ = deleting.insert(m.id) }
        timers[m.id]?.cancel()
        timers[m.id] = Task { [weak self] in
            try? await Task.sleep(for: .seconds(MessageActions.undoSeconds))
            guard !Task.isCancelled else { return }
            let ok =
                await model.run(
                    .messageDelete(
                        .with {
                            $0.stream = m.stream
                            $0.message = m.id
                        })) != nil
            self?.timers[m.id] = nil
            withAnimation(.easeOut(duration: 0.25)) {
                self?.deleting.remove(m.id)
                if ok { _ = self?.deleted.insert(m.id) }
            }
        }
    }

    /// Five seconds of Undo; UI tests stretch it (E2E_UNDO_SECONDS), since each test step takes about a second.
    nonisolated static var undoSeconds: Double {
        #if DEBUG
            if let s = ProcessInfo.processInfo.environment["E2E_UNDO_SECONDS"].flatMap(Double.init) { return s }
        #endif
        return 5
    }

    func undo(_ id: String) {
        timers[id]?.cancel()
        timers[id] = nil
        _ = withAnimation(.easeOut(duration: 0.25)) { deleting.remove(id) }
    }

    func edit(_ m: MessageRef) {
        replying = nil
        editing = m
    }

    func reply(_ m: MessageRef) {
        editing = nil
        replying = m
    }

    /// Saves an edit: nothing changes when the text is the same.
    func save(_ text: String, model: AppModel) async -> Bool {
        guard let m = editing else { return false }
        editing = nil
        guard text != m.text else { return true }
        return await model.run(
            .messageEdit(
                .with {
                    $0.stream = m.stream
                    $0.message = m.id
                    $0.text = text
                })) != nil
    }
}

extension MarksVm {
    func given(_ emoji: String) -> Bool { reactions.contains { $0.emoji == emoji && $0.by == "human" } }

    struct Chip: Hashable {
        let emoji: String
        let count: Int
        let mine: Bool
    }

    /// The five emoji in their fixed order, each with how many gave it and whether you did.
    var chips: [Chip] {
        MessageActions.reactions.compactMap { e in
            let n = reactions.filter { $0.emoji == e }.count
            return n == 0 ? nil : Chip(emoji: e, count: n, mine: given(e))
        }
    }

    var hasLine: Bool { editedMs > 0 || !forwardedTo.isEmpty || !forwardedFrom.isEmpty }
}

/// One reaction (design system 44): the emoji in its own color on a 28 pt capsule, a count above one, a lighter fill
/// when it is yours. Tapping yours takes it back.
struct ReactionChip: View {
    @Environment(AppModel.self) private var model
    let emoji: String
    let count: Int
    let mine: Bool
    let ref: MessageRef
    var ring: Color?

    var body: some View {
        Button {
            if mine { MessageActions.shared.react(ref, emoji, on: false, model: model) }
        } label: {
            HStack(spacing: 4) {
                Text(verbatim: emoji).font(.system(size: 16))
                if count > 1 { Text(verbatim: "\(count)").font(Theme.mono(13)).foregroundStyle(Theme.text2) }
            }
            .padding(.horizontal, 10)
            .frame(minWidth: 44)
            .frame(height: 28)
            .background(Capsule().fill(mine ? Theme.bg4 : Theme.bg3))
            .background { if let ring { Capsule().stroke(ring, lineWidth: 5) } }
        }
        .buttonStyle(.plain)
        .transition(.opacity.combined(with: .scale(scale: 0.9)))
        .accessibilityLabel(mine ? "\(emoji), yours" : emoji)
        .accessibilityIdentifier("reaction")
    }
}

struct ReactionRow: View {
    let marks: MarksVm
    let ref: MessageRef
    var ring: Color?

    var body: some View {
        HStack(spacing: 6) {
            ForEach(marks.chips, id: \.emoji) { c in
                ReactionChip(emoji: c.emoji, count: c.count, mine: c.mine, ref: ref, ring: ring)
            }
        }
        .animation(.easeOut(duration: 0.2), value: marks.chips.map(\.emoji))
    }
}

/// The line under a message (design system 46): "Edited", "Forwarded to **Fix currency**" with the hook, or
/// "Forwarded from project chat", with its reactions in front.
struct MarkLine: View {
    @Environment(Nav.self) private var nav
    let marks: MarksVm
    let ref: MessageRef
    var chips = true

    var body: some View {
        HStack(spacing: 8) {
            if chips, !marks.chips.isEmpty { ReactionRow(marks: marks, ref: ref) }
            if marks.editedMs > 0 {
                Text("Edited")
                if !marks.forwardedTo.isEmpty || !marks.forwardedFrom.isEmpty { Text(verbatim: "\u{00B7}") }
            }
            if !marks.forwardedTo.isEmpty {
                Button {
                    nav.open(.thread(marks.forwardedTo))
                } label: {
                    HStack(spacing: 8) {
                        Text("Forwarded to \(Text(marks.forwardedToTitle).fontWeight(.semibold).foregroundStyle(Theme.text2))")
                            .lineLimit(1)
                        ConnectorCurve()
                            .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
                            .frame(width: 22, height: 14)
                            .scaleEffect(x: -1, y: 1)
                    }
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("forwarded-to")
            } else if !marks.forwardedFrom.isEmpty {
                Text("Forwarded from \(Text(marks.forwardedFromTitle.isEmpty ? "project chat" : marks.forwardedFromTitle).fontWeight(.semibold).foregroundStyle(Theme.text2))")
                    .lineLimit(1)
                    .accessibilityIdentifier("forwarded-from")
            }
        }
        .font(.scaled(size: 16))
        .foregroundStyle(Theme.text3)
        .frame(minHeight: 22)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("message-marks")
    }
}

/// A message you deleted, for five seconds: "Deleted · Undo" in its place.
struct DeletedLine: View {
    let id: String
    var leading = false

    var body: some View {
        HStack(spacing: 6) {
            Text("Deleted").foregroundStyle(Theme.text3)
            Text(verbatim: "\u{00B7}").foregroundStyle(Theme.text3)
            Button("Undo") { MessageActions.shared.undo(id) }
                .buttonStyle(.plain)
                .fontWeight(.semibold)
                .foregroundStyle(Theme.text)
                .accessibilityIdentifier("undo-delete")
        }
        .font(.scaled(size: 16))
        .frame(height: 22)
        .frame(maxWidth: .infinity, alignment: leading ? .leading : .trailing)
        .transition(.opacity)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("deleted-message")
    }
}

/// Between groups more than ten minutes apart: the clock time, centered.
struct TimeMark: View {
    let ts: Int64

    var body: some View {
        Text(verbatim: Fmt.mark(ts))
            .font(Theme.mono(14))
            .foregroundStyle(Theme.text3)
            .frame(maxWidth: .infinity)
            .frame(height: 18)
            .accessibilityIdentifier("time-mark")
    }
}

/// A post cut at six lines (design system 49): the ellipsis, then "More" on its own line; "Less" folds it again.
struct MoreText<Content: View>: View {
    /// False for a post too short to reach six lines at any text size: it is drawn once, with no second copy laid
    /// out to measure it.
    var long = true
    @ViewBuilder let content: (Int?) -> Content
    @State private var open = false
    @State private var cut: CGFloat = 0
    @State private var full: CGFloat = 0

    var body: some View {
        if long { measured } else { content(nil) }
    }

    private var measured: some View {
        VStack(alignment: .leading, spacing: 0) {
            content(open ? nil : 6)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    cut = $0
                }
                .background(alignment: .topLeading) {
                    content(nil)
                        .fixedSize(horizontal: false, vertical: true)
                        .hidden()
                        .onGeometryChange(for: CGFloat.self) {
                            $0.size.height
                        } action: {
                            full = $0
                        }
                        .accessibilityHidden(true)
                }
            if open || full > cut + 2 {
                Button(open ? "Less" : "More") {
                    withAnimation(.easeOut(duration: 0.2)) { open.toggle() }
                }
                .buttonStyle(.plain)
                .font(.scaled(size: 16, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .frame(height: 24)
                .accessibilityIdentifier(open ? "post-less" : "post-more")
            }
        }
    }
}

/// The words for a thread in lists: "2/5 · Prepare refunds" while it works, the question it asks, or its last line.
@MainActor
enum ThreadWords {
    static func sub(_ t: ThreadVm, question: String = "") -> String {
        if t.state == "needs_you" { return question.isEmpty ? t.stateLine : question }
        if t.state == "working", t.planTotal > 0 {
            let step = t.planStep.isEmpty ? t.stateLine : t.planStep
            return "\(t.planNow)/\(t.planTotal) \u{00B7} \(step)"
        }
        return t.stateLine
    }

    /// The thread page's status line (design system 22): the current step, never a duration.
    static func status(_ t: ThreadVm, machine: String, plan: [StepVm]) -> String {
        switch t.state {
        case "needs_you": return t.reason.isEmpty ? "Needs you" : t.reason
        case "failed":
            return (["Failed"] + [machine, t.model.isEmpty ? Fmt.harness(t.harness) : Fmt.model(t.model)].filter { !$0.isEmpty })
                .joined(separator: " \u{00B7} ")
        case "paused": return t.stateLine
        case "done", "review_ready": return t.stateLine
        default:
            if !t.planStep.isEmpty { return t.planStep }
            if let now = plan.first(where: PlanCard.isNow) { return now.text }
            if machine.isEmpty { return "Waiting for a computer" }
            if !t.active, !t.latest.isEmpty { return t.latest }
            return "Starting"
        }
    }

    /// A thread that has finished: done, or working with its plan complete and no turn running. Its status line reads
    /// "Done · 10:48", never "Starting".
    static func finished(_ t: ThreadVm, plan: [StepVm]) -> Bool {
        if ["done", "review_ready"].contains(t.state) { return true }
        guard t.state == "working", !t.active else { return false }
        if !plan.isEmpty { return plan.allSatisfy { $0.state == "done" } }
        return t.planTotal > 0 && t.planNow >= t.planTotal
    }
}

/// The hold menu's dim (black 40% in dark, 20% in light) over everything, with no blur, so the chat shows through the glass.
struct Dim: View {
    var body: some View {
        Theme.dim
    }
}

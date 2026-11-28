import ClientKit
import CoreFFI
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
            await model.run(.messageReact(.with {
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
            let ok = await model.run(.messageDelete(.with {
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
        return await model.run(.messageEdit(.with {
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
                Button { nav.open(.thread(marks.forwardedTo)) } label: {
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
        Text(verbatim: Fmt.clock(ts))
            .font(Theme.mono(14))
            .foregroundStyle(Theme.text3)
            .frame(maxWidth: .infinity)
            .frame(height: 18)
            .accessibilityIdentifier("time-mark")
    }
}

/// A post cut at six lines (design system 49): the ellipsis, then "More" on its own line; "Less" folds it again.
struct MoreText<Content: View>: View {
    @ViewBuilder let content: (Int?) -> Content
    @State private var open = false
    @State private var cut: CGFloat = 0
    @State private var full: CGFloat = 0

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            content(open ? nil : 6)
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { cut = $0 }
                .background(alignment: .topLeading) {
                    content(nil)
                        .fixedSize(horizontal: false, vertical: true)
                        .hidden()
                        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { full = $0 }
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

/// Lets a message be held for the hold menu: measures where it sits and lifts it on a long press.
struct Holdable: ViewModifier {
    @Environment(\.holdLayer) private var layer
    let ref: MessageRef?
    let marks: MarksVm?
    @State private var frame = CGRect.zero

    func body(content: Content) -> some View {
        if let ref {
            let actions = MessageActions.shared
            content
                .onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: {
                    frame = $0
                    if actions.held?.id == ref.id { actions.heldFrame = $0 }
                }
                .opacity(actions.held?.id == ref.id ? 0 : actions.editing?.id == ref.id ? 0.55 : 1)
                .simultaneousGesture(LongPressGesture(minimumDuration: 0.4).onEnded { _ in actions.hold(ref, frame: frame, marks: marks, in: layer) })
                #if os(iOS)
                .sensoryFeedback(.impact(weight: .medium), trigger: actions.held?.id == ref.id) { _, now in now }
                #endif
                .accessibilityAction(named: "Message actions") { actions.hold(ref, frame: frame, marks: marks, in: layer) }
        } else {
            content
        }
    }
}

extension View {
    func holdable(_ ref: MessageRef?, marks: MarksVm?) -> some View { modifier(Holdable(ref: ref, marks: marks)) }

    /// Messages that can be held here, and which layer draws their menu ("chat" or "thread").
    func holdHost(layer: String, project: String) -> some View {
        modifier(HoldHost(layer: layer, project: project))
    }

    /// Where a held message and its menu draw: over the whole window for the chat (nav row, status line and input bar
    /// included), over the whole sheet for a thread.
    func holdLayer(_ layer: String) -> some View { modifier(HoldLayer(layer: layer)) }
}

extension EnvironmentValues {
    @Entry var holdLayer = "chat"
}

/// Tells the messages under it where they are held, and hosts the forward sheet.
struct HoldHost: ViewModifier {
    let layer: String
    let project: String

    func body(content: Content) -> some View {
        let actions = MessageActions.shared
        content
            .environment(\.holdLayer, layer)
            .sheet(item: Binding(get: { actions.forwarding }, set: { actions.forwarding = $0 })) { m in
                ForwardSheet(ref: m, project: project)
            }
    }
}

/// Draws the held message over one dim with its menu (design system 45).
struct HoldLayer: ViewModifier {
    let layer: String

    func body(content: Content) -> some View {
        let actions = MessageActions.shared
        content.overlay {
            if let m = actions.held, actions.heldIn == layer {
                GeometryReader { g in
                    let origin = g.frame(in: .global).origin
                    HoldMenu(ref: m, frame: actions.heldFrame.offsetBy(dx: -origin.x, dy: -origin.y), marks: actions.heldMarks,
                             top: max(g.safeAreaInsets.top, 54))
                }
                .ignoresSafeArea()
                .transition(.opacity)
            }
        }
    }
}

struct HoldMenu: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let ref: MessageRef
    let frame: CGRect
    let marks: MarksVm?
    var top: CGFloat = 0

    private let width: CGFloat = 272

    var body: some View {
        GeometryReader { g in
            let rows = ref.mine ? 5 : 4
            let height = 60 + CGFloat(rows) * 52 + 6
            let above = frame.minY - 10 - height >= top + 8
            let below = frame.maxY + 10 + height <= g.size.height - 8
            let y: CGFloat = above ? frame.minY - 10 - height : below ? frame.maxY + 10 : max(8, g.size.height - height - 8)
            let x = ref.mine ? min(frame.maxX, g.size.width - 4) - width : max(4, frame.minX)
            ZStack(alignment: .topLeading) {
                Dim()
                    .ignoresSafeArea()
                    .contentShape(Rectangle())
                    .onTapGesture { MessageActions.shared.release() }
                    .accessibilityHidden(true)
                lifted
                    .frame(width: frame.width, height: frame.height, alignment: .topLeading)
                    .offset(x: frame.minX, y: frame.minY)
                    .allowsHitTesting(false)
                menu(flipped: !above)
                    .frame(width: width)
                    .offset(x: x, y: y)
            }
        }
        .region("hold-menu")
    }

    @ViewBuilder
    private var lifted: some View {
        if ref.mine {
            YouBubble(text: ref.text)
        } else {
            Text(Prose.plain(ref.text))
                .font(.scaled(size: 21))
                .lineSpacing(6)
                .foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2).padding(-12))
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
    }

    private func menu(flipped: Bool) -> some View {
        VStack(spacing: 0) {
            if flipped {
                emoji
                actions(reversed: true)
            } else {
                actions(reversed: false)
                emoji
            }
        }
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .glassEffect(.regular.tint(Theme.bg4.opacity(0.94)), in: RoundedRectangle(cornerRadius: 22, style: .continuous))
        .shadow(color: .black.opacity(0.5), radius: 20, y: 18)
        .transition(.scale(scale: 0.9, anchor: ref.mine ? .bottomTrailing : .bottomLeading).combined(with: .opacity))
    }

    private var emoji: some View {
        HStack(spacing: 0) {
            ForEach(MessageActions.reactions, id: \.self) { e in
                let given = marks?.given(e) ?? false
                Button {
                    MessageActions.shared.react(ref, e, on: !given, model: model)
                    MessageActions.shared.release()
                } label: {
                    Text(verbatim: e).font(.system(size: 30))
                        .frame(width: 44, height: 44)
                        .background { if given { Circle().fill(Theme.bg4).frame(width: 40, height: 40) } }
                }
                .buttonStyle(.plain)
                .frame(maxWidth: .infinity)
                .accessibilityLabel(given ? "Take back \(e)" : "React \(e)")
                .accessibilityIdentifier("react-\(MessageActions.reactions.firstIndex(of: e) ?? 0)")
            }
        }
        #if os(iOS)
        .sensoryFeedback(.selection, trigger: marks?.chips.map(\.emoji) ?? [])
        #endif
        .padding(.horizontal, 8)
        .frame(height: 60)
        .background(Color.black.opacity(0.16))
    }

    @ViewBuilder
    private func actions(reversed: Bool) -> some View {
        let all = rows
        let list = reversed ? Array(all.reversed()) : all
        ForEach(Array(list.enumerated()), id: \.offset) { _, r in
            if r.band {
                Color.black.opacity(0.22).frame(height: 6)
            } else {
                Button(role: r.destructive ? .destructive : nil) {
                    MessageActions.shared.release()
                    r.action()
                } label: {
                    HStack(spacing: 12) {
                        Image(systemName: r.glyph).font(.system(size: 20, weight: .regular)).imageScale(.medium).frame(width: 24)
                        Text(r.label).font(.scaled(size: 19))
                        Spacer(minLength: 0)
                    }
                    .foregroundStyle(r.destructive ? Theme.danger : Theme.text)
                    .padding(.leading, 16)
                    .frame(height: 52)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier(r.id)
            }
        }
    }

    private struct Row {
        var glyph = ""
        var label = ""
        var id = ""
        var destructive = false
        var band = false
        var action: () -> Void = {}
    }

    /// From the far end to the message: Delete, the band, Edit, Copy, Forward, Reply.
    private var rows: [Row] {
        let a = MessageActions.shared
        var out = [Row(glyph: "trash", label: "Delete", id: "message-delete", destructive: true) { a.delete(ref, model: model) }, Row(band: true)]
        if ref.mine { out.append(Row(glyph: "pencil", label: "Edit", id: "message-edit") { a.edit(ref); nav.focusComposer += 1 }) }
        out.append(Row(glyph: "document.on.document", label: "Copy", id: "message-copy") {
            #if os(iOS)
            UIPasteboard.general.string = Prose.plain(ref.text)
            #else
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(Prose.plain(ref.text), forType: .string)
            #endif
        })
        out.append(Row(glyph: "arrowshape.turn.up.right", label: "Forward", id: "message-forward") { a.forwarding = ref })
        out.append(Row(glyph: "arrowshape.turn.up.left", label: "Reply", id: "message-reply") { a.reply(ref); nav.focusComposer += 1 })
        return out
    }
}

/// Forward to (design system 48): New thread, the project's open threads, then the done ones behind "N more".
struct ForwardSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let ref: MessageRef
    let project: String
    @State private var more = false
    @State private var sent = false

    var body: some View {
        let ts = client.threads(project).sorted { $0.updatedMs > $1.updatedMs }
        let open = ts.filter { $0.state != "done" }
        let done = ts.filter { $0.state == "done" }
        ScrollView {
            VStack(spacing: 12) {
                ZStack {
                    Text("Forward to").font(.scaled(size: 17, weight: .semibold))
                    HStack {
                        Spacer()
                        RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                            .accessibilityIdentifier("forward-close")
                    }
                }
                .frame(height: 44)
                well {
                    Button { Task { await forward(thread: "", new: true) } } label: {
                        HStack {
                            Text("New thread").font(.scaled(size: 19))
                            Spacer()
                            Image(systemName: "plus").font(.scaled(size: 18)).foregroundStyle(Theme.text2)
                        }
                        .padding(.horizontal, 16)
                        .frame(height: 56)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("forward-new")
                }
                if !open.isEmpty {
                    well {
                        ForEach(Array(open.enumerated()), id: \.element.id) { i, t in
                            if i > 0 { Sep() }
                            row(t)
                        }
                    }
                }
                if let first = done.first {
                    well {
                        row(first)
                        if done.count > 1 {
                            Sep()
                            if more {
                                ForEach(Array(done.dropFirst().enumerated()), id: \.element.id) { i, t in
                                    if i > 0 { Sep() }
                                    row(t)
                                }
                            } else {
                                Button { withAnimation(.easeOut(duration: 0.2)) { more = true } } label: {
                                    Text("\(done.count - 1) more \u{203A}").font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                                        .frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 16).frame(height: 56)
                                        .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                            }
                        }
                    }
                }
            }
            .padding(.horizontal, 16)
            .padding(.top, 14)
            .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .presentationDetents([.medium, .large])
        .presentationDragIndicator(.visible)
        #if os(iOS)
        .sensoryFeedback(.success, trigger: sent)
        #endif
        .region("forward-sheet")
    }

    private func well(@ViewBuilder _ content: () -> some View) -> some View {
        VStack(spacing: 0, content: content)
            .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Color.white.opacity(0.07)))
    }

    private func row(_ t: ThreadVm) -> some View {
        let asks = t.state == "needs_you"
        return Button { Task { await forward(thread: t.id, new: false) } } label: {
            HStack(spacing: 12) {
                MarkGlyph(mark: t.mark == .none ? .running : t.mark)
                VStack(alignment: .leading, spacing: 2) {
                    Text(t.title).font(.scaled(size: 19, weight: asks ? .semibold : .regular)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(ThreadWords.sub(t)).font(.scaled(size: 16)).foregroundStyle(asks ? Theme.text : Theme.text2).lineLimit(1)
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .frame(height: 72)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("forward-thread")
    }

    private func forward(thread: String, new: Bool) async {
        let ok = await model.run(.messageForward(.with {
            $0.stream = ref.stream
            $0.message = ref.id
            $0.thread = thread
            $0.new = new
        })) != nil
        if ok {
            sent.toggle()
            dismiss()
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

    /// The thread sheet's status line (design system 22): the current step, never a duration.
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
            return "Starting"
        }
    }
}

/// The hold menu's dim: black 50% over a 7 pt blur of what is under it, so the chat stays visible.
struct Dim: View {
    var body: some View {
        #if os(iOS)
        BackdropBlur(fraction: 0.3).overlay(Color.black.opacity(0.5))
        #else
        Rectangle().fill(.ultraThinMaterial).overlay(Color.black.opacity(0.5))
        #endif
    }
}

#if os(iOS)
/// A blur lighter than any material: a system blur stopped part of the way in.
struct BackdropBlur: UIViewRepresentable {
    let fraction: CGFloat

    func makeUIView(context: Context) -> UIVisualEffectView {
        let v = UIVisualEffectView(effect: nil)
        let a = UIViewPropertyAnimator(duration: 1, curve: .linear) { v.effect = UIBlurEffect(style: .regular) }
        a.pausesOnCompletion = true
        a.fractionComplete = fraction
        context.coordinator.animator = a
        return v
    }

    func updateUIView(_ v: UIVisualEffectView, context: Context) {}

    static func dismantleUIView(_ v: UIVisualEffectView, coordinator: Coordinator) {
        coordinator.animator?.stopAnimation(true)
        coordinator.animator = nil
    }

    func makeCoordinator() -> Coordinator { Coordinator() }

    final class Coordinator {
        var animator: UIViewPropertyAnimator?
    }
}
#endif

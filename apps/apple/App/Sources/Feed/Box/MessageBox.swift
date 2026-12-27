import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct MessageBox: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let stream: String
    var project = ""
    var placeholder = "Message"
    var tucked: Tucked?
    var pick: ModelPick?
    var running = false
    var stop: (() -> Void)?
    var listens: ((Bool) -> Void)?
    let send: (String, String) async -> Bool
    @State private var edited = ""
    @State private var busy = false
    @State private var dictation = Dictation()
    @State private var here = false
    @State private var writes = false
    @State private var models = false
    @State private var top = BoxTop()
    @FocusState private var focused: Bool

    private var editing: MessageRef? { MessageActions.shared.editing.flatMap { $0.stream == stream ? $0 : nil } }
    private var replying: MessageRef? { MessageActions.shared.replying.flatMap { $0.stream == stream ? $0 : nil } }
    private var thread: String { stream.hasPrefix("thread:") ? String(stream.dropFirst("thread:".count)) : "" }
    private var tray: [Attachments.Item] { project.isEmpty || editing != nil ? [] : client.attachments.tray(project) }

    private var text: Binding<String> {
        Binding {
            editing == nil ? Drafts.shared[stream] : edited
        } set: { now in
            guard editing != nil else {
                Drafts.shared[stream] = now
                return
            }
            edited = now
            if now.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty { MessageActions.shared.cancel() }
        }
    }

    var body: some View {
        let full = dictation.on || !tray.isEmpty || !text.wrappedValue.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        let above = BoxTop(files: tray, quote: Quotes.shared.held[thread], editing: editing, replying: replying)
        VStack(alignment: .leading, spacing: 0) {
            if let tucked { TuckedLine(tucked: tucked) }
            BoxTopRows(top: top, project: project, thread: thread)
            if Kit.wide { deskRows(full) } else { phoneRows(full) }
            if !dictation.error.isEmpty {
                Text(dictation.error).words(.small).foregroundStyle(Theme.text2).padding(.horizontal, 20).padding(.bottom, 12)
            }
        }
        .tapTypes($focused)
        .modifier(BoxFocus(stream: stream, thread: thread, here: here, focused: $focused))
        .modifier(Arrived(here: $here))
        .onChange(of: above, initial: true) { was, now in
            logged("A", "box top \(was == now ? "same" : "other")")
            withAnimation(was == now ? nil : .settle) { top = now }
        }
        .onChange(of: focused || dictation.on || models) { _, now in
            if !Kit.wide { withAnimation(.keyboard) { writes = now } }
        }
        .onChange(of: editing?.id, initial: true) { _, _ in if let editing { edited = editing.text } }
        .onChange(of: dictation.on) { _, on in listens?(on) }
        .sheetOverKeyboard(isPresented: $models) { if let pick { ModelSheet(pick: pick) } }
        .onDisappear {
            focused = false
            if dictation.on { dictation.cancel() }
            if editing != nil || replying != nil { MessageActions.shared.cancel() }
        }
    }

    private func phoneRows(_ full: Bool) -> some View {
        BarLayout(tall: writes) {
            if !project.isEmpty { AttachPlus(project: project).part(.plus) }
            field(in: 44).part(.words)
            if writes, let pick, editing == nil {
                ModelPill(pick: pick) { models = true }
                    .part(.model)
                    .transition(.asymmetric(insertion: .opacity.animation(.fade.delay(0.1)), removal: .opacity.animation(.fade)))
            }
            ends(full).part(.ends)
        }
        .loadsModels(pick?.harness ?? "")
        .padding(5)
    }

    private func deskRows(_ full: Bool) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            field(in: Role.chat.line).padding(.horizontal, Kit.pick(6, pad: 10, mac: 6))
            HStack(spacing: Kit.pick(6, pad: 4, mac: 6)) {
                if !project.isEmpty { AttachPlus(project: project) }
                if let pick, editing == nil { ModelPill(pick: pick) }
                Spacer(minLength: 0)
                ends(full)
            }
        }
        .padding(.horizontal, Kit.pick(12, pad: 8, mac: 12))
        .padding(.top, Kit.pick(12, pad: 14, mac: 12))
        .padding(.bottom, Kit.pick(10, pad: 8, mac: 10))
    }

    private func field(in height: CGFloat) -> some View {
        WordsField(
            label: placeholder, text: dictation.on ? .constant(dictation.joined(text.wrappedValue)) : text, most: Kit.pick(6, pad: 9, mac: 10),
            id: "composer", send: submit
        )
        .focused($focused)
        .disabled(dictation.on)
        .onKeyPress(.upArrow, action: up)
        .onKeyPress(.escape, action: escape)
        .modifier(Grows())
        .padding(.vertical, WordsField.side(.chat, in: height))
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func ends(_ full: Bool) -> some View {
        Ends(
            dictation: dictation, full: full, busy: busy, saves: editing != nil, steady: !Kit.wide, waits: writes, stop: running ? stop : nil,
            hear: {
                if dictation.on { text.wrappedValue = dictation.ends(text.wrappedValue) } else { Task { await dictation.start() } }
            }, send: submit)
    }

    private func up() -> KeyPress.Result {
        guard BoxKey.upEdits(text: text.wrappedValue, editing: editing != nil), let m = MessageRef.lastMine(client, stream: stream) else { return .ignored }
        MessageActions.shared.edit(m)
        return .handled
    }

    private func escape() -> KeyPress.Result {
        guard editing != nil || replying != nil else { return .ignored }
        MessageActions.shared.cancel()
        return .handled
    }

    private func submit() {
        if dictation.on { text.wrappedValue = dictation.ends(text.wrappedValue) }
        let said = text.wrappedValue.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !busy, !said.isEmpty || !tray.isEmpty else { return }
        busy = true
        let saves = editing != nil
        let reply = replying?.id ?? ""
        Task {
            if saves {
                _ = await MessageActions.shared.save(said, model: model)
            } else if await send(said, reply) {
                if Drafts.shared[stream].trimmingCharacters(in: .whitespacesAndNewlines) == said { Drafts.shared[stream] = "" }
                if !reply.isEmpty, MessageActions.shared.replying?.id == reply { MessageActions.shared.replying = nil }
            }
            busy = false
        }
    }
}

private struct Grows: ViewModifier {
    @State private var high: CGFloat?

    func body(content: Content) -> some View {
        content
            .fixedSize(horizontal: false, vertical: true)
            .onGeometryChange(for: CGFloat.self) {
                $0.size.height
            } action: { now in
                logged("A", "box \(high ?? 0) \(now)")
                withAnimation(high == nil ? nil : .keyboard) { high = now }
            }
            .frame(height: high, alignment: .top)
            .clipped()
    }
}

private struct BoxFocus: ViewModifier {
    @Environment(Nav.self) private var nav
    let stream: String
    let thread: String
    let here: Bool
    @FocusState.Binding var focused: Bool

    func body(content: Content) -> some View {
        content
            .onChange(of: nav.focusComposer) { _, _ in
                guard here else { return }
                let actions = MessageActions.shared
                let about = (actions.editing ?? actions.replying)?.stream
                if about.map({ $0 == stream }) ?? (thread.isEmpty || !Kit.wide) { focused = true }
            }
            .onChange(of: focused) { _, now in
                if now, let column = FindInChat.column(stream) { FindInChat.shared.typedIn = column }
            }
            .onChange(of: here && !thread.isEmpty && Quotes.shared.asked == thread, initial: true) { _, asked in
                guard asked else { return }
                Quotes.shared.asked = ""
                focused = true
            }
            .onChange(of: nav.current.count) { was, now in if now > was { focused = false } }
    }
}

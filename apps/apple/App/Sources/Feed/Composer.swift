import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The composer (design system 11, 60, 67 and 69): one glass row, 56 tall, growing upward to six lines. On iPhone it
/// is two rows while you write (`ComposerLayout`), and a touch outside folds it back with your draft in it. The Mac's
/// is always two rows, with 28 buttons. An answer in your own words has its chip above.
struct Composer: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    var placeholder = "Message"
    var project: String?
    /// The stream this bar writes to: an edit or a reply of a message there shows its chip here.
    var stream = ""
    /// A turn is running: an empty field offers Stop in the send slot.
    var active = false
    var stop: (() async -> Void)?
    /// The model capsule (design system 59): beside your words on the Mac and iPad, in the second row on iPhone.
    var modelPick: ModelPick?
    /// Sends the text, replying to the message id when it is not empty.
    let send: (String, String) async -> Bool
    @State private var text = ""
    @State private var busy = false
    @State private var dictation = Dictation()
    @State private var attaching = false
    @State private var here = false
    @FocusState private var focused: Bool

    /// Files wait in the tray for the next message (the project chat on iPhone).
    private var hasFiles: Bool { project.map { !client.attachments.tray($0).isEmpty } ?? false }

    private var editing: MessageRef? { MessageActions.shared.editing.flatMap { $0.stream == stream ? $0 : nil } }
    private var replying: MessageRef? { MessageActions.shared.replying.flatMap { $0.stream == stream ? $0 : nil } }

    /// The thread this bar writes to, when it is one, and the lines you asked it about.
    private var quoted: String { stream.hasPrefix("thread:") ? String(stream.dropFirst("thread:".count)) : "" }
    private var quote: Protocol_V1_Quote? { Quotes.shared.held[quoted] }

    var body: some View {
        let typed = !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        let ready = typed || (hasFiles && nav.answering == nil && editing == nil)
        let ph = modelPick == nil ? placeholder : "Message"
        // The Mac's and the iPad's bars have room for the capsule beside your words. The iPhone's bar is one row at
        // rest, draft or not, and two while you write: the words on top, then +, the capsule, the mic and Send.
        let roomy = nav.desk
        let mac = DeskLook.pointer
        let tall = mac || (!roomy && (focused || dictation.on))
        let capsule = nav.answering == nil && editing == nil ? modelPick : nil
        VStack(alignment: .leading, spacing: 6) {
            if let q = quote {
                QuoteChip(path: q.path, from: q.startLine, to: q.endLine) { Quotes.shared.held[quoted] = nil }
            }
            if let q = nav.answering {
                answeringChip(q)
            } else if editing != nil {
                chip("Editing", id: "editing-chip") { cancelEdit() }
            } else if let m = replying {
                ReplyCard(ref: m) { MessageActions.shared.replying = nil }
            }
            if let project, nav.answering == nil { ComposerTray(project: project) }
            ComposerLayout(tall: tall, capsuleTrails: mac) {
                plus.barPart(.plus)
                TextField(
                    ph, text: dictation.on ? .constant(joined) : $text,
                    prompt: Text(ph).foregroundStyle(Theme.text3), axis: .vertical
                )
                .font(Theme.F.chat)
                .lineSpacing(4)
                .lineLimit(mac ? 2...10 : 1...6)
                .focused($focused)
                .onKeyPress(.upArrow) { upEdit() }
                .onKeyPress(.escape) { dropEdit() }
                .disabled(dictation.on)
                .padding(.vertical, mac ? 4 : 8)
                .padding(.horizontal, tall ? 8 : 0)
                .frame(minHeight: side)
                .onSubmit(submit)
                #if os(macOS)
                    .textFieldStyle(.plain)
                    .onKeyPress(.return, phases: .down) { press in
                        if press.modifiers.contains(.shift) { return .ignored }
                        submit()
                        return .handled
                    }
                #endif
                .accessibilityIdentifier("composer")
                .barPart(.field)
                if tall || roomy, let capsule {
                    ModelCapsule(pick: capsule, most: roomy ? 200 : nil)
                        .barPart(.capsule)
                        .transition(.opacity)
                }
                mic.barPart(.mic)
                sendSlot(ready: ready).barPart(.send)
            }
            if !dictation.error.isEmpty {
                Text(dictation.error).font(Theme.F.footnote).foregroundStyle(Theme.text2)
                    .padding(.horizontal, 8).padding(.bottom, 4)
            }
        }
        .padding(nav.desk && !mac ? 5 : 8)
        .frame(minHeight: CGFloat(56).kit)
        .glassEffect(Theme.glass, in: .rect(cornerRadius: mac ? DeskLook.bubbleRadius : 28))
        // The bar grows because the keyboard comes, so it moves on the keyboard's curve and not on one of its own.
        .animation(.keyboard, value: tall)
        .frame(maxWidth: Theme.mac ? 640 : .infinity)
        .padding(.horizontal, Theme.mac ? 20 : 16)
        .padding(.top, 8)
        // The Mac's input bars all end 20 above the window's bottom edge (mac-spec, Main column).
        .padding(.bottom, nav.desk ? 20 : 8)
        .frame(maxWidth: .infinity)
        .onChange(of: nav.focusComposer) { _, _ in focused = true }
        .onChange(of: focused) { _, now in if now, let c = FindInChat.column(stream) { FindInChat.shared.typedIn = c } }
        .modifier(Arrived(here: $here))
        .onChange(of: here && !quoted.isEmpty && Quotes.shared.asked == quoted, initial: true) { _, now in
            guard now else { return }
            Quotes.shared.asked = ""
            focused = true
        }
        .onChange(of: nav.current.count) { was, now in if now > was { focused = false } }
        .onChange(of: editing?.id) { _, now in
            if now != nil, let m = editing { text = m.text }
        }
        .onChange(of: text) { _, now in
            if editing != nil, now.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty { cancelEdit() }
            if editing == nil, !stream.isEmpty { Drafts.shared[stream] = now }
        }
        .onAppear { if text.isEmpty, editing == nil, !stream.isEmpty { text = Drafts.shared[stream] } }
        #if os(iOS)
            .sheet(isPresented: $attaching) { if let project { AttachSheet(project: project) } }
        #endif
        .onDisappear {
            focused = false
            if dictation.on { dictation.cancel() }
            nav.answering = nil
            if editing != nil { MessageActions.shared.editing = nil }
            if replying != nil { MessageActions.shared.replying = nil }
        }
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: dictation.on)
        #endif
    }

    /// A round button of the bar: 28 under the Mac's pointer, 40 under a finger.
    private var side: CGFloat { DeskLook.pick(DeskLook.control, pad: 40) }

    /// Typed words, then the spoken ones as they come.
    private var joined: String {
        [text, dictation.text].filter { !$0.isEmpty }.joined(separator: text.isEmpty || text.hasSuffix(" ") ? "" : " ")
    }

    private func answeringChip(_ q: QuestionVm) -> some View {
        chip("Answering \(q.threadTitle.isEmpty ? "the question" : q.threadTitle)", id: "answering-chip", cancelID: "answering-cancel") {
            nav.answering = nil
        }
    }

    /// The chip row above the text (design system 11 and 47): Answering, Editing or Reply to, with an ×.
    private func chip(_ words: String, id: String, cancelID: String = "chip-cancel", cancel: @escaping () -> Void) -> some View {
        HStack(spacing: 8) {
            Text(words)
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
            Button(action: cancel) {
                Image(systemName: "xmark").font(.scaled(size: 12, weight: .bold)).foregroundStyle(Theme.text2)
                    .frame(width: 24, height: 24)
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Cancel")
            .accessibilityIdentifier(cancelID)
        }
        .padding(.leading, 12)
        .padding(.trailing, 6)
        .frame(height: 32)
        .background(Capsule().fill(Theme.overlay(0.1)))
        .accessibilityIdentifier(id)
    }

    private func cancelEdit() {
        MessageActions.shared.editing = nil
        text = ""
    }

    /// Up in an empty composer: your last message here, as Edit in its menu does.
    private func upEdit() -> KeyPress.Result {
        guard ComposerKey.upEdits(text: text, editing: editing != nil, answering: nav.answering != nil),
            let m = MessageRef.lastMine(client, stream: stream)
        else { return .ignored }
        MessageActions.shared.edit(m)
        return .handled
    }

    private func dropEdit() -> KeyPress.Result {
        guard editing != nil else { return .ignored }
        cancelEdit()
        return .handled
    }

    @ViewBuilder
    private var plus: some View {
        #if os(iOS)
            Button {
                attaching = true
            } label: {
                circle("plus", "Add", fill: Theme.overlay(0.1), ink: Theme.text)
            }
            .buttonStyle(.plain)
            .disabled(project == nil)
            .opacity(project == nil ? 0.4 : 1)
            .accessibilityLabel("Add")
            .accessibilityIdentifier("composer-plus")
        #else
            if let project {
                Menu {
                    Button {
                        nav.newScheduleProject = project
                        nav.newSchedule = true
                    } label: {
                        Label("New Schedule", systemImage: "calendar.badge.plus")
                    }
                    .accessibilityIdentifier("composer-new-schedule")
                } label: {
                    circle("plus", "Add", fill: Theme.overlay(0.1), ink: Theme.text)
                }
                .menuStyle(.button).buttonStyle(.plain).menuIndicator(.hidden)
                .help("Add")
                .accessibilityLabel("Add")
                .accessibilityIdentifier("composer-plus")
            }
        #endif
    }

    /// The mic never hides. Dictating, it is a tinted circle with the live waveform; a tap keeps the words.
    @ViewBuilder
    private var mic: some View {
        Button {
            if dictation.on {
                text = joinedAfterStop()
            } else {
                Task { await dictation.start() }
            }
        } label: {
            if dictation.on {
                Waveform(levels: Array(dictation.levels.suffix(5)))
                    .frame(width: 22, height: 18)
                    .frame(width: side, height: side)
                    .background(Circle().fill(Theme.overlay(0.18)))
            } else {
                circle("mic", "Dictate", fill: .clear, ink: Theme.text)
            }
        }
        .buttonStyle(.plain)
        .help(dictation.on ? "Stop Dictating" : "Dictate")
        .accessibilityLabel(dictation.on ? "Stop dictating" : "Dictate")
        .accessibilityIdentifier(dictation.on ? "dictation-stop" : "dictate")
    }

    private func joinedAfterStop() -> String {
        let spoken = dictation.stop()
        return [text, spoken].filter { !$0.isEmpty }.joined(separator: text.isEmpty || text.hasSuffix(" ") ? "" : " ")
    }

    @ViewBuilder
    private func sendSlot(ready: Bool) -> some View {
        if !ready, active, let stop, nav.answering == nil {
            Button {
                Task { await stop() }
            } label: {
                RoundedRectangle(cornerRadius: 3, style: .continuous).fill(Theme.text)
                    .frame(width: 11, height: 11)
                    .frame(width: side, height: side)
                    .background(Circle().fill(Theme.overlay(0.18)))
            }
            .buttonStyle(.plain)
            .keyboardShortcut(".", modifiers: .command)
            .help("Stop (\u{2318}.)")
            .accessibilityLabel("Stop")
            .accessibilityIdentifier("stop")
        } else {
            Button(action: submit) {
                circle(
                    editing != nil ? "checkmark" : "arrow.up", editing != nil ? "Save" : "Send", fill: ready || dictation.on ? Theme.accent : Theme.overlay(0.1),
                    ink: ready || dictation.on ? Theme.onAccent : Theme.text3, weight: .bold)
            }
            .buttonStyle(.plain)
            .disabled(!(ready || dictation.on) || busy)
            .help(editing != nil ? "Save (Return)" : "Send (Return)")
            .accessibilityLabel(editing != nil ? "Save" : "Send")
            .accessibilityIdentifier("send")
            .keyboardShortcut(.return, modifiers: .command)
        }
    }

    private func circle(_ symbol: String, _ label: String, fill: Color, ink: Color, weight: Font.Weight = .regular) -> some View {
        Image(systemName: symbol)
            .font(.scaled(size: symbol == "arrow.up" || symbol == "checkmark" ? 16 : 19, weight: weight))
            .foregroundStyle(ink)
            .frame(width: side, height: side)
            .background(Circle().fill(fill))
            .contentShape(Circle())
            .animation(.fade, value: fill)
            .accessibilityLabel(label)
    }

    private func submit() {
        if dictation.on { text = joinedAfterStop() }
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        if let q = nav.answering {
            guard !t.isEmpty else { return }
            nav.answered = OwnAnswer(id: q.id, text: t)
            nav.answering = nil
            text = ""
            return
        }
        if editing != nil {
            guard !t.isEmpty, !busy else { return }
            busy = true
            Task {
                if await MessageActions.shared.save(t, model: model) { text = "" }
                busy = false
            }
            return
        }
        guard !t.isEmpty || hasFiles, !busy else { return }
        busy = true
        let reply = replying?.id ?? ""
        Task {
            if await send(t, reply) {
                text = ""
                if !reply.isEmpty { MessageActions.shared.replying = nil }
            }
            busy = false
        }
    }
}

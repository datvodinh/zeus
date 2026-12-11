import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One ask from an agent, the coordinator or policy (design system 29): the same panel in the chat, the thread
/// and the Inbox. The recommended row is the accent until you answer; a confirmation has no accent row.
/// One tap answers; the footer offers your own words before and Undo for 5 s after.
struct QuestionPanel: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.questionSeen) private var seen
    let q: QuestionVm
    /// chat, thread or inbox: where the answer came from.
    let from: String
    /// The Inbox's item page: no card, the options as filled rows, and the prompt only when there are several.
    var page = false
    @State private var step = 0
    @State private var picked: [AnswerVm] = []
    @State private var writing = false
    @State private var words = ""
    @FocusState private var focused: Bool

    private var held: [AnswerVm]? { HeldAnswers.shared.held[q.id] }
    private var failedAnswers: [AnswerVm]? { answered ? nil : HeldAnswers.shared.failed[q.id] }
    private var answered: Bool { q.state == "answered" }
    private var closed: Bool { q.state == "closed" }
    /// A question deleted in the Inbox (design system 64) says where; one closed with its thread says Closed.
    private var closedWords: String {
        guard !q.answeredFrom.isEmpty else { return "Closed" }
        return q.answeredFrom == from ? "Deleted" : "Deleted in the \(Self.place(q.answeredFrom))"
    }
    private var shown: [AnswerVm] { answered ? q.answers : (held ?? failedAnswers ?? picked) }
    private var settled: Bool { answered || held != nil || failedAnswers != nil }
    private var confirm: Bool { q.from == "policy" }

    var body: some View {
        let folded = settled && q.items.count > 1
        VStack(alignment: .leading, spacing: 0) {
            ZStack(alignment: .topLeading) {
                ForEach(Array(q.items.enumerated()), id: \.offset) { i, it in
                    item(it, i)
                        .opacity(!folded && i == current ? 1 : 0)
                        .allowsHitTesting(!folded && i == current)
                        .accessibilityHidden(folded || i != current)
                }
                if folded {
                    summary.transition(.opacity)
                }
            }
            .animation(.easeInOut(duration: 0.2), value: current)
            .animation(.easeInOut(duration: 0.3), value: folded)
            footer
        }
        .padding(page ? 0 : 8)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(page ? .clear : Theme.bg2))
        .onAppear { if picked.count != q.items.count { picked = q.items.map { _ in AnswerVm(chosen: [], text: "") } } }
        .onChange(of: q.state) { _, s in
            if s != "open" {
                HeldAnswers.shared.clear(q.id)
                writing = false
            }
        }
        .onChange(of: nav.answered) { _, a in
            guard let a, a.id == q.id else { return }
            ownWords(a.text)
        }
        .onScrollVisibilityChange(threshold: 0.3) { on in seen?(q.id, on) }
        .answerKeys(OpenAsk(id: q.id, createdMs: q.createdMs, options: options), on: keyed) { k in
            if q.items.indices.contains(current) { choose(k, item: q.items[current], index: current) }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("question")
        .accessibilityValue(answered ? "answered" : held != nil ? "held" : failedAnswers != nil ? "failed" : closed ? "closed" : "open")
    }

    private var current: Int { min(step, max(q.items.count - 1, 0)) }
    private var options: Int { q.items.indices.contains(current) ? q.items[current].options.count : 0 }
    /// The menu bar's panel takes no number keys: they belong to the window.
    private var keyed: Bool { !settled && !closed && (page || from != "inbox") }

    private func item(_ it: QuestionItemVm, _ i: Int) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            prompt(it)
            VStack(spacing: page ? 8 : 0) {
                ForEach(Array(it.options.enumerated()), id: \.offset) { k, o in
                    option(o, k, item: it, index: i)
                }
            }
            if it.multi, !settled, !closed {
                Button(i + 1 < q.items.count ? "Next" : "Done") { next(i) }
                    .buttonStyle(.pillPrimary)
                    .disabled(picked.indices.contains(i) ? picked[i].chosen.isEmpty : true)
                    .padding(.horizontal, 8)
                    .padding(.top, 8)
                    .frame(maxWidth: .infinity, alignment: .trailing)
                    .accessibilityIdentifier("question-next")
            }
        }
    }

    @ViewBuilder
    private func prompt(_ it: QuestionItemVm) -> some View {
        if !page || q.items.count > 1 {
            Text(it.prompt)
                .font(.scaled(size: 19))
                .lineSpacing(3)
                .foregroundStyle(Theme.text2)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 16)
                .padding(.top, 8)
                .padding(.bottom, confirm && !q.detail.isEmpty ? 6 : 10)
        }
        if confirm, !q.detail.isEmpty {
            Text(q.detail)
                .font(Theme.mono(15))
                .foregroundStyle(Theme.text3)
                .lineLimit(page ? nil : 1)
                .truncationMode(.tail)
                .padding(.horizontal, page ? 0 : 16)
                .padding(.bottom, page ? 14 : 10)
                .accessibilityIdentifier("question-command")
        }
    }

    private func option(_ o: QuestionOptionVm, _ k: Int, item: QuestionItemVm, index i: Int) -> some View {
        let on = shown.indices.contains(i) && shown[i].chosen.contains(Int32(k))
        let dim = settled && !on && failedAnswers == nil
        let rec = item.recommended == Int32(k) && !settled && !confirm
        return Button {
            choose(k, item: item, index: i)
        } label: {
            HStack(alignment: .top, spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(o.label)
                        .font(.scaled(size: 19, weight: .semibold))
                        .foregroundStyle(dim ? Theme.text3 : rec ? Theme.onAccent : Theme.text)
                    if !o.detail.isEmpty {
                        Text(o.detail)
                            .font(.scaled(size: 16))
                            .lineSpacing(2)
                            .foregroundStyle(dim ? Theme.text3 : rec ? Theme.onAccent.opacity(0.85) : Theme.text2)
                            .lineLimit(2)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if on, failedAnswers == nil {
                    Image(systemName: "checkmark")
                        .font(.scaled(size: 18, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 22, height: 22)
                        .accessibilityHidden(true)
                } else if rec {
                    Text("Recommended")
                        .font(.scaled(size: 14, weight: .medium))
                        .foregroundStyle(Theme.onAccent.opacity(0.85))
                        .padding(.top, 3)
                }
                if keyed, AnswerKeys.shared.target?.id == q.id, let n = AnswerKey.label(k, keyboard: AnswerKeys.shared.keyboard) {
                    OptionKey(label: n, onAccent: rec)
                }
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .frame(minHeight: page ? 60 : 56)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(on ? Theme.bg4 : rec ? Theme.accent : page ? Theme.bg2 : .clear))
            .contentShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
        }
        .buttonStyle(RowPress())
        .disabled(settled || closed)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("question-option")
    }

    /// After the last of several answers: one row per answer, the label on the left and the answer with a check.
    private var summary: some View {
        VStack(spacing: 0) {
            ForEach(Array(q.items.enumerated()), id: \.offset) { i, it in
                HStack(spacing: 10) {
                    Text(it.header.isEmpty ? it.prompt : it.header)
                        .font(.scaled(size: 19))
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                    Spacer(minLength: 8)
                    Text(Self.words(it, shown.indices.contains(i) ? shown[i] : nil))
                        .font(.scaled(size: 19, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                    Image(systemName: "checkmark").font(.scaled(size: 16, weight: .semibold)).foregroundStyle(Theme.text)
                        .frame(width: 20)
                        .accessibilityHidden(true)
                }
                .padding(.horizontal, 16)
                .frame(minHeight: 56)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("question-summary")
            }
        }
    }

    /// 52 tall on every panel, so it keeps its height before and after the answer.
    @ViewBuilder
    private var footer: some View {
        Group {
            if failedAnswers != nil {
                HStack(spacing: 10) {
                    HStack(spacing: 8) {
                        MarkGlyph(mark: .failed)
                        Text("Couldn\u{2019}t answer").font(.scaled(size: 17)).foregroundStyle(Theme.text)
                    }
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("question-failed")
                    Spacer(minLength: 8)
                    Button("Retry") { HeldAnswers.shared.retry(q, from: from, model: model) }
                        .buttonStyle(.pillPrimary)
                        .accessibilityIdentifier("question-retry")
                }
                .padding(.leading, 16)
                .padding(.trailing, 6)
            } else if settled {
                HStack(spacing: 10) {
                    Image(systemName: "checkmark").font(.scaled(size: 16, weight: .semibold)).accessibilityHidden(true)
                    Text(answered && !q.answeredFrom.isEmpty && q.answeredFrom != from ? "Answered in the \(Self.place(q.answeredFrom))" : "Answered")
                        .font(.scaled(size: 17))
                        .accessibilityIdentifier("question-answered")
                    Spacer(minLength: 8)
                    if held != nil, !answered {
                        Button("Undo") { undo() }
                            .font(.scaled(size: 16, weight: .semibold))
                            .foregroundStyle(Theme.text)
                            .padding(.horizontal, 16)
                            .frame(height: 40)
                            .background(Capsule().fill(Theme.overlay(0.14)))
                            .buttonStyle(.plain)
                            .transition(.opacity)
                            .accessibilityIdentifier("question-undo")
                    }
                }
                .foregroundStyle(Theme.text2)
                .padding(.leading, 16)
                .padding(.trailing, 6)
            } else if closed {
                Text(closedWords).font(.scaled(size: 17)).foregroundStyle(Theme.text3).padding(.leading, 16)
                    .frame(maxWidth: .infinity, alignment: .leading)
            } else if writing, from == "inbox" {
                HStack(spacing: 8) {
                    TextField("Your answer", text: $words)
                        .font(.scaled(size: 19))
                        .focused($focused)
                        .onSubmit { send(words) }
                        .accessibilityIdentifier("question-text")
                    Button {
                        send(words)
                    } label: {
                        Image(systemName: "arrow.up").font(.scaled(size: 15, weight: .bold))
                            .foregroundStyle(words.isEmpty ? Theme.text3 : Theme.onAccent)
                            .frame(width: 36, height: 36)
                            .background(Circle().fill(words.isEmpty ? Theme.overlay(0.1) : Theme.accent))
                    }
                    .buttonStyle(.plain)
                    .disabled(words.trimmingCharacters(in: .whitespaces).isEmpty)
                    .accessibilityLabel("Send")
                    .accessibilityIdentifier("question-send")
                }
                .padding(.leading, 16)
                .padding(.trailing, 8)
                .onAppear { focused = true }
            } else if q.allowText {
                Button {
                    if from == "inbox" {
                        writing = true
                    } else {
                        nav.answering = q
                        nav.focusComposer += 1
                    }
                } label: {
                    HStack(spacing: 10) {
                        Image(systemName: "pencil").font(.scaled(size: 18)).accessibilityHidden(true)
                        Text(nav.answering?.id == q.id ? "Answering below" : "Answer in your own words").font(.scaled(size: 19))
                        Spacer(minLength: 0)
                    }
                    .foregroundStyle(nav.answering?.id == q.id ? Theme.text : Theme.text2)
                    .padding(.horizontal, 16)
                    .frame(maxHeight: .infinity)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(nav.answering?.id == q.id ? Theme.bg4 : .clear))
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("question-own-words")
            } else {
                Color.clear
            }
        }
        .frame(height: 52)
        .animation(.easeOut(duration: 0.2), value: held != nil)
    }

    private func choose(_ k: Int, item: QuestionItemVm, index i: Int) {
        guard !settled, !closed, picked.indices.contains(i) else { return }
        if item.multi {
            var c = picked[i].chosen
            if let at = c.firstIndex(of: Int32(k)) { c.remove(at: at) } else { c.append(Int32(k)) }
            picked[i] = AnswerVm(chosen: c, text: "")
            return
        }
        picked[i] = AnswerVm(chosen: [Int32(k)], text: "")
        next(i)
    }

    private func next(_ i: Int) {
        if i + 1 < q.items.count {
            step = i + 1
        } else {
            finish(picked)
        }
    }

    private func ownWords(_ text: String) {
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !t.isEmpty, picked.indices.contains(current) else { return }
        picked[current] = AnswerVm(chosen: picked[current].chosen, text: t)
        if nav.answering?.id == q.id { nav.answering = nil }
        next(current)
    }

    private func send(_ text: String) {
        writing = false
        ownWords(text)
        words = ""
    }

    private func finish(_ answers: [AnswerVm]) {
        HeldAnswers.shared.hold(q, answers, from: from, model: model)
    }

    private func undo() {
        HeldAnswers.shared.undo(q.id)
        step = 0
        picked = q.items.map { _ in AnswerVm(chosen: [], text: "") }
    }

    static func words(_ it: QuestionItemVm, _ a: AnswerVm?) -> String {
        guard let a else { return "" }
        var w = a.chosen.compactMap { i in it.options.indices.contains(Int(i)) ? it.options[Int(i)].label : nil }
        if !a.text.isEmpty { w.append(a.text) }
        return w.joined(separator: ", ")
    }

    static func place(_ from: String) -> String {
        switch from {
        case "inbox": "Inbox"
        case "thread": "thread"
        default: "chat"
        }
    }
}

import ClientKit
import CoreFFI
import SwiftUI

/// Answers held for 5 s so Undo can take them back before they reach the broker (design system 29).
@MainActor
@Observable
final class HeldAnswers {
    static let shared = HeldAnswers()
    private(set) var held: [String: [AnswerVm]] = [:]
    /// Answers the broker didn't take: the panel says so in its footer, with Retry.
    private(set) var failed: [String: [AnswerVm]] = [:]
    @ObservationIgnored private var tasks: [String: Task<Void, Never>] = [:]

    func hold(_ q: QuestionVm, _ answers: [AnswerVm], from: String, model: AppModel) {
        held[q.id] = answers
        model.haptic(.success)
        tasks[q.id]?.cancel()
        tasks[q.id] = Task { [weak self] in
            try? await Task.sleep(for: .seconds(5))
            guard !Task.isCancelled else { return }
            await HeldAnswers.send(q, answers, from: from, model: model)
            self?.tasks[q.id] = nil
        }
    }

    func retry(_ q: QuestionVm, from: String, model: AppModel) {
        guard let answers = failed[q.id] else { return }
        failed[q.id] = nil
        held[q.id] = answers
        Task { await HeldAnswers.send(q, answers, from: from, model: model) }
    }

    func undo(_ id: String) {
        tasks[id]?.cancel()
        tasks[id] = nil
        held[id] = nil
    }

    func clear(_ id: String) {
        failed[id] = nil
        guard tasks[id] == nil else { return }
        held[id] = nil
    }

    static func send(_ q: QuestionVm, _ answers: [AnswerVm], from: String, model: AppModel) async {
        guard let client = model.client else { return }
        do {
            try await client.send(.questionAnswer(.with {
                $0.id = q.id
                $0.from = from
                $0.answers = answers.map { a in
                    Protocol_V1_QuestionAnswerItem.with {
                        $0.chosen = a.chosen
                        $0.text = a.text
                    }
                }
            }))
        } catch {
            shared.held[q.id] = nil
            shared.failed[q.id] = answers
        }
    }
}

/// One ask from an agent, the coordinator or policy (design system 29): the same dark panel in the chat, the thread
/// and the Inbox. One tap answers; the footer offers your own words before and Undo for 5 s after.
extension EnvironmentValues {
    /// Tells the chat whether a question's panel is on screen, for the jump capsule.
    @Entry var questionSeen: (@MainActor @Sendable (String, Bool) -> Void)? = nil
}

struct QuestionPanel: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.questionSeen) private var seen
    let q: QuestionVm
    /// chat, thread or inbox: where the answer came from.
    let from: String
    @State private var step = 0
    @State private var picked: [AnswerVm] = []
    @State private var writing = false
    @State private var words = ""
    @FocusState private var focused: Bool

    private var held: [AnswerVm]? { HeldAnswers.shared.held[q.id] }
    private var failedAnswers: [AnswerVm]? { answered ? nil : HeldAnswers.shared.failed[q.id] }
    private var answered: Bool { q.state == "answered" }
    private var closed: Bool { q.state == "closed" }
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
        .padding(8)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.bg2))
        .onAppear { if picked.count != q.items.count { picked = q.items.map { _ in AnswerVm(chosen: [], text: "") } } }
        .onChange(of: q.state) { _, s in if s != "open" { HeldAnswers.shared.clear(q.id); writing = false } }
        .onChange(of: nav.answered) { _, a in
            guard let a, a.id == q.id else { return }
            ownWords(a.text)
        }
        .onScrollVisibilityChange(threshold: 0.3) { on in seen?(q.id, on) }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("question")
        .accessibilityValue(answered ? "answered" : held != nil ? "held" : failedAnswers != nil ? "failed" : closed ? "closed" : "open")
    }

    private var current: Int { min(step, max(q.items.count - 1, 0)) }

    private func item(_ it: QuestionItemVm, _ i: Int) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Text(it.prompt)
                .font(.scaled(size: 19))
                .lineSpacing(6)
                .foregroundStyle(Theme.text2)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 16)
                .padding(.top, 8)
                .padding(.bottom, confirm && !q.detail.isEmpty ? 6 : 10)
            if confirm, !q.detail.isEmpty {
                Text(q.detail)
                    .font(Theme.mono(15))
                    .foregroundStyle(Theme.text3)
                    .lineLimit(1)
                    .truncationMode(.tail)
                    .padding(.horizontal, 16)
                    .padding(.bottom, 10)
                    .accessibilityIdentifier("question-command")
            }
            VStack(spacing: 0) {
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

    private func option(_ o: QuestionOptionVm, _ k: Int, item: QuestionItemVm, index i: Int) -> some View {
        let on = shown.indices.contains(i) && shown[i].chosen.contains(Int32(k))
        let dim = settled && !on && failedAnswers == nil
        let rec = item.recommended == Int32(k) && !settled && !confirm
        return Button { choose(k, item: item, index: i) } label: {
            HStack(alignment: .top, spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(o.label)
                        .font(.scaled(size: 19, weight: .semibold))
                        .foregroundStyle(dim ? Theme.text3 : Theme.text)
                    if !o.detail.isEmpty {
                        Text(o.detail)
                            .font(.scaled(size: 16))
                            .lineSpacing(5)
                            .foregroundStyle(dim ? Theme.text3 : Theme.text2)
                            .lineLimit(2)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if on, failedAnswers == nil {
                    Image(systemName: "checkmark")
                        .font(.scaled(size: 18, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(width: 22, height: 22)
                } else if rec {
                    Text("Recommended")
                        .font(.scaled(size: 14, weight: .medium))
                        .foregroundStyle(Theme.text2)
                        .padding(.top, 3)
                }
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .frame(minHeight: 56)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(on ? Theme.bg4 : rec ? Theme.bg3 : .clear))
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
                    Image(systemName: "checkmark").font(.scaled(size: 16, weight: .semibold))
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
                            .background(Capsule().fill(Color.white.opacity(0.14)))
                            .buttonStyle(.plain)
                            .transition(.opacity)
                            .accessibilityIdentifier("question-undo")
                    }
                }
                .foregroundStyle(Theme.text2)
                .padding(.leading, 16)
                .padding(.trailing, 6)
            } else if closed {
                Text("Closed").font(.scaled(size: 17)).foregroundStyle(Theme.text3).padding(.leading, 16)
                    .frame(maxWidth: .infinity, alignment: .leading)
            } else if writing, from == "inbox" {
                HStack(spacing: 8) {
                    TextField("Your answer", text: $words)
                        .font(.scaled(size: 19))
                        .focused($focused)
                        .onSubmit { send(words) }
                        .accessibilityIdentifier("question-text")
                    Button { send(words) } label: {
                        Image(systemName: "arrow.up").font(.scaled(size: 15, weight: .bold))
                            .foregroundStyle(words.isEmpty ? Theme.text3 : Theme.ink)
                            .frame(width: 36, height: 36)
                            .background(Circle().fill(words.isEmpty ? Color.white.opacity(0.1) : Theme.text))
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
                        Image(systemName: "pencil").font(.scaled(size: 18))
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
        let allow = confirm && answers.first?.chosen.first == 0 && answers.first?.text.isEmpty == true
        Task {
            if allow, q.env == "prod" {
                do {
                    try await Passkeys.stepUp(model: model)
                } catch {
                    model.show(error.localizedDescription)
                    return
                }
            }
            HeldAnswers.shared.hold(q, answers, from: from, model: model)
        }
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

/// An option row pressed: raised2 under the finger.
struct RowPress: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(configuration.isPressed ? Theme.bg4 : .clear))
    }
}

/// The line above a thread's post or ask (design system 28): a 2 pt curve, the title and the meta. A thread that asks
/// shows "<title> asks" in text color after the white square.
struct Connector: View {
    @Environment(Nav.self) private var nav
    let thread: String
    let title: String
    let meta: String
    var asking = false
    var id = "connector"

    var body: some View {
        Button { if !thread.isEmpty { nav.open(.thread(thread)) } } label: {
            HStack(spacing: 8) {
                ConnectorCurve()
                    .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
                    .frame(width: 22, height: 14)
                    .padding(.leading, 4)
                    .offset(y: 1)
                if asking {
                    RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.needsYou).frame(width: 9, height: 9)
                }
                Text(asking ? "\(title) asks" : title)
                    .font(.scaled(size: 16, weight: .semibold))
                    .foregroundStyle(asking ? Theme.text : Theme.text2)
                    .lineLimit(1)
                Theme.timed(meta, 16).font(.scaled(size: 16)).foregroundStyle(Theme.text3).lineLimit(1)
                Spacer(minLength: 0)
            }
            .frame(height: 24)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(id)
    }
}

/// A thread the coordinator started without naming it in its words: its connector, with what it is doing now.
struct ThreadLine: View {
    let thread: ThreadVm

    var body: some View {
        let meta = switch thread.state {
        case "working": "working"
        case "needs_you": "now"
        case "done", "review_ready": Fmt.clock(thread.updatedMs)
        case "failed": "failed"
        case "paused": "paused"
        default: "starting"
        }
        Connector(thread: thread.id, title: thread.title, meta: meta, asking: thread.state == "needs_you", id: "thread-chip")
            .accessibilityLabel(thread.state == "needs_you" ? "\(thread.title), needs you" : "\(thread.title), \(meta)")
    }
}

/// The connector's curve (22 × 14): up from the post's edge, then right into the title, as `M1 13 V11 a10 10 0 0 1 10 -10 h10`.
struct ConnectorCurve: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: r.minX + 1, y: r.minY + 13))
        p.addLine(to: CGPoint(x: r.minX + 1, y: r.minY + 11))
        p.addArc(center: CGPoint(x: r.minX + 11, y: r.minY + 11), radius: 10, startAngle: .degrees(180), endAngle: .degrees(270), clockwise: false)
        p.addLine(to: CGPoint(x: r.minX + 21, y: r.minY + 1))
        return p
    }
}

/// Files a post made (design system 30): 40 tall chips in one row, "+2" for the rest.
struct FileChips: View {
    @Environment(\.openFile) private var openFile
    let project: String
    let files: [FileRefVm]

    var body: some View {
        if !files.isEmpty {
            ViewThatFits(in: .horizontal) {
                ForEach((1...files.count).reversed(), id: \.self) { n in
                    HStack(spacing: 8) {
                        ForEach(files.prefix(n), id: \.path) { chip($0) }
                        if n < files.count {
                            Text("+\(files.count - n)")
                                .font(.scaled(size: 17, weight: .medium))
                                .foregroundStyle(Theme.text2)
                                .padding(.horizontal, 12)
                                .frame(height: 40)
                                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg3))
                        }
                    }
                    .fixedSize()
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.top, 4)
        }
    }

    private func chip(_ f: FileRefVm) -> some View {
        Button { openFile?(FileOpen(project: project, path: f.path)) } label: {
            HStack(spacing: 8) {
                Image(systemName: "doc.text").font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                Text((f.path as NSString).lastPathComponent)
                    .font(.scaled(size: 17, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
            }
            .padding(.leading, 10)
            .padding(.trailing, 14)
            .frame(height: 40)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg3))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("file-chip")
    }
}

extension InboxView {
    /// What waits for you, each once: open questions (a confirmation counts once, not again as its approval), setup
    /// tasks and sign-ins.
    var needsYou: Int {
        questions.count + pending.filter { $0.question.isEmpty }.count + logins.count
    }
}

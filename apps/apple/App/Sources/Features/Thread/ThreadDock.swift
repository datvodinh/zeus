import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadDock: View {
    @Environment(AppModel.self) private var model
    let id: String
    let tv: ThreadView
    let question: QuestionVm?

    var body: some View {
        let t = tv.thread
        let failed = t?.phase() == .failed
        let runs = t?.active == true && t?.state == "working"
        AskOr(question: failed ? "failed:\(id)" : question?.id, line: line(failed), stream: Streams.thread(id)) { tuck in
            if failed, let t {
                Failed(t: t, tuck: tuck) { await send($0, "") }
            } else if let question {
                Ask(q: question, from: .thread, tuck: tuck)
            }
        } box: { tucked in
            MessageBox(stream: Streams.thread(id), tucked: tucked, pick: Kit.wide ? .of(t, model) : nil, running: runs, stop: stop) { text, reply in
                await send(text, reply)
            }
        }
    }

    private func line(_ failed: Bool) -> String {
        guard failed else { return Plain.firstLine(Fmt.nice(question?.items.first?.prompt ?? "")) }
        let reason = tv.thread?.reason ?? ""
        return reason.isEmpty ? "It failed" : Fmt.nice(reason)
    }

    private func stop() {
        model.haptic(.stop)
        Task { await model.act(id, "stop") }
    }

    private func send(_ text: String, _ reply: String) async -> Bool {
        let quote = Quotes.shared.held[id]
        let done = await model.run(
            .threadSend(
                .with {
                    $0.thread = id
                    $0.text = text
                    $0.replyTo = reply
                    if let quote { $0.quote = quote }
                }))
        guard done != nil else { return false }
        model.haptic(.send)
        Quotes.shared.held[id] = nil
        return true
    }
}

private struct Failed: View {
    @Environment(AppModel.self) private var model
    let t: ThreadVm
    let tuck: () -> Void
    let send: (String) async -> Bool
    @State private var words = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            AskWords(question: "Run it again?", reason: Fmt.nice(t.reason), tucks: true) {
                if !t.fix.isEmpty {
                    Text(Fmt.nice(t.fix)).words(.sub).foregroundStyle(Theme.text2).fixedSize(horizontal: false, vertical: true)
                }
            }
            if Kit.wide {
                HStack(alignment: .bottom, spacing: 8) {
                    field
                    buttons
                }
                .environment(\.asksInRow, true)
            } else {
                HStack(spacing: 8) { buttons }
                field.padding(.top, 8)
            }
        }
        .padding(Kit.pick(10, pad: 12, mac: 12))
        .overlay(alignment: .topTrailing) { TuckButton(action: tuck) }
        .environment(\.ground, .card)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("thread-failed")
    }

    @ViewBuilder private var buttons: some View {
        Button("Resolve") { Task { await model.act(t.id, "resolve") } }.buttonStyle(.quiet.wide).accessibilityIdentifier("resolve-capsule")
        Button("Run Again") { Task { await model.act(t.id, "retry") } }.buttonStyle(.main.wide).accessibilityIdentifier("retry")
    }

    private var field: some View {
        AnswerField(placeholder: "Tell it what to do", text: $words, id: "failed-text") { said in
            Task { if await send(said) { words = "" } }
        }
    }
}

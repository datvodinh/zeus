import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct StepAsk: View {
    private static let quiet: Set = ["pair", "peer_message", "repository_change"]

    @Environment(\.connecting) private var connecting
    let a: ApprovalVm
    let head: AskHead
    let decide: (_ allows: Bool, _ scope: String) -> Void
    @State private var width: CGFloat = 0

    var body: some View {
        let words = a.words
        VStack(alignment: .leading, spacing: 0) {
            AskWords(question: words.question, look: head.look, who: head.who, at: head.at) {
                if !words.says.isEmpty { Text(words.says).words(.sub).foregroundStyle(Theme.text2) }
            }
            .opening(head.opens)
            if !words.told.isEmpty { told(words.told) }
            if !words.code.isEmpty { BigCode(code: words.code, big: head.alone).padding(.bottom, 10) }
            if !words.command.isEmpty { CommandBox(text: words.command).padding(.bottom, 10) }
            if !Self.quiet.contains(a.action), !a.facts.isEmpty { CommandBox(text: StepWords.facts(a.facts), id: "facts").padding(.bottom, 10) }
            buttons(words).disabled(connecting)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
        .padding(Kit.pick(10, pad: 12, mac: 12))
        .environment(\.ground, .card)
        .answerKeys(OpenAsk(id: a.id, createdMs: a.createdMs, options: 0), on: !connecting) { key in
            switch key {
            case .yes: decide(true, "once")
            case .no: decide(false, "once")
            case .option: break
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("step-ask")
    }

    @ViewBuilder private func buttons(_ words: StepWords) -> some View {
        if Kit.wide, !head.alone {
            ViewThatFits(in: .horizontal) {
                HStack(spacing: 8) {
                    more
                    Spacer(minLength: 0)
                    pair(words)
                }
                VStack(alignment: .trailing, spacing: 8) {
                    HStack(spacing: 8) { pair(words) }
                    more
                }
                .frame(maxWidth: .infinity, alignment: .trailing)
            }
            .environment(\.asksInRow, true)
        } else {
            VStack(spacing: 4) {
                HStack(spacing: 8) { pair(words) }
                more.frame(maxWidth: .infinity)
            }
        }
    }

    private func pair(_ words: StepWords) -> some View {
        AskPair(
            no: words.no, yes: words.yes, ids: ("deny", "approve"), narrow: width <= 420 && !head.alone, keys: Kit.wide && AnswerKeys.shared.keyboard
        ) { decide($0 == AnswerRules.yes, "once") }
    }

    private func told(_ words: String) -> some View {
        Text(verbatim: words)
            .words(.body)
            .foregroundStyle(Theme.text)
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, Kit.pick(15, pad: 15, mac: 14))
            .padding(.vertical, Kit.pick(11, pad: 11, mac: 8))
            .well()
            .padding(.bottom, 10)
            .accessibilityIdentifier("message-text")
    }

    @ViewBuilder private var more: some View {
        if a.action == "peer_message" {
            Button("Allow This Conversation") { decide(true, "conversation") }
                .buttonStyle(.bare)
                .accessibilityIdentifier("allow-conversation")
        } else if !Self.quiet.contains(a.action), !a.thread.isEmpty || !a.project.isEmpty {
            AskWhy(a: a)
        }
    }
}

private struct AskWhy: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let a: ApprovalVm

    var body: some View {
        Button("Ask Why") { Task { await ask() } }.buttonStyle(.bare).accessibilityIdentifier("ask-why")
    }

    private func ask() async {
        let text = "Why do you need this: \(a.detail.isEmpty ? a.action : a.detail)?"
        if a.thread.isEmpty {
            model.client?.outbox.send(project: a.project, text: text, replyTo: "")
            nav.open(.chat(a.project))
            return
        }
        let sent = await model.run(
            .threadSend(
                .with {
                    $0.thread = a.thread
                    $0.text = text
                }))
        if sent != nil { nav.open(.thread(a.thread)) }
    }
}

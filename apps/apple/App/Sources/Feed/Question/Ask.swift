import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct Ask: View {
    @Environment(AppModel.self) private var model
    let q: QuestionVm
    let from: AskPlace
    var who = ""
    var look: Look?
    var at = ""
    var takesKeys = true
    var tuck: (() -> Void)?
    var undone: (@MainActor () -> Void)?
    var done: (([AnswerVm]) -> Void)?
    @State private var step = 0
    @State private var picked: [AnswerVm] = []
    @State private var words = ""
    @State private var width: CGFloat = 0

    var body: some View {
        let now = min(step, max(0, q.items.count - 1))
        if q.items.indices.contains(now) {
            content(q.items[now], now)
                .padding(Kit.pick(10, pad: 12, mac: 12))
                .overlay(alignment: .topTrailing) { if let tuck { tuckButton(tuck) } }
                .environment(\.ground, .card)
                .onAppear { if picked.count != q.items.count { picked = q.blank } }
                .answerKeys(OpenAsk(id: q.id, createdMs: q.createdMs, options: q.isConfirm ? 0 : q.items[now].options.count), on: takesKeys) { key in
                    switch key {
                    case .option(let i): choose(i)
                    case .yes: if q.isConfirm { choose(AnswerRules.yes) }
                    case .no: if q.isConfirm { choose(AnswerRules.no) }
                    }
                }
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("question")
                .accessibilityValue("open")
        }
    }

    private func content(_ item: QuestionItemVm, _ now: Int) -> some View {
        let machine = q.isMachineAsk ? q.machines[now] : nil
        return VStack(alignment: .leading, spacing: 0) {
            AskWords(
                question: Fmt.nice(item.prompt), look: look, who: who, step: q.items.count > 1 ? "\(now + 1) of \(q.items.count)" : "", at: at,
                tucks: tuck != nil
            ) {
                if let machine { MachineLine(machine: machine) }
            }
            if !q.detail.isEmpty, machine == nil { CommandBox(text: q.detail).padding(.bottom, 10) }
            if q.isConfirm { confirm } else { choices(item, now) }
            if !Kit.wide, q.allowText { field.padding(.top, 8) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
    }

    private var keyed: Bool { takesKeys && Kit.wide && AnswerKeys.shared.keyboard }

    private var confirm: some View {
        HStack(alignment: .bottom, spacing: 8) {
            if Kit.wide {
                if q.allowText { field } else { Spacer(minLength: 0) }
            }
            AskPair(narrow: width <= 420, keys: keyed, pick: choose)
                .environment(\.asksInRow, Kit.wide)
        }
    }

    private func choices(_ item: QuestionItemVm, _ now: Int) -> some View {
        let chosen = picked.indices.contains(now) ? picked[now].chosen : []
        return VStack(alignment: .leading, spacing: 8) {
            AskChoices(
                options: item.options.enumerated().map { i, option in
                    AskChoice(label: Fmt.nice(option.label), detail: Fmt.nice(option.detail), on: chosen.contains(Int32(i)))
                }, main: q.main(item), multi: item.multi, keys: keyed, pick: choose)
            if item.multi || (Kit.wide && q.allowText) {
                HStack(alignment: .bottom, spacing: 8) {
                    if Kit.wide, q.allowText { field } else { Spacer(minLength: 0) }
                    if item.multi {
                        Button(now + 1 < q.items.count ? "Next" : "Done") { next(picked) }
                            .buttonStyle(.main)
                            .disabled(chosen.isEmpty)
                            .accessibilityIdentifier("question-next")
                    }
                }
            }
        }
    }

    private var field: some View {
        AnswerField(placeholder: Kit.wide ? "Your own words" : "Answer in your own words", text: $words, id: "question-text") { said in
            guard picked.indices.contains(step) else { return }
            picked[step].text = said
            words = ""
            next(picked)
        }
    }

    private func tuckButton(_ tuck: @escaping () -> Void) -> some View {
        let gap: CGFloat = Kit.pick(14, pad: 12, mac: 12)
        return Button(action: tuck) {
            Image(systemName: "chevron.down")
                .font(.drawn(Kit.pick(13, pad: 13, mac: 11), .bold))
                .foregroundStyle(Theme.text2)
                .frame(width: Kit.pick(32, pad: 32, mac: 26), height: Kit.pick(32, pad: 32, mac: 26))
                .contentShape(Circle().inset(by: -6))
        }
        .buttonStyle(.press)
        .padding(gap)
        .help("Write a Message")
        .accessibilityLabel("Write a Message")
        .accessibilityIdentifier("question-fold")
    }

    private func choose(_ option: Int) {
        guard q.items.indices.contains(step), picked.indices.contains(step), q.items[step].options.indices.contains(option) else { return }
        let multi = q.items[step].multi
        let chosen = AnswerRules.pick(picked[step].chosen.map { Int($0) }, option, multi: multi)
        picked[step] = AnswerVm(chosen: chosen.map { Int32($0) }, text: multi ? picked[step].text : "")
        if !multi { next(picked) }
    }

    private func next(_ answers: [AnswerVm]) {
        guard step + 1 >= q.items.count else {
            withAnimation(.settle) { step += 1 }
            return
        }
        Task {
            if await Answers.shared.give(q, answers, from: from, model: model, undone: undone) { done?(answers) }
            step = 0
            picked = q.blank
        }
    }
}

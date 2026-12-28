import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

enum AskPlace: String { case chat, inbox, thread }

extension QuestionVm {
    var isMachineAsk: Bool { action == "machine" && !machines.isEmpty && machines.count == items.count }
    var isConfirm: Bool { from == "policy" && !isMachineAsk && items.count == 1 && items[0].options.count == 2 }
    @MainActor var line: String { Plain.firstLine(Fmt.nice(items.first?.prompt ?? "")) }
    var kind: AnswerRules.Kind { isMachineAsk ? .machine : isConfirm ? .confirm : .choice }
    var blank: [AnswerVm] { items.map { _ in AnswerVm(chosen: [], text: "") } }

    func main(_ item: QuestionItemVm) -> Int { isMachineAsk ? AnswerRules.allowOnce : Int(item.recommended) }

    func said(_ i: Int, _ answer: AnswerVm?) -> String {
        guard items.indices.contains(i), let answer else { return "" }
        return AnswerRules.said(options: items[i].options.map { Fmt.nice($0.label) }, chosen: answer.chosen.map { Int($0) }, text: answer.text)
    }

    func outcome(_ answers: [AnswerVm]) -> String {
        AnswerRules.outcome(kind, items: answers.count, chosen: answers.first?.chosen.first.map { Int($0) })
    }

    func closedLine(_ from: AskPlace) -> String {
        let words = items.first.map { $0.header.isEmpty ? $0.prompt : $0.header } ?? ""
        return AnswerRules.closed(Fmt.nice(words), answeredFrom: answeredFrom, from: from.rawValue)
    }
}

@MainActor
@Observable
final class Answers {
    static let shared = Answers()
    private var given: [String: [AnswerVm]] = [:]
    private(set) var front: [String: String] = [:]

    private static func key(_ id: String) -> String { "answer:\(id)" }

    func isHeld(_ id: String) -> Bool { Later.shared.isOut(Self.key(id)) }
    func waits(_ id: String) -> Bool { Later.shared.waits(Self.key(id)) }
    func held(_ id: String) -> [AnswerVm]? { isHeld(id) ? given[id] : nil }
    func undo(_ id: String) { withTransaction(.page) { Later.shared.undo(Self.key(id)) } }
    func stands(_ id: String?, in project: String) { if front[project] != id { front[project] = id } }

    func give(
        _ q: QuestionVm, _ answers: [AnswerVm], from: AskPlace, model: AppModel, undone: (@MainActor () -> Void)? = nil,
        leaves: (@MainActor () -> Void)? = nil
    ) async {
        let always = q.isMachineAsk && answers.contains { $0.chosen.first == Int32(AnswerRules.alwaysAllow) }
        if always, (model.authState?.passkeys ?? 0) > 0 {
            do { try await Passkeys.stepUp(model: model) } catch { return }
        }
        model.haptic(.success)
        given[q.id] = answers
        withTransaction(.page) {
            leaves?()
            Later.shared.hold(Self.key(q.id), from == .inbox ? q.outcome(answers) : "", project: q.project, model: model, onUndo: undone) {
                try await model.stepped(Self.request(q.id, answers, from: from))
            }
        }
    }

    private static func request(_ id: String, _ answers: [AnswerVm], from: AskPlace) -> Params {
        .questionAnswer(
            .with {
                $0.id = id
                $0.from = from.rawValue
                $0.answers = answers.map { a in
                    .with {
                        $0.chosen = a.chosen
                        $0.text = a.text
                    }
                }
            })
    }
}

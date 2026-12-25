import AppRules
import ClientKit
import Mochi

extension ThreadVm {
    private var facts: ThreadIs.Facts {
        ThreadIs.Facts(
            state: state, reason: reason, latest: Preview.words(latest), schedule: scheduleLabel, planStep: planTotal > 0 ? Preview.words(planStep) : "",
            signIn: !signIn.isEmpty, active: active, rested: rested)
    }

    func phase(asked: Bool = false) -> ThreadIs { ThreadIs(facts, asked: asked) }

    func line(_ phase: ThreadIs? = nil) -> String { Fmt.nice((phase ?? self.phase()).line(facts)) }

    func status(_ phase: ThreadIs, on machine: String, step: String) -> String {
        Fmt.nice(phase.status(facts, on: machine, step: step, updatedMs: updatedMs))
    }

    var work: Work {
        let words = planTotal > 0 && !planStep.isEmpty ? planStep : latest
        return words.isEmpty ? .think : Work(words: words)
    }

    func mood(asked: Bool = false) -> Mood? {
        switch phase(asked: asked) {
        case .busy: work.mood
        case .waits: .queue
        case .asks: .ask
        default: nil
        }
    }
}

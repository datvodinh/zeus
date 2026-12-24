import AppRules
import CoreFFI

extension PullVm {
    var key: String { "\(repo)#\(number)" }

    var open: Bool { GitWords.isLive(state) }

    var said: String { GitWords.pull(number, state, checks: checks) }

    var counts: String { GitWords.counts(additions, deletions) }
}

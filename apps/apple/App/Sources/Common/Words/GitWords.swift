import CoreFFI
import Foundation

enum GitWords {
    static func counts(_ additions: Int32, _ deletions: Int32) -> String {
        additions + deletions == 0 ? "" : "+\(additions) \u{2212}\(deletions)"
    }

    static func files(_ n: Int32) -> String { n == 1 ? "1 file" : "\(n) files" }

    static func name(_ path: String) -> String { String(path.split(separator: "/").last ?? Substring(path)) }

    static func folder(_ path: String) -> String { path.split(separator: "/").dropLast().joined(separator: "/") }

    static func lines(_ path: String, _ from: Int32, _ to: Int32) -> String {
        from == to ? "\(name(path)) line \(from)" : "\(name(path)) lines \(from)\u{2013}\(to)"
    }
}

extension PullVm {
    var key: String { "\(repo)#\(number)" }

    var open: Bool { state == "open" || state == "draft" }

    var said: String {
        let checked = ["passed": "checks passed", "failed": "a check failed", "running": "checks running"]
        return ["#\(number)", state, open ? checked[checks] ?? "" : ""].filter { !$0.isEmpty }.joined(separator: ", ")
    }

    var counts: String { GitWords.counts(additions, deletions) }
}

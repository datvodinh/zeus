import Foundation

public enum GitWords {
    public static func counts<N: BinaryInteger>(_ added: N, _ removed: N) -> String {
        [added > 0 ? "+\(added)" : "", removed > 0 ? "\u{2212}\(removed)" : ""].filter { !$0.isEmpty }.joined(separator: " ")
    }

    public static func name(_ path: String) -> String { path.split(separator: "/").last.map(String.init) ?? path }

    public static func folder(_ path: String) -> String { path.split(separator: "/").dropLast().joined(separator: "/") }

    public static func lines(_ path: String, _ from: Int32, _ to: Int32) -> String {
        from == to ? "\(name(path)) line \(from)" : "\(name(path)) lines \(from)\u{2013}\(to)"
    }

    public static func isLive(_ state: String) -> Bool { state == "open" || state == "draft" }

    public static func pull(_ number: Int32, _ state: String, checks: String) -> String {
        let checked = ["passed": "checks passed", "failed": "a check failed", "running": "checks running"]
        return ["#\(number)", state, isLive(state) ? checked[checks] ?? "" : ""].filter { !$0.isEmpty }.joined(separator: ", ")
    }
}

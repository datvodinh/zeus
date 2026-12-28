import Foundation

/// Only on the branch try/layout-loop: `ZEUS_TRY` switches parts off, to find what lays out without end.
enum Try {
    nonisolated static let words = Set((ProcessInfo.processInfo.environment["ZEUS_TRY"] ?? "").split(separator: ",").map(String.init))

    nonisolated static func off(_ word: String) -> Bool { words.contains(word) }

    nonisolated static func says(_ line: String) { NSLog("ZEUSTRY %@", line) }
}

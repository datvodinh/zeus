import Foundation

@MainActor
enum FeedLog {
    private static let env = ProcessInfo.processInfo.environment
    static let on = env["FEED_LOG"] != nil
    private static let tried = env["FEED_TRY"] ?? ""
    private static let began = ContinuousClock.now

    static func tries(_ letter: String) -> Bool { tried.contains(letter) }

    static func say(_ words: @autoclosure () -> String) {
        guard on else { return }
        let ms = Int((ContinuousClock.now - began) / .milliseconds(1))
        FileHandle.standardError.write(Data("[feed \(ms)] \(words())\n".utf8))
    }
}

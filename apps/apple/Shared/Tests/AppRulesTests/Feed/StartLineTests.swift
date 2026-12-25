import AppRules
import Foundation
import Testing

struct StartLineTests {
    private let now: Int64 = {
        let noon = Calendar.current.date(bySettingHour: 12, minute: 0, second: 0, of: Date()) ?? Date()
        return Int64(noon.timeIntervalSince1970 * 1000)
    }()

    @Test func aThreadSaysHowItStartedAndWhen() {
        let nine = now - 3 * 3_600_000
        #expect(StartLine.words("Started by you", by: "you", ms: nine, now: now) == "Started by you, \(Fmt.clock(nine))")
        let before = nine - 24 * 3_600_000
        #expect(StartLine.words("Started by you", by: "you", ms: before, now: now) == "Started by you, yesterday \(Fmt.clock(before))")
        #expect(StartLine.words("Started by you", by: "you", ms: 0, now: now) == "Started by you")
    }

    @Test func aScheduledThreadsWordsHoldTheTimeAlready() {
        let words = StartLine.words("Scheduled \u{00B7} Every day at 9:00", by: "schedule", ms: now, now: now)
        #expect(words == "Scheduled, Every day at 9:00")
    }
}

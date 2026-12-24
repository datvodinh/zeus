import AppRules
import Foundation
import Testing

struct FmtTests {
    private let now: Int64 = {
        let noon = Calendar.current.date(bySettingHour: 12, minute: 0, second: 0, of: Date()) ?? Date()
        return Int64(noon.timeIntervalSince1970 * 1000)
    }()
    private let minute: Int64 = 60_000
    private var day: Int64 { 24 * 60 * minute }

    private func at(_ hour: Int, _ minutes: Int) -> Int64 { now + (Int64(hour - 12) * 60 + Int64(minutes)) * minute }

    @Test func aClockHasNoLeadingZero() {
        #expect(Fmt.clock(at(9, 5)) == "9:05")
        #expect(Fmt.clock(at(0, 30)) == "0:30")
        #expect(Fmt.clock(at(18, 0)) == "18:00")
        #expect(Fmt.clock(0).isEmpty)
    }

    @Test func ageRoundsToTheLargestUnit() {
        #expect(Fmt.age(now - 30_000, now: now) == "now")
        #expect(Fmt.age(now + 5 * minute, now: now) == "now")
        #expect(Fmt.age(now - 5 * minute, now: now) == "5 min")
        #expect(Fmt.age(now - 90_000, now: now) == "2 min")
        #expect(Fmt.age(now - 59 * minute - 50_000, now: now) == "1 h")
        #expect(Fmt.age(now - 2 * 60 * minute, now: now) == "2 h")
        #expect(Fmt.age(now - 3 * day, now: now) == "3 d")
    }

    @Test func howLongItTook() {
        #expect(Fmt.took(200) == "1 s")
        #expect(Fmt.took(42_000) == "42 s")
        #expect(Fmt.took(12 * minute) == "12 min")
        #expect(Fmt.took(2 * 60 * minute) == "2 h")
        #expect(Fmt.took(75 * minute) == "1 h 15 min")
    }

    @Test func minutesLeft() {
        #expect(Fmt.minutesLeft(now + 30 * minute, now: now) == "30 min left")
        #expect(Fmt.minutesLeft(now + 90 * minute, now: now) == "2 h left")
        #expect(Fmt.minutesLeft(now - minute, now: now) == "0 min left")
    }

    @Test func daysInAWord() {
        let weekday = Fmt.date(now - 3 * day).formatted(.dateTime.weekday(.wide))
        #expect(Fmt.day(now, now: now) == "Today")
        #expect(Fmt.day(now + day, now: now) == "Tomorrow")
        #expect(Fmt.day(now - day, now: now) == "Yesterday")
        #expect(Fmt.day(now - 3 * day, now: now) == weekday)
        #expect(Fmt.day(now - 30 * day, now: now) == Fmt.date(now - 30 * day).formatted(.dateTime.month(.abbreviated).day()))
        #expect(Fmt.day(0, now: now).isEmpty)
    }

    @Test func pointsInTime() {
        #expect(Fmt.dayTime(at(9, 5), now: now) == "Today 9:05")
        #expect(Fmt.dayTime(at(9, 5) + day, now: now) == "Tomorrow 9:05")
        #expect(Fmt.mark(at(9, 5), now: now) == "9:05")
        #expect(Fmt.mark(at(9, 5) - day, now: now) == "Yesterday 9:05")
        #expect(Fmt.when(at(9, 5), now: now) == "9:05")
        #expect(Fmt.when(now - 3 * day, now: now) == Fmt.date(now - 3 * day).formatted(.dateTime.weekday(.abbreviated)))
        #expect(Fmt.midway("Tomorrow 9:05") == "tomorrow 9:05")
        #expect(Fmt.midway("Friday 9:05") == "Friday 9:05")
        #expect(Fmt.offSince(at(8, 20), now: now) == "Offline since 8:20")
        #expect(Fmt.offSince(at(8, 20) - day, now: now) == "Offline since yesterday 8:20")
        #expect(Fmt.offSince(0, now: now) == "Offline")
    }

    @Test func names() {
        #expect(Fmt.initials("Ada Lovelace") == "AL")
        #expect(Fmt.initials("ada") == "AD")
        #expect(Fmt.initials("  grace  hopper  ") == "GH")
        #expect(Fmt.initials("x") == "X")
        #expect(Fmt.initials("").isEmpty)
        #expect(Fmt.offline(["linux-02"]) == "linux-02 is offline")
        #expect(Fmt.offline(["a", "b", "c"]) == "a, b and c are offline")
    }

    @Test func namesOfHarnessesAndSignIns() {
        #expect(Fmt.harness("claude-code") == "Claude Code")
        #expect(Fmt.harness("something-new") == "something-new")
        #expect(Fmt.loginName("codex") == "ChatGPT")
        #expect(Fmt.loginName("script") == "Script")
    }

    @MainActor @Test func modelNames() {
        #expect(Fmt.model("") == "Default")
        #expect(Fmt.model("unlisted-model") == "unlisted-model")
    }
}

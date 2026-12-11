import AppRules
import Foundation
import Testing

/// `Fmt` as the boards write it. Clock times follow the device's locale, so they are compared with `Fmt.clock` itself.
struct FmtTests {
    private let now: Int64 = {
        let noon = Calendar.current.date(bySettingHour: 12, minute: 0, second: 0, of: Date()) ?? Date()
        return Int64(noon.timeIntervalSince1970 * 1000)
    }()
    private let minute: Int64 = 60_000

    @Test func ageRoundsToTheLargestUnit() {
        #expect(Fmt.age(now - 30_000, now: now) == "now")
        #expect(Fmt.age(now + 5 * minute, now: now) == "now")
        #expect(Fmt.age(now - 5 * minute, now: now) == "5m")
        #expect(Fmt.age(now - 90_000, now: now) == "2m")
        #expect(Fmt.age(now - 59 * minute - 50_000, now: now) == "1h")
        #expect(Fmt.age(now - 2 * 60 * minute, now: now) == "2h")
        #expect(Fmt.age(now - 3 * 24 * 60 * minute, now: now) == "3d")
    }

    @Test func minutesLeft() {
        #expect(Fmt.minutesLeft(now + 30 * minute, now: now) == "30 min left")
        #expect(Fmt.minutesLeft(now + 90 * minute, now: now) == "2 h left")
        #expect(Fmt.minutesLeft(now - minute, now: now) == "0 min left")
    }

    @Test func initials() {
        #expect(Fmt.initials("Ada Lovelace") == "AL")
        #expect(Fmt.initials("ada") == "AD")
        #expect(Fmt.initials("  grace  hopper  ") == "GH")
        #expect(Fmt.initials("x") == "X")
        #expect(Fmt.initials("").isEmpty)
    }

    @Test func daysInAWord() {
        let day = 24 * 60 * minute
        #expect(Fmt.day(now, now: now) == "Today")
        #expect(Fmt.day(now - day, now: now) == "Yesterday")
        #expect(!["Today", "Yesterday", ""].contains(Fmt.day(now - 3 * day, now: now)))
        #expect(Fmt.day(0, now: now).isEmpty)
    }

    @Test func pointsInTime() {
        let day = 24 * 60 * minute
        #expect(Fmt.clock(0).isEmpty)
        #expect(Fmt.since(now, now: now) == Fmt.clock(now))
        #expect(Fmt.since(now - 3 * day, now: now) == Fmt.day(now - 3 * day, now: now))
        #expect(Fmt.mark(now, now: Fmt.date(now)) == Fmt.clock(now))
        #expect(Fmt.mark(now - day, now: Fmt.date(now)) == "Yesterday \(Fmt.clock(now - day))")
        #expect(Fmt.dayTime(now, now: now) == "Today, \(Fmt.clock(now))")
        #expect(Fmt.dayTime(now + day, now: now) == "Tomorrow \(Fmt.clock(now + day))")
        #expect(Fmt.dayTime(now - day, now: now) == "Yesterday, \(Fmt.clock(now - day))")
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

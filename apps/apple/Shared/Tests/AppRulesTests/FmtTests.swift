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

    @Test func aClockIsTheDevicesOwn() {
        let whole = Locale(identifier: "en_GB")
        let halves = Locale(identifier: "en_US")
        #expect(Fmt.clock(at(9, 5), whole) == "9:05")
        #expect(Fmt.clock(at(0, 30), whole) == "0:30")
        #expect(Fmt.clock(at(18, 0), whole) == "18:00")
        #expect(Fmt.clock(at(18, 5), halves).hasPrefix("6:05"))
        #expect(Fmt.clock(at(18, 5), halves).hasSuffix("PM"))
        #expect(Fmt.clock(written: "07:00") == Fmt.clock(hour: 7, minute: 0))
        #expect(Fmt.clock(0).isEmpty)
    }

    @Test func whatFailedIsSaidWithWhy() {
        #expect(Fmt.because("Not sent", "Mini isn't here") == "Not sent: Mini isn\u{2019}t here")
        #expect(Fmt.because("Not sent", "") == "Not sent")
    }

    @Test func aSpanLeavesOutTheMinutesOfAFullHour() {
        let said = Fmt.span("22:00-07:30", Locale(identifier: "en_US")).replacing(/\s/, with: " ")
        #expect(said == "10 PM to 7:30 AM")
        #expect(Fmt.span("22:00-07:00", Locale(identifier: "en_GB")) == "22:00 to 7:00")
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
        let five = Fmt.clock(at(9, 5))
        #expect(Fmt.dayTime(at(9, 5), now: now) == "Today \(five)")
        #expect(Fmt.dayTime(at(9, 5) + day, now: now) == "Tomorrow \(five)")
        #expect(Fmt.mark(at(9, 5), now: now) == five)
        #expect(Fmt.mark(at(9, 5) - day, now: now) == "Yesterday \(five)")
        #expect(Fmt.when(at(9, 5), now: now) == five)
        #expect(Fmt.when(now - 3 * day, now: now) == Fmt.date(now - 3 * day).formatted(.dateTime.weekday(.abbreviated)))
        #expect(Fmt.midway("Tomorrow 9:05") == "tomorrow 9:05")
        #expect(Fmt.midway("Friday 9:05") == "Friday 9:05")
        #expect(Fmt.offSince(at(9, 5), now: now) == "Offline since \(five)")
        #expect(Fmt.offSince(at(9, 5) - day, now: now) == "Offline since yesterday \(five)")
        #expect(Fmt.offSince(0, now: now) == "Offline")
    }

    @Test func whenAThreadWasDone() {
        #expect(Fmt.done(at(9, 5), now: now) == "Done at \(Fmt.clock(at(9, 5)))")
        #expect(Fmt.done(at(9, 5) - day, now: now) == "Done yesterday")
        #expect(Fmt.done(now - 30 * day, now: now) == "Done \(Fmt.day(now - 30 * day, now: now))")
        #expect(Fmt.done(0, now: now) == "Done")
    }

    @Test func offlineNames() {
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

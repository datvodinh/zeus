import Testing

@testable import AppRules

struct RhythmTests {
    @Test(arguments: [
        (Rhythm.Times(cron: "0 8 * * *"), Repeat.daily, "Every day"),
        (Rhythm.Times(cron: "30 9 * * 1-5"), .weekdays, "Weekdays"),
        (Rhythm.Times(cron: "0 6 * * 7"), .weekly, "Every Sunday"),
        (Rhythm.Times(cron: "5 * * * *"), .hourly, "Every hour"),
        (Rhythm.Times(every: "1h"), .every, "Every hour"),
        (Rhythm.Times(every: "1h30m"), .every, "Every 1 hour 30 min"),
        (Rhythm.Times(at: 1_798_000_000_000), .once, "Once")
    ])
    func readsAndWritesTheSameTimes(times: Rhythm.Times, repeats: Repeat, words: String) {
        let rhythm = Rhythm(times)
        #expect(rhythm.repeats == repeats)
        #expect(rhythm.words() == words)
        let back = rhythm.times
        #expect(back == (times.cron == "0 6 * * 7" ? Rhythm.Times(cron: "0 6 * * 0") : times))
    }

    @Test(arguments: ["0 8 1 * *", "0 8-18 * * *", "*/5 * * * *", "0 8 * * 1,3", "0 * * * 1", "nonsense"])
    func keepsACronOfItsOwn(cron: String) {
        let rhythm = Rhythm(Rhythm.Times(cron: cron))
        #expect(rhythm.repeats == .cron)
        #expect(rhythm.times == Rhythm.Times(cron: cron))
        #expect(rhythm.words(label: "daily 8 AM") == "daily 8 AM")
        #expect(rhythm.words() == cron)
    }

    @Test func namesASpan() {
        #expect(Rhythm.spans.map(Rhythm.span) == ["5 min", "15 min", "30 min", "hour", "2 hours", "6 hours", "12 hours"])
        #expect(Rhythm.span("90s") == "90s")
    }
}

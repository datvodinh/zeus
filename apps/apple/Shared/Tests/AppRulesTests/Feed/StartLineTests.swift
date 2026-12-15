import AppRules
import Testing

/// The line above a thread's start says who started it and when.
struct StartLineTests {
    @Test func aStartNamesWhoStartedItThenTheTime() {
        #expect(StartLine.words(title: "Started from the project chat", by: "coordinator", when: "11:58") == "Started from the project chat · 11:58")
        #expect(StartLine.words(title: "Started by you", by: "you", when: "Yesterday 14:20") == "Started by you · Yesterday 14:20")
        #expect(StartLine.words(title: "Started", by: "", when: "09:00") == "Started · 09:00")
    }

    @Test func aSchedulesLineStandsAlone() {
        #expect(StartLine.words(title: "Scheduled · daily 8 AM", by: "schedule", when: "08:00") == "Scheduled · daily 8 AM")
    }

    @Test func aStartWithNoTimeIsItsTitle() {
        #expect(StartLine.words(title: "Started by you", by: "you", when: "") == "Started by you")
    }
}

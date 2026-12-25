import Foundation
import Testing

@testable import AppRules

struct AgendaDaysTests {
    private let now = Int64((Calendar.current.date(bySettingHour: 13, minute: 0, second: 0, of: .now) ?? .now).timeIntervalSince1970 * 1000)
    private let hour: Int64 = 3_600_000
    private let day: Int64 = 86_400_000

    @Test func laysTheDaysOut() {
        let agenda = AgendaDays(
            [
                .init(id: "a", name: "Report", state: "active", times: [now + 2 * hour, now + 3 * hour, now + day, now + 8 * day]),
                .init(id: "b", name: "Backup", state: "active", times: [now + 2 * hour]),
                .init(id: "c", name: "New", state: "pending_approval", times: [now + hour]),
                .init(id: "d", name: "Off", state: "paused", times: [now + hour])
            ], now: now)
        #expect(agenda.waits.map(\.item) == ["c"])
        #expect(agenda.next.map(\.item) == ["b", "a"])
        #expect(agenda.later.map(\.id).first == "Tomorrow")
        #expect(agenda.later.map(\.slots.count) == [1, 1])
        #expect(agenda.past.isEmpty)
    }

    @Test func showsTheLastRunOfToday() {
        let agenda = AgendaDays(
            [
                .init(id: "a", name: "Report", state: "active", runs: [.init(id: "2", state: "succeeded", at: now - hour), .init(id: "1", state: "failed", at: now - 2 * hour)]),
                .init(id: "b", name: "Late", state: "active", runs: [.init(id: "3", state: "failed", at: now - 16 * hour)]),
                .init(id: "c", name: "Old", state: "active", runs: [.init(id: "4", state: "failed", at: now - 3 * day)]),
                .init(
                    id: "d", name: "Mended", state: "active",
                    runs: [.init(id: "6", state: "succeeded", at: now - 40 * hour), .init(id: "5", state: "failed", at: now - 16 * hour)]),
                .init(id: "e", name: "Live", state: "active", runs: [.init(id: "7", state: "running", at: now - 30 * hour, started: now - 5 * hour)])
            ], now: now)
        #expect(agenda.past.map(\.run) == ["3", "7", "2"])
        #expect(agenda.past.map(\.ms) == [now - 16 * hour, now - 5 * hour, now - hour])
    }

    @Test func theDaysAreOneListAndASlotIsTheSameRowTheDayAfter() {
        let items: [AgendaDays.Item] = [
            .init(
                id: "a", name: "Report", state: "active", runs: [.init(id: "1", state: "succeeded", at: now - hour)],
                times: [now + 2 * hour, now + day + 2 * hour]),
            .init(id: "b", name: "New", state: "pending_approval")
        ]
        let slot = "n:a:\(now + day + 2 * hour)"
        let today = AgendaDays(items, now: now).lines.map(\.id)
        #expect(today == ["day Today", "r:1", "now", "n:a:\(now + 2 * hour)", "day Tomorrow", slot, "day Not started", "w:b"])
        let after = AgendaDays(items, now: now + day).lines.map(\.id)
        #expect(after.contains(slot) && !after.contains("day Tomorrow"))
        #expect(Set(after).count == after.count)
    }

    @Test func marksTheDay() {
        let steady = AgendaDays.Item(
            id: "a", name: "Poll", state: "active", runs: [.init(id: "1", state: "failed", at: now - hour), .init(id: "2", state: "running", at: now)],
            times: [now + hour, now + 2 * hour], steady: true)
        let marks = DayMark.marks(steady, now: now)
        #expect(marks.map(\.kind) == [.bad, .next] + Array(repeating: .later, count: 9))
        #expect(marks.allSatisfy { $0.at >= 0 && $0.at < 1 })
        #expect(abs(DayMark.part(now) - 13.0 / 24) < 0.05)
        let paused = AgendaDays.Item(id: "b", name: "Off", state: "paused", times: [now + hour])
        #expect(DayMark.marks(paused, now: now).isEmpty)
    }
}

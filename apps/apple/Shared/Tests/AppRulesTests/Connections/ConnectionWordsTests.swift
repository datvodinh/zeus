import AppRules
import Foundation
import Testing

/// The Connections page's words (connectors P8): a row says where a connection is allowed, never a lease; the GitHub
/// token is not a connection; each confirmation says what is lost.
struct ConnectionWordsTests {
    private let now: Int64 = {
        let noon = Calendar.current.date(bySettingHour: 12, minute: 0, second: 0, of: Date()) ?? Date()
        return Int64(noon.timeIntervalSince1970 * 1000)
    }()
    private let minute: Int64 = 60_000

    @Test func onlyConnectionsAreListed() {
        #expect(ConnectionWords.listed(kind: "connection"))
        for k in ["github_token", "env_var", ""] { #expect(!ConnectionWords.listed(kind: k), "\(k)") }
    }

    @Test func aRowSaysWhereItIsAllowed() {
        #expect(ConnectionWords.allowedIn(threads: 2, schedules: 1) == "Allowed in 2 threads · 1 schedule")
        #expect(ConnectionWords.allowedIn(threads: 1, schedules: 0) == "Allowed in 1 thread")
        #expect(ConnectionWords.allowedIn(threads: 0, schedules: 1) == "Allowed in 1 schedule")
        #expect(ConnectionWords.allowedIn(threads: 0, schedules: 3) == "Allowed in 3 schedules")
        #expect(ConnectionWords.allowedIn(threads: 0, schedules: 0) == "Not allowed anywhere yet")
    }

    @Test func aRowShowsTheFirstLineOfWhatItIsFor() {
        #expect(ConnectionWords.firstLine("Stripe, test mode.\nUse the test keys only.") == "Stripe, test mode.")
        #expect(ConnectionWords.firstLine("\n  \n  Reads errors  \nmore") == "Reads errors")
        #expect(ConnectionWords.firstLine("one line") == "one line")
        #expect(ConnectionWords.firstLine(" \n ").isEmpty)
    }

    @Test func aThreadSaysWhenItWasAllowed() {
        #expect(ConnectionWords.thread(project: "Billing web", sinceMs: now - 2 * 60 * minute, now: now) == "Billing web · thread · allowed 2 h ago")
        #expect(ConnectionWords.thread(project: "Billing web", sinceMs: now - 5 * minute, now: now) == "Billing web · thread · allowed 5 min ago")
        #expect(ConnectionWords.thread(project: "Billing web", sinceMs: now - 10_000, now: now) == "Billing web · thread · allowed just now")
        let day: Int64 = 24 * 60 * minute
        #expect(ConnectionWords.thread(project: "Ops", sinceMs: now - day, now: now) == "Ops · thread · allowed yesterday")
        let old = now - 5 * day
        #expect(ConnectionWords.thread(project: "Ops", sinceMs: old, now: now) == "Ops · thread · allowed \(Fmt.day(old, now: now))")
        #expect(ConnectionWords.thread(project: "", sinceMs: 0, now: now) == "thread")
    }

    @Test func aScheduleSaysWhenItWasSaved() {
        let old = now - 5 * 24 * 60 * minute
        #expect(ConnectionWords.schedule(project: "Billing web", sinceMs: old, now: now) == "Billing web · schedule · saved \(Fmt.day(old, now: now))")
        #expect(ConnectionWords.schedule(project: "Ops", sinceMs: now - minute, now: now) == "Ops · schedule · saved today")
    }

    @Test func revokeInAThreadAsksOnce() {
        #expect(ConnectionWords.revokeTitle(name: "stripe", thread: "Fix refund rounding") == "Revoke stripe in \u{201C}Fix refund rounding\u{201D}?")
        #expect(
            ConnectionWords.revokeMessage(name: "stripe")
                == "Its run stops and its file goes. The thread asks you again the next time it needs stripe.")
    }

    @Test func revokeEverywhereKeepsTheSchedules() {
        #expect(ConnectionWords.revokeAllTitle(name: "stripe") == "Revoke stripe everywhere?")
        #expect(
            ConnectionWords.revokeAllMessage(threads: 2)
                == "2 threads lose it and ask again. Schedules that name it keep it: change them in Schedules.")
        #expect(
            ConnectionWords.revokeAllMessage(threads: 1)
                == "1 thread loses it and asks again. Schedules that name it keep it: change them in Schedules.")
    }

    @Test func deleteSaysWhatIsLost() {
        #expect(ConnectionWords.deleteTitle(name: "stripe") == "Delete stripe?")
        #expect(
            ConnectionWords.deleteMessage(threads: 2, schedules: 1)
                == "2 threads lose it, 1 schedule no longer names it, and its values are deleted from the vault.")
        #expect(
            ConnectionWords.deleteMessage(threads: 1, schedules: 2)
                == "1 thread loses it, 2 schedules no longer name it, and its values are deleted from the vault.")
        #expect(ConnectionWords.deleteMessage(threads: 3, schedules: 0) == "3 threads lose it, and its values are deleted from the vault.")
        #expect(ConnectionWords.deleteMessage(threads: 0, schedules: 1) == "1 schedule no longer names it, and its values are deleted from the vault.")
        #expect(ConnectionWords.deleteMessage(threads: 0, schedules: 0) == "Its values are deleted from the vault.")
    }

    @Test func theGitHubTokenIsRepositoryAccess() {
        #expect(ConnectionWords.githubAccess(login: "octocat") == "octocat · Repository access")
        #expect(ConnectionWords.githubAccess(login: "") == "GitHub · Repository access")
    }
}

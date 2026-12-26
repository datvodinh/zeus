import AppRules
import Foundation
import Testing

struct AgentPlaceTests {
    private func place(_ change: (inout AgentPlace) -> Void) -> AgentPlace {
        var place = AgentPlace()
        change(&place)
        return place
    }

    @Test func eachAgentSaysWhereItStandsAndTheListFollows() {
        let list = [
            place { $0.host = 0 },
            place {
                $0.host = 1
                $0.before = AgentPlace.short("claude-code")
            },
            place { $0.on = ["Studio", "Mini"] },
            place {
                $0.on = ["Studio", "Mini"]
                $0.signed = ["Studio"]
            },
            place {
                $0.on = ["Studio"]
                $0.out = true
            },
            place { $0.found = ["Mini"] },
            place { $0.found = ["Mini", "Studio"] },
            place { _ in }
        ]
        #expect(
            list.map(\.line) == [
                "Runs your projects", "Steps in when Claude is busy", "On 2 machines", "On Studio", "Not signed in", "Found on Mini",
                "Found on 2 machines", "Not on a machine yet"
            ])
        #expect(list.map(\.rank) == [0, 1, 100, 100, 200, 250, 250, 300])
    }

    @Test func aReachedLimitAndAHostNobodySignedInToAreSaidFirst() {
        let until = Int64((Calendar.current.date(bySettingHour: 15, minute: 30, second: 0, of: Date()) ?? Date()).timeIntervalSince1970 * 1000)
        let limited = place {
            $0.host = 0
            $0.noLogin = true
            $0.until = until
        }
        #expect(limited.line == "At its limit until \(Fmt.clock(until))")
        #expect(
            place {
                $0.host = 0
                $0.noLogin = true
            }.line == "No machine is signed in")
    }

    @Test func aWindowWhoseTimeHasComeCountsFromZeroAgain() {
        let now = Fmt.nowMs()
        #expect(Limit(used: 0.9, resetsMs: now - 1, now: now) == Limit(used: 0, resetsMs: 0, now: now))
        #expect(Limit(used: 0.376, resetsMs: 0, now: now).words(now: now) == "38%")
        let later = now + 3 * 24 * 3_600_000
        #expect(Limit(used: 0.12, resetsMs: later, now: now).words(now: now) == "12%, resets \(Fmt.mark(later, now: now))")
    }

    @Test func turningAnAgentOnPutsItFirstWithTheModelsItHad() {
        let order = HostOrder<String>(harness: { String($0.prefix { $0 != ":" }) }, new: { "\($0):" })
        let hosts = ["codex:gpt", "claude-code:opus", "claude-code:sonnet"]
        #expect(order.turn(hosts, "claude-code", on: true) == ["claude-code:opus", "claude-code:sonnet", "codex:gpt"])
        #expect(order.turn(hosts, "opencode", on: true).first == "opencode:")
        #expect(order.turn(hosts, "claude-code", on: false) == ["codex:gpt"])
        #expect(HostOrder.moved(hosts, from: 2, to: 0) == ["claude-code:sonnet", "codex:gpt", "claude-code:opus"])
        #expect(HostOrder.moved(hosts, from: 0, to: 3) == hosts)
    }

    @Test func aRowKeepsItsNameWhenItMovesAndTwoOfOneAgentHaveTheirOwn() {
        #expect(HostOrder<String>.keys(["codex", "claude-code", "claude-code"]) == ["codex 1", "claude-code 1", "claude-code 2"])
        #expect(HostOrder<String>.keys(["claude-code", "codex", "claude-code"]) == ["claude-code 1", "codex 1", "claude-code 2"])
    }
}

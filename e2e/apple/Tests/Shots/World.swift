import Foundation

/// The workspace the design's pictures show: threads at work, done, failed and asking, files, artifacts, a pull
/// request, schedules that ran, connections, and machines that are on, off and waiting to be let in.
struct World {
    var billing = ""
    var threads: [String: String] = [:]
}

@MainActor
extension Broker {
    func world() async throws -> World {
        var settings = try await settings()
        settings["maxParallelPerSubscription"] = 12
        settings["onboarded"] = true
        _ = try await self.do(["settingsSet": settings])

        let billing = try await project(
            "Billing web", extra: ["repository": "acme/web", "makeRepository": false, "avatar": "flower.honey.mug"])
        var others: [String] = []
        for (name, look) in [
            ("Payments", "shades.coral.camera"), ("Docs site", "glasses.sky.books"), ("Data reports", "headphones.grape.laptop"),
            ("Mobile app", "hard-hat.mint.wrench"), ("Landing page", "beanie.rose.brush")
        ] {
            others.append(try await project(name, extra: ["avatar": look]))
        }
        try await coordinator(WorldScripts.coordinator)
        let studio = try await machine(
            "mac-studio", scenario: WorldScripts.worker, hostScripts: true, repos: ["acme/web"], hostScreen: true)
        try await stepUp()
        _ = try? await self.do(["machineDecide": ["machine": studio, "decision": "update", "hostScreen": true]])
        try await machine("linux-02", scenario: WorldScripts.worker, hostScripts: true, repos: ["acme/web"])

        for (words, wait) in [
            ("Make me charts for Q4", 9.0), ("Update the docs", 4), ("Rename it and push", 8),
            ("The checkout button does nothing on Safari. Can you look?", 6), ("The receipt emails are too long.", 4),
            ("Write the files", 4), ("Do the receipts match?", 5), ("Some customers were charged twice on the 14th.", 6),
            ("Look at the screen", 8), ("Which account pays?", 3)
        ] {
            try await chat(billing, words)
            try await Task.sleep(for: .seconds(wait))
        }
        try? await pull("acme/web#1", GitScenarios.refund(["title": "Say the amount on the pay button", "head": "pay-button"]))
        try await chat(others[0], "Which account pays?")
        try await chat(others[1], "Morning. What is new?")
        try await schedules(billing, others)
        try await connections()

        try await self.machine("windows-pc", scenario: WorldScripts.worker)
        try await turnOff("windows-pc")

        let list = ((try await self.do(["threadList": ["project": billing]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
        var threads: [String: String] = [:]
        for t in list { if let id = t["id"] as? String, let title = t["title"] as? String { threads[title] = id } }
        print("SHOTS: threads \(list.map { "\($0["title"] ?? "") \($0["state"] ?? "")" })")
        return World(billing: billing, threads: threads)
    }

    /// A machine that asks to join; its code runs out after some minutes, so a walk makes it when it needs it.
    func asksToJoin(_ name: String) async throws {
        let made = try await self.do(["setupCodeCreate": ["name": name, "role": "computer"]])
        try await pair((made["setupCode"] as? JSON)?["code"] as? String ?? "", name: name)
    }

    private func schedules(_ billing: String, _ others: [String]) async throws {
        let all: [(String, JSON)] = [
            (billing, ["name": "Nightly backup", "kind": "script", "run": "echo backup-ok && echo 3 files", "cron": "0 2 * * *"]),
            (others[0], ["name": "Refresh the cache", "kind": "script", "run": "echo 'The disk was full' >&2; exit 1", "every": "1h"]),
            (others[2], ["name": "Order totals", "kind": "script", "run": "echo ok", "cron": "0 7 * * *"]),
            (
                billing,
                [
                    "name": "Refund totals", "kind": "agent", "goal": "Add up today\u{2019}s refunds and tell me if one is over $1,000.",
                    "cron": "0 18 * * 1-5"
                ]
            ),
            (others[1], ["name": "Week in review", "kind": "agent", "goal": "Say in five lines what changed this week.", "cron": "0 9 * * 5"])
        ]
        var scripts: [String] = []
        for (project, more) in all {
            let base: JSON = ["project": project, "tz": TimeZone.current.identifier, "timeoutS": 600, "notify": "on_failure"]
            let made = try? await self.do(["scheduleSet": ["schedule": base.merging(more) { _, new in new }]])
            if more["kind"] as? String == "script", let id = (made?["schedule"] as? JSON)?["id"] as? String { scripts.append(id) }
        }
        for _ in 0..<3 {
            for id in scripts {
                try? await scheduleAct(id, "run_now")
                try await Task.sleep(for: .milliseconds(800))
            }
        }
    }

    private func connections() async throws {
        for (name, host, about) in [
            ("stripe", "api.stripe.com", "Stripe, to pay refunds."), ("deploy-token", "deploy.acme.dev", "Deploys the billing web app."),
            ("production-db", "db.acme.dev", "Reads the production database.")
        ] {
            let key = name.replacingOccurrences(of: "-", with: "_").uppercased() + "_KEY"
            _ = try? await self.do([
                "credentialSet": [
                    "kind": "connection", "name": name, "hosts": [host], "description": about,
                    "values": [["key": key, "value": "e2e-not-a-secret-0001"]]
                ]
            ])
        }
    }
}

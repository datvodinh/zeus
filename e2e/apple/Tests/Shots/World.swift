import Foundation

/// The workspace the design's pictures show: threads at work, done, failed and asking, files, artifacts, a pull
/// request, schedules that ran, connections, and machines that are on, off and waiting to be let in.
@MainActor
extension Broker {
    nonisolated private static func list(_ key: String) -> [JSON] { WorldScripts.data[key] as? [JSON] ?? [] }

    nonisolated private static func pullRequest() -> JSON { (WorldScripts.data["pull"] as? JSON)?["pull"] as? JSON ?? [:] }

    nonisolated private static func schedule(_ i: Int, in projects: [String]) -> JSON {
        var schedule = list("schedules")[i]
        let of = schedule.removeValue(forKey: "in") as? Int ?? 0
        schedule.merge(["project": projects[of], "tz": TimeZone.current.identifier, "timeoutS": 600, "notify": "on_failure"]) { old, _ in old }
        return schedule
    }

    func world() async throws {
        var settings = try await settings()
        settings["maxParallelPerSubscription"] = 12
        settings["onboarded"] = true
        _ = try await self.do(["settingsSet": settings])

        var projects: [String] = []
        for p in Self.list("projects") {
            var extra: JSON = ["avatar": p["look"] as? String ?? ""]
            if let repository = p["repository"] as? String {
                extra["repository"] = repository
                extra["makeRepository"] = false
            }
            projects.append(try await project(p["name"] as? String ?? "", extra: extra))
        }
        try await coordinator(WorldScripts.coordinator)
        let studio = try await machine(
            "mac-studio", scenario: WorldScripts.worker, hostScripts: true, repos: ["acme/web"], hostScreen: true)
        try await stepUp()
        _ = try? await self.do(["machineDecide": ["machine": studio, "decision": "update", "hostScreen": true]])
        try await machine(
            "linux-02", scenario: WorldScripts.worker, hostScripts: true, repos: ["acme/web"],
            harnesses: ["claude-code", "codex", "computer-use"], extraEnv: ["FAKE_CODEX_SIGNED_OUT=1"])

        for say in Self.list("says") {
            try await chat(projects[0], say["text"] as? String ?? "")
            try await Task.sleep(for: .seconds(say["wait"] as? Int ?? 4))
        }
        try? await pull("acme/web#1", Self.pullRequest())
        try await chat(projects[1], "Which account pays?")
        try await chat(projects[2], "Morning. What is new?")
        try await schedules(projects)
        try await connections()

        try await machine("windows-pc", scenario: WorldScripts.worker)
        try await turnOff("windows-pc")

        let threads = ((try await self.do(["threadList": ["project": projects[0]]])["threads"] as? JSON)?["threads"] as? [JSON]) ?? []
        print("SHOTS: threads \(threads.map { "\($0["title"] ?? "") \($0["state"] ?? "")" })")
    }

    /// A machine that asks to join; its code runs out after some minutes, so a walk makes it when it needs it.
    func asksToJoin(_ name: String) async throws {
        let made = try await self.do(["setupCodeCreate": ["name": name, "role": "computer"]])
        try await pair((made["setupCode"] as? JSON)?["code"] as? String ?? "", name: name)
    }

    private func schedules(_ projects: [String]) async throws {
        var scripts: [String] = []
        for i in Self.list("schedules").indices {
            let made = try? await self.do(["scheduleSet": ["schedule": Self.schedule(i, in: projects)]])
            let kept = made?["schedule"] as? JSON
            if kept?["kind"] as? String == "script", let id = kept?["id"] as? String { scripts.append(id) }
        }
        for _ in 0..<3 {
            for id in scripts {
                try? await scheduleAct(id, "run_now")
                try await Task.sleep(for: .milliseconds(800))
            }
        }
    }

    private func connections() async throws {
        for c in Self.list("connections") {
            let name = c["name"] as? String ?? ""
            let host = c["host"] as? String ?? ""
            let about = c["about"] as? String ?? ""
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

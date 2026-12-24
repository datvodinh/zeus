import Foundation

/// The workspace the design's pictures show: threads at work, done, failed and asking, files, artifacts, a pull
/// request, schedules that ran, connections, and machines that are on, off and waiting to be let in.
@MainActor
extension Broker {
    private static func list(_ key: String) -> [JSON] { WorldScripts.data[key] as? [JSON] ?? [] }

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
        try await machine("linux-02", scenario: WorldScripts.worker, hostScripts: true, repos: ["acme/web"])

        for say in Self.list("says") {
            try await chat(projects[0], say["text"] as? String ?? "")
            try await Task.sleep(for: .seconds(say["wait"] as? Int ?? 4))
        }
        if let made = WorldScripts.data["pull"] as? JSON, let id = made["id"] as? String, let what = made["pull"] as? JSON { try? await pull(id, what) }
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
        for var schedule in Self.list("schedules") {
            let of = schedule.removeValue(forKey: "in") as? Int ?? 0
            schedule.merge(["project": projects[of], "tz": TimeZone.current.identifier, "timeoutS": 600, "notify": "on_failure"]) { old, _ in old }
            let made = try? await self.do(["scheduleSet": ["schedule": schedule]])
            if schedule["kind"] as? String == "script", let id = (made?["schedule"] as? JSON)?["id"] as? String { scripts.append(id) }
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
            let key = name.replacingOccurrences(of: "-", with: "_").uppercased() + "_KEY"
            _ = try? await self.do([
                "credentialSet": [
                    "kind": "connection", "name": name, "hosts": [c["host"] ?? ""], "description": c["about"] ?? "",
                    "values": [["key": key, "value": "e2e-not-a-secret-0001"]]
                ]
            ])
        }
    }
}

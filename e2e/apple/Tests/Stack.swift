import Foundation
import XCTest

// The scenarios and fixtures here are JSON kept on one line.
// swiftlint:disable line_length

/// The e2e/go web stack's control API (TEST_RUNNER_E2E_WEB_STACK): fresh brokers with real daemons, the coordinator and
/// fake harnesses, the owner's session cookie, and app requests as the owner.
struct StackError: Error, CustomStringConvertible {
    let description: String
}

typealias JSON = [String: Any]

enum Stack {
    static var control: String {
        guard let s = ProcessInfo.processInfo.environment["E2E_WEB_STACK"], !s.isEmpty else {
            fatalError("E2E_WEB_STACK is not set: start the web stack (see .github/workflows/apple.yml)")
        }
        return s
    }

    /// A call a failed test makes ends it there; `always` is for what tearDown still has to do.
    @discardableResult
    static func call(_ path: String, _ body: Any? = nil, method: String = "POST", always: Bool = false) async throws -> JSON {
        if !always { try Stop.check() }
        // swiftlint:disable:next force_unwrapping - a test fails loudly on a bad control URL
        var req = URLRequest(url: URL(string: control + path)!)
        req.httpMethod = method
        req.timeoutInterval = 300
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if let body { req.httpBody = try JSONSerialization.data(withJSONObject: body) }
        let (data, res) = try await URLSession.shared.data(for: req)
        let obj = (try? JSONSerialization.jsonObject(with: data)) as? JSON ?? [:]
        if let h = res as? HTTPURLResponse, h.statusCode >= 300 {
            throw StackError(description: "\(path): \(obj["error"] ?? h.statusCode)")
        }
        return obj
    }

    /// A control route that answers with plain text, such as a broker's logs.
    static func text(_ path: String) async throws -> String {
        // swiftlint:disable:next force_unwrapping - a test fails loudly on a bad control URL
        var req = URLRequest(url: URL(string: control + path)!)
        req.timeoutInterval = 30
        let (data, _) = try await URLSession.shared.data(for: req)
        return String(decoding: data, as: UTF8.self)
    }
}

final class Broker: @unchecked Sendable {
    let id: String
    let url: String
    let setupToken: String
    var asksFirst = false

    init(id: String, url: String, setupToken: String) {
        self.id = id
        self.url = url
        self.setupToken = setupToken
    }

    static func start(
        github: Bool = false, codeHost: Bool = false, mail: Bool = true, args: [String] = []
    ) async throws -> Broker {
        let r = try await Stack.call(
            "/broker", ["github": github, "codeHost": codeHost, "noMail": !mail, "args": args])
        return Broker(id: r["id"] as? String ?? "", url: r["url"] as? String ?? "", setupToken: r["setupToken"] as? String ?? "")
    }

    func stop() async { _ = try? await Stack.call("/broker/\(id)/stop", always: true) }

    /// The broker's log and each computer's, with the harness calls there.
    func logs() async -> String { (try? await Stack.text("/broker/\(id)/logs")) ?? "" }

    /// Signs the owner up with a software passkey; returns the session cookie for the app.
    func owner() async throws -> String {
        try await Stack.call("/broker/\(id)/owner")["cookie"] as? String ?? ""
    }

    /// Signs in as the owner the app claimed the workspace as, so the broker calls below work.
    func signIn(_ email: String) async throws {
        _ = try await Stack.call("/broker/\(id)/signin", ["email": email])
    }

    /// The owner's recovery codes (the owner is made on first use).
    func recoveryCodes() async throws -> [String] {
        try await Stack.call("/broker/\(id)/owner")["recoveryCodes"] as? [String] ?? []
    }

    func mailCode(_ to: String) async throws -> String {
        for _ in 0..<100 {
            let r = try await Stack.call("/broker/\(id)/mail?to=\(to.addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? to)", method: "GET")
            if let c = r["code"] as? String, !c.isEmpty { return c }
            try await Task.sleep(for: .milliseconds(200))
        }
        throw StackError(description: "no code mailed to \(to)")
    }

    /// One app request as the owner (protojson Request without id).
    @discardableResult
    func `do`(_ req: JSON) async throws -> JSON { try await Stack.call("/broker/\(id)/do", req) }

    /// A new project in a new private repository; with no computer named, the coordinator's is paired first.
    func project(_ name: String, on machine: String = "", extra: JSON = [:]) async throws -> String {
        if machine.isEmpty {
            _ = try await Stack.call("/broker/\(id)/coordinator", ["scenario": #"{"rules":[]}"#, "keep": true])
        }
        let slug = name.lowercased().split { !$0.isLetter && !$0.isNumber }.joined(separator: "-")
        let repository = "acme/\(slug.isEmpty ? "project" : slug)-\(UInt32.random(in: 0..<0xFFFFFF))"
        var create: JSON = ["name": name, "repository": repository, "makeRepository": true]
        if !machine.isEmpty { create["coordinatorMachine"] = machine }
        let r = try await self.do(["projectCreate": create.merging(extra) { _, new in new }])
        try await allow()
        return ((r["project"] as? JSON)?["project"] as? JSON)?["id"] as? String ?? ""
    }

    /// Lets every project always use every paired computer, so a test is about what it shows and not about access.
    /// A test of a project asking for a machine sets `asksFirst` and its projects start with their coordinator's only.
    func allow() async throws {
        if !asksFirst { _ = try await Stack.call("/broker/\(id)/allow") }
    }

    /// Makes a repository on the fake GitHub, as a person does by hand; the broker's GitHub App reaches it.
    @discardableResult
    func repository(_ name: String) async throws -> String {
        try await Stack.call("/broker/\(id)/repository", ["name": name])["repository"] as? String ?? ""
    }

    /// Makes a project look like one from before a project had one repository: none of its own, these in its list.
    func oldProject(_ project: String, repos: [String] = []) async throws {
        try await Stack.call("/broker/\(id)/old-project", ["project": project, "repos": repos])
    }

    func projectNames() async throws -> [String] {
        try await projectList().compactMap { $0["name"] as? String }
    }

    /// The project rows as the broker orders them: pinned first, then by the latest message; archived ones left out.
    func projectList() async throws -> [JSON] {
        ((try await self.do(["projectList": [:]])["projects"] as? JSON)?["projects"] as? [JSON]) ?? []
    }

    func coordinator(_ scenario: String) async throws {
        try await Stack.call("/broker/\(id)/coordinator", ["scenario": scenario])
    }

    func pair(
        _ code: String, name: String, scenario: String = #"{"rules":[]}"#, repos: [String] = [], hostScreen: Bool = false,
        extraEnv: [String] = [], findsTools: Bool = false
    ) async throws {
        try await Stack.call(
            "/broker/\(id)/pair",
            [
                "code": code, "name": name, "scenario": scenario, "apps": [], "env": extraEnv, "commands": "",
                "repos": repos, "hostScreen": hostScreen, "findsTools": findsTools
            ])
    }

    /// Holds up a paired machine's records ("on"), so a project moving to it stays on its way until let go ("off").
    func hold(_ machine: String, _ to: String) async throws {
        try await Stack.call("/broker/\(id)/machine/\(machine)/hold/\(to)")
    }

    /// Writes an empty file in a machine's fake-harness folder: how a test approves a fake CLI's sign-in.
    func touch(_ machine: String, _ file: String) async throws {
        try await Stack.call("/broker/\(id)/machine/\(machine)/touch", ["file": file])
    }

    /// What the broker says about the app's session (signedIn, passkeys, deviceKey).
    func authState() async throws -> JSON {
        try await Stack.call("/broker/\(id)/authstate")
    }

    /// Confirms with the owner's passkey on the app's session, as Face ID would (good for two minutes).
    func stepUp() async throws {
        _ = try await Stack.call("/broker/\(id)/stepup")
    }

    func machines() async throws -> [JSON] {
        ((try await self.do(["machineList": [:]])["machines"] as? JSON)?["machines"] as? [JSON]) ?? []
    }

    /// Pairs a machine with the fake harness and approves it; returns its id.
    @discardableResult
    func machine(
        _ name: String, scenario: String = Scenarios.worker, hostScripts: Bool = false,
        repos: [String] = [], hostScreen: Bool = false, harnesses: [String] = ["claude-code", "computer-use"],
        extraEnv: [String] = [], findsTools: Bool = false
    ) async throws -> String {
        let sc = try await self.do(["setupCodeCreate": ["name": name, "role": "computer"]])
        let code = (sc["setupCode"] as? JSON)?["code"] as? String ?? ""
        try await pair(
            code, name: name, scenario: scenario, repos: repos, hostScreen: hostScreen, extraEnv: extraEnv, findsTools: findsTools)
        var id = ""
        for _ in 0..<200 where id.isEmpty {
            id = try await machines().first { $0["name"] as? String == name }?["id"] as? String ?? ""
            if id.isEmpty { try await Task.sleep(for: .milliseconds(100)) }
        }
        try await stepUp()
        try await self.do(["machineDecide": ["machine": id, "decision": "approve", "harnesses": harnesses]])
        _ = try await Stack.call("/broker/\(self.id)/stepup", ["off": true])
        for _ in 0..<200 {
            if try await machines().first(where: { $0["name"] as? String == name })?["online"] as? Bool == true {
                if hostScripts {
                    try await stepUp()
                    try await self.do(["machineDecide": ["machine": id, "decision": "update", "hostScripts": true]])
                    _ = try await Stack.call("/broker/\(self.id)/stepup", ["off": true])
                }
                try await allow()
                return id
            }
            try await Task.sleep(for: .milliseconds(150))
        }
        throw StackError(description: "\(name) did not come online")
    }

    /// Saves a script schedule in a project; returns its id.
    @discardableResult
    func schedule(_ project: String, _ name: String, run: String, cron: String = "0 8 * * *") async throws -> String {
        let r = try await self.do([
            "scheduleSet": [
                "schedule": [
                    "project": project, "name": name, "kind": "script", "run": run,
                    "cron": cron, "tz": TimeZone.current.identifier
                ]
            ]
        ])
        return (r["schedule"] as? JSON)?["id"] as? String ?? ""
    }

    func scheduleAct(_ id: String, _ action: String) async throws {
        try await self.do(["scheduleAct": ["id": id, "action": action]])
    }

    /// Marks the workspace onboarded, so an empty workspace opens on Projects instead of the first-run steps.
    func onboarded() async throws {
        var s = try await settings()
        s["onboarded"] = true
        _ = try await self.do(["settingsSet": s])
    }

    func settings() async throws -> JSON { (try await self.do(["settingsGet": [:]])["settings"] as? JSON) ?? [:] }

    func approvals() async throws -> [JSON] {
        ((try await self.do(["approvalList": [:]])["approvals"] as? JSON)?["approvals"] as? [JSON]) ?? []
    }

    func credentials() async throws -> [JSON] {
        ((try await self.do(["credentialList": [:]])["credentials"] as? JSON)?["credentials"] as? [JSON]) ?? []
    }

    /// Stores a test connection: one made-up value under the variable its name spells.
    func credential(_ name: String) async throws {
        try await self.do([
            "credentialSet": [
                "kind": "connection", "name": name, "description": "A test connection",
                "values": [["key": name, "value": "e2e-not-a-secret-0001"]]
            ]
        ])
    }

    /// Adds an agent for a harness on the named machines.
    func agent(_ harness: String, machines: [String] = []) async throws {
        try await self.do(["agentSet": ["agent": ["harness": harness, "machines": machines]]])
    }

    /// Uploads a file into a project as the composer does: text, or a gradient PNG of w×h.
    @discardableResult
    func upload(_ project: String, _ name: String, text: String = "", w: Int = 0, h: Int = 0) async throws -> JSON {
        try await Stack.call("/broker/\(id)/upload", ["project": project, "name": name, "text": text, "w": w, "h": h])
    }

    /// The project's files, every folder.
    func files(_ project: String) async throws -> [JSON] {
        ((try await self.do(["filesList": ["project": project, "recursive": true]])["files"] as? JSON)?["files"] as? [JSON]) ?? []
    }

    /// Sends a chat message as the owner (the coordinator answers and may start a thread).
    func chat(_ project: String, _ text: String) async throws {
        try await self.do(["chatSend": ["project": project, "text": text]])
    }
}

/// Scripts for the fake coordinator host and the fake worker harness, as in apps/pwa/e2e/support/scenarios.ts.
enum Scenarios {
    static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start: tagged"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}},{"mcp":"post_message","args":{"text":"On it. I started [it](thread:{{last.thread}}) for you."}}]},
         {"match":["chat.message","which"],"steps":[{"mcp":"request_decision","args":{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx · US","acct_9Qa · EU"],"recommended":0}}]},
         {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Using {{env.text}}."}}]},
         {"match":["chat.message","start:"],"steps":[{"mcp":"post_message","args":{"text":"On it."}},{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
         {"match":["chat.message","say nothing"],"steps":[{"sleep_ms":5000}]},
         {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"Noted."}}]},
         {"match":["thread.idle"],"steps":[{"mcp":"post_message","args":{"text":"{{env.name}} is done."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    /// A coordinator that reads what you write and says nothing, so that your last words stay the end of the chat.
    static let silent = #"{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}"#

    /// "seed files": the coordinator writes a plan, a CSV, invoice notes and a conflict copy, then points at two files.
    static let files = #"""
        {"rules":[
         {"match":["chat.message","seed files"],"steps":[
           {"mcp":"files_write","args":{"path":"outputs/currency-fix-plan.md","text":"# Currency fix plan\n\nThree October invoices were billed in USD for EU customers. Refund the difference, then reissue in EUR.\n\n## Steps\n\n1. Draft corrected invoices\n2. Refund $2,140.18 in Stripe\n3. Email the three customers\n\n```\nacct_1Nx · US · canonical for refunds\n```\n"}},
           {"mcp":"files_write","args":{"path":"outputs/refunds.csv","text":"customer,amount\nAcme,812.40\nLumen,704.18\nOrbit,623.60\n"}},
           {"mcp":"files_write","args":{"path":"invoices/october.md","text":"# October\n\nEU customers sit on acct_9Qa, never refund from it.\n"}},
           {"mcp":"files_write","args":{"path":"invoices/totals.md","text":"Total 2,140.18"}},
           {"mcp":"files_write","args":{"path":"invoices/totals.md","text":"Total 2,140.81","if_version":0}},
           {"mcp":"post_message","args":{"text":"Done. The plan and the refunds are in Outputs.","files":["outputs/currency-fix-plan.md","outputs/refunds.csv"]}}]},
         {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"Noted."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    static let streaming = #"""
        {"rules":[
         {"match":["chat.message","Plan the launch"],"steps":[
           {"think":"The person wants a launch plan. I should look at the threads first and then answer with three steps.","chunk_ms":800},
           {"mcp":"list_threads","args":{}},
           {"text":"Here is the plan: ship the site on Monday, then send the email on Tuesday, then watch the numbers all week.","chunk_ms":500}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    static let screenWorker = #"""
        {"rules":[{"match":["start: screen"],"steps":[
          {"mcp":"computer_screenshot","args":{}},
          {"mcp":"computer_click","args":{"x":300,"y":230,"intent":"fill","why":"focus the field"}},
          {"mcp":"computer_type","args":{"text":"hello from the agent"}},
          {"sleep_ms":90000},
          {"text":"Typed it."}]}]}
        """#

    static let worker = #"""
        {"rules":[
         {"match":["start: fix"],"steps":[
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"now"},{"text":"Open the PR","state":"todo"}]}},
           {"text":"Reproduced. The first listener disables the button, so the second is dropped."},
           {"tool":"Bash","input":{"command":"echo '2 failed, 38 passed'","description":"Run the checkout tests"}},
           {"tool":"Write","input":{"file_path":"pay.ts","content":"btn.addEventListener('pointerup', submit, { once: true })\n"}},
           {"tool":"Bash","input":{"command":"echo '40 passed'","description":"Run them again"}},
           {"mcp":"report_output","args":{"kind":"pr","name":"PR #486","url":"https://example.com/pr/486"}},
           {"mcp":"post_progress","args":{"checklist":[{"text":"Reproduce the bug","state":"done"},{"text":"Fix the handler","state":"done"},{"text":"Open the PR","state":"done"}]}},
           {"text":"Patched: listen to pointerup only."}]},
         {"match":["start: slow"],"steps":[{"text":"Working on it."},{"tool":"Bash","input":{"command":"echo step one","description":"First"}},{"sleep_ms":60000},{"text":"Slow work done."}]},
         {"match":["start: push"],"steps":[{"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Push the branch"}},{"text":"Pushed."}]},
         {"match":[""],"steps":[{"text":"Okay."}]}
        ]}
        """#
}

// swiftlint:enable line_length

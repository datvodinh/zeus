import Foundation
import XCTest

/// The e2e/go web stack's control API (TEST_RUNNER_E2E_WEB_STACK, else 127.0.0.1:47800 where Xcode Cloud starts it):
/// fresh brokers with real daemons, the coordinator and fake harnesses, the owner's session cookie, and app requests as
/// the owner.
struct StackError: Error, CustomStringConvertible {
    let description: String
}

typealias JSON = [String: Any]

enum Stack {
    static var control: String {
        let s = ProcessInfo.processInfo.environment["E2E_WEB_STACK"] ?? ""
        return s.isEmpty ? "http://127.0.0.1:47800" : s
    }

    /// Which tests this run is for and whether it captures the screenshots, from the stack's /config (Xcode Cloud takes
    /// them from the tested commit, docs/xcode-cloud.md). Read once.
    final class Config: @unchecked Sendable {
        var only: [String] = []
        var shots = false
    }

    nonisolated(unsafe) private static var cached: Config?

    static var config: Config {
        if let cached { return cached }
        let c = Config()
        let done = DispatchSemaphore(value: 0)
        URLSession.shared.dataTask(with: URL(string: control + "/config")!) { data, _, _ in
            if let data, let o = (try? JSONSerialization.jsonObject(with: data)) as? JSON {
                c.only = (o["only"] as? [String] ?? []).map { $0.hasPrefix("AppUITests/") ? String($0.dropFirst(11)) : $0 }
                c.shots = ["1", "yes", "true"].contains((o["shots"] as? String ?? "").lowercased())
            }
            done.signal()
        }.resume()
        _ = done.wait(timeout: .now() + 30)
        cached = c
        return c
    }

    /// Classes captured when a shots run names none.
    static let shotClasses = ["ShotsTests", "OnboardingShotsTests", "ActivityShotsTests", "StatesShotsTests", "FilesShotsTests"]

    /// Whether a test is in this run: every test unless the run names classes or Class/test.
    static func selected(_ cls: String, _ test: String) -> Bool {
        var only = config.only.filter { $0 != "all" }
        if only.isEmpty, config.shots { only = shotClasses }
        return only.isEmpty || only.contains(cls) || only.contains("\(cls)/\(test)")
    }

    static func call(_ path: String, _ body: Any? = nil, method: String = "POST") async throws -> JSON {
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
}

final class Broker: @unchecked Sendable {
    let id: String
    let url: String
    let setupToken: String

    init(id: String, url: String, setupToken: String) {
        self.id = id
        self.url = url
        self.setupToken = setupToken
    }

    static func start(github: Bool = false, livekit: Bool = false, livekitDown: Bool = false, args: [String] = []) async throws -> Broker {
        let r = try await Stack.call("/broker", ["github": github, "livekit": livekit, "livekitDown": livekitDown, "args": args])
        return Broker(id: r["id"] as? String ?? "", url: r["url"] as? String ?? "", setupToken: r["setupToken"] as? String ?? "")
    }

    func stop() async { _ = try? await Stack.call("/broker/\(id)/stop") }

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

    func project(_ name: String, env: String = "dev") async throws -> String {
        let r = try await self.do(["projectCreate": ["name": name, "env": env]])
        return ((r["project"] as? JSON)?["project"] as? JSON)?["id"] as? String ?? ""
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

    func pair(_ code: String, name: String, scenario: String = #"{"rules":[]}"#, repos: [String] = [], hostScreen: Bool = false,
              extraEnv: [String] = []) async throws {
        try await Stack.call("/broker/\(id)/pair", ["code": code, "name": name, "scenario": scenario, "apps": [], "env": extraEnv, "commands": "",
                                                     "repos": repos, "hostScreen": hostScreen])
    }

    /// Writes an empty file in a machine's fake-harness folder: how a test approves a fake CLI's sign-in.
    func touch(_ machine: String, _ file: String) async throws {
        try await Stack.call("/broker/\(id)/machine/\(machine)/touch", ["file": file])
    }

    /// Confirms with the owner's passkey on the app's session, as Face ID would (good for two minutes).
    func stepUp() async throws {
        _ = try await Stack.call("/broker/\(id)/stepup")
    }

    func machines() async throws -> [JSON] {
        ((try await self.do(["machineList": [:]])["machines"] as? JSON)?["machines"] as? [JSON]) ?? []
    }

    /// Pairs a machine with the fake harness and approves it in an environment; returns its id.
    @discardableResult
    func machine(_ name: String, scenario: String = Scenarios.worker, env: String = "dev", hostScripts: Bool = false,
                 repos: [String] = [], hostScreen: Bool = false, harnesses: [String] = ["claude-code", "computer-use"],
                 extraEnv: [String] = []) async throws -> String {
        let sc = try await self.do(["setupCodeCreate": ["name": name, "role": "computer", "env": env]])
        let code = (sc["setupCode"] as? JSON)?["code"] as? String ?? ""
        try await pair(code, name: name, scenario: scenario, repos: repos, hostScreen: hostScreen, extraEnv: extraEnv)
        var id = ""
        for _ in 0..<200 where id.isEmpty {
            id = try await machines().first { $0["name"] as? String == name }?["id"] as? String ?? ""
            if id.isEmpty { try await Task.sleep(for: .milliseconds(100)) }
        }
        try await self.do(["machineDecide": ["machine": id, "decision": "approve", "env": env, "harnesses": harnesses]])
        for _ in 0..<200 {
            if try await machines().first(where: { $0["name"] as? String == name })?["online"] as? Bool == true {
                if hostScripts { try await self.do(["machineDecide": ["machine": id, "decision": "update", "env": env, "hostScripts": true]]) }
                return id
            }
            try await Task.sleep(for: .milliseconds(150))
        }
        throw StackError(description: "\(name) did not come online")
    }

    /// Saves a script schedule in a project; returns its id.
    @discardableResult
    func schedule(_ project: String, _ name: String, run: String, cron: String = "0 8 * * *") async throws -> String {
        let r = try await self.do(["scheduleSet": ["schedule": ["project": project, "name": name, "kind": "script", "run": run,
                                                               "cron": cron, "tz": TimeZone.current.identifier, "env": "dev"]]])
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

    /// Stores a test credential (a made-up value).
    func credential(_ name: String, kind: String = "env_var", env: String = "dev", ask: Bool = false) async throws {
        try await self.do(["credentialSet": ["kind": kind, "name": name, "env": env, "value": "e2e-not-a-secret-0001", "askEachTime": ask]])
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

/// Scripts for the fake coordinator host and the fake worker harness, as in e2e/web/tests/scenarios.ts.
enum Scenarios {
    static let coordinator = #"""
    {"rules":[
     {"match":["chat.message","start: tagged"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}},{"mcp":"post_message","args":{"text":"On it. I started [it](thread:{{last.thread}}) for you."}}]},
     {"match":["chat.message","which"],"steps":[{"mcp":"request_decision","args":{"question":"Which Stripe account is canonical for refunds?","options":["acct_1Nx · US","acct_9Qa · EU"],"recommended":0}}]},
     {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Using {{env.text}}."}}]},
     {"match":["chat.message","start:"],"steps":[{"mcp":"post_message","args":{"text":"On it."}},{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
     {"match":["chat.message"],"steps":[{"mcp":"post_message","args":{"text":"Noted."}}]},
     {"match":["thread.idle"],"steps":[{"mcp":"post_message","args":{"text":"{{env.name}} is done."}}]},
     {"match":["New event"],"steps":[{"sleep_ms":1}]}
    ]}
    """#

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
       {"think":"The person wants a launch plan. I should look at the threads first and then answer with three steps.","chunk_ms":400},
       {"mcp":"list_threads","args":{}},
       {"text":"Here is the plan: ship the site on Monday, then send the email on Tuesday, then watch the numbers all week.","chunk_ms":500}]},
     {"match":["New event"],"steps":[{"sleep_ms":1}]}
    ]}
    """#

    static let screenWorker = #"""
    {"rules":[{"match":["start: screen"],"steps":[
      {"mcp":"computer_screenshot","args":{}},
      {"mcp":"computer_click","args":{"x":300,"y":230,"why":"focus the field"}},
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

/// One test: a fresh broker, the app launched against it (signed in as the owner unless asked not to).
@MainActor
class AppCase: XCTestCase {
    var broker: Broker!
    var app: XCUIApplication!

    /// iPad and Mac runs (sidebar, inspector); iPhone otherwise.
    var wide: Bool { ProcessInfo.processInfo.environment["E2E_WIDE"] == "1" }

    /// How this case's broker reaches LiveKit: not at all, a running server, or a port nobody listens on.
    enum Video { case none, livekit, down }
    var video: Video { .none }

    /// Onboarding cases claim the workspace through the app; every other case starts with the owner made.
    var claims: Bool { false }
    var cookie = ""
    /// Flags for this case's broker.
    var brokerArgs: [String] { [] }

    override func setUp() async throws {
        continueAfterFailure = false
        executionTimeAllowance = 6 * 60
        let cls = String(describing: Swift.type(of: self))
        let test = String(name.split(separator: " ").last?.dropLast() ?? "")
        try XCTSkipUnless(Stack.selected(cls, test), "not in this run")
        broker = try await Broker.start(livekit: video == .livekit, livekitDown: video == .down, args: brokerArgs)
        if !claims { cookie = try await broker.owner() }
    }

    override func tearDown() async throws {
        app?.terminate()
        await broker?.stop()
    }

    @discardableResult
    func launch(signedIn: Bool = true, setup: Bool = false, state: String? = nil, slow: Double? = nil,
                keepCache: Bool = false, textSize: Int? = nil) async throws -> XCUIApplication {
        let a = XCUIApplication()
        a.launchEnvironment["E2E_BROKER_URL"] = broker.url
        a.launchEnvironment["E2E_UNDO_SECONDS"] = "12"
        if let textSize { a.launchEnvironment["E2E_TEXT_SIZE"] = "\(textSize)" }
        if let state { a.launchArguments += ["-state", state] }
        if let slow { a.launchArguments += ["-slow", "\(slow)"] }
        if keepCache { a.launchEnvironment["E2E_KEEP_CACHE"] = "1" }
        if signedIn {
            if cookie.isEmpty { cookie = try await broker.owner() }
            a.launchEnvironment["E2E_COOKIE"] = cookie
        }
        if setup { a.launchEnvironment["E2E_SETUP"] = broker.setupToken }
        a.launch()
        app = a
        if state == nil { try await settle() }
        return a
    }

    /// The first launch on a fresh simulator can reach the broker before the simulator's network is up and land on
    /// "Can't reach server"; Try Again until it gets through. "Connecting to your machines" shows until it knows.
    private func settle() async throws {
        let connecting = el("connecting")
        for _ in 0..<30 where connecting.exists { try await Task.sleep(for: .seconds(1)) }
        let off = el("offline")
        for _ in 0..<10 where off.exists {
            off.tap()
            try await Task.sleep(for: .seconds(2))
        }
        let cold = el("cold-offline")
        for _ in 0..<6 {
            guard cold.waitForExistence(timeout: 2) else { return }
            let retry = el("try-again")
            if retry.exists { retry.tap() }
            try await Task.sleep(for: .seconds(2))
        }
    }

    func el(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }

    /// A chat's thread: its chip, or the connector above the question it asks (which stands in for the chip).
    func threadLink() -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(
            format: "identifier == 'thread-chip' OR (identifier == 'connector' AND label CONTAINS[c] 'asks')")).firstMatch
    }

    /// A chat's waiting thread: its connector line, which says it needs you.
    func needsYou() -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(
            format: "(identifier == 'thread-chip' AND label CONTAINS[c] 'needs you') OR (identifier == 'connector' AND label CONTAINS[c] 'asks')")).firstMatch
    }

    func all(_ id: String) -> XCUIElementQuery { app.descendants(matching: .any).matching(identifier: id) }

    func text(_ s: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", s, s)).firstMatch
    }

    func see(_ e: XCUIElement, _ timeout: TimeInterval = 30, file: StaticString = #filePath, line: UInt = #line) {
        if !e.waitForExistence(timeout: timeout) {
            XCTFail("not found: \(e) on screen: \(screen())", file: file, line: line)
        }
    }

    func gone(_ e: XCUIElement, _ timeout: TimeInterval = 20, file: StaticString = #filePath, line: UInt = #line) {
        let p = NSPredicate(format: "exists == false")
        let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: p, object: e)], timeout: timeout)
        if r != .completed { XCTFail("still there: \(e)", file: file, line: line) }
    }

    func tap(_ id: String, file: StaticString = #filePath, line: UInt = #line) {
        let e = el(id)
        see(e, file: file, line: line)
        press(e)
    }

    /// Taps an element; one XCTest reports as not hittable (a glass control at the top of a sheet) gets the touch at its
    /// centre instead, which is where a finger lands.
    func press(_ e: XCUIElement) {
        if e.isHittable { e.tap() } else { e.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap() }
    }

    func type(_ id: String, _ s: String, file: StaticString = #filePath, line: UInt = #line) {
        let e = el(id)
        see(e, file: file, line: line)
        e.tap()
        skipKeyboardIntro()
        e.typeText(s)
    }

    /// A fresh simulator shows the slide-to-type tip over the keyboard (not always the first time it opens); it eats
    /// the typing. The first check waits for it to slide in; later ones only look.
    private var keyboardIntroChecked = false
    func skipKeyboardIntro() {
        #if os(iOS)
        let intro = app.otherElements["UIContinuousPathIntroductionView"]
        let there = keyboardIntroChecked ? intro.exists : intro.waitForExistence(timeout: 2)
        keyboardIntroChecked = true
        if there { intro.buttons["Continue"].firstMatch.tap() }
        #endif
    }

    func button(_ label: String) -> XCUIElement { app.buttons[label].firstMatch }

    /// What is on screen, one element per entry, for failure messages.
    func screen() -> String {
        let lines = app.debugDescription.split(separator: "\n").map { $0.trimmingCharacters(in: .whitespaces) }
            .filter { $0.contains("identifier:") || $0.contains("label:") }
            .map { $0.replacingOccurrences(of: #"0x[0-9a-f]+, "#, with: "", options: .regularExpression) }
        return lines.prefix(70).joined(separator: " | ")
    }

    /// Waits until a condition on the broker holds.
    /// Waits for a condition; the failure names what it waited for, read when it gives up (so it can say what it saw).
    func eventually(_ what: @autoclosure () -> String, _ timeout: TimeInterval = 30, _ f: () async throws -> Bool) async throws {
        let end = Date().addingTimeInterval(timeout)
        while Date() < end {
            if try await f() { return }
            try await Task.sleep(for: .milliseconds(300))
        }
        XCTFail("timed out: \(what())")
    }

    /// Opens a project's chat: its row in Projects on iPhone, the sidebar elsewhere.
    func openChat(_ name: String) {
        let row = all("project-row").matching(NSPredicate(format: "label CONTAINS %@", name)).firstMatch
        see(row)
        row.tap()
        see(el("composer"))
    }

    /// A question panel's option, by the start of its label.
    func option(_ label: String) -> XCUIElement {
        all("question-option").matching(NSPredicate(format: "label BEGINSWITH %@", label)).firstMatch
    }

    /// iPhone: goes back until the tab bar shows (chat, thread and approval screens hide it), then picks a tab.
    func tab(_ name: String) {
        let b = app.tabBars.buttons[name].firstMatch
        var n = 0
        while !(b.exists && b.isHittable), n < 5 {
            let back = app.navigationBars.buttons.firstMatch
            if back.exists { back.tap() }
            Thread.sleep(forTimeInterval: 0.6)
            n += 1
        }
        see(b)
        b.tap()
    }

    /// The Inbox: its tab on iPhone, the sidebar row elsewhere.
    func openInbox() {
        if wide {
            tap("side-inbox")
        } else {
            tab("Inbox")
        }
        see(el("inbox-list"))
    }

    /// Mac and iPad: a project's page from the toolbar tabs.
    func projectPage(_ name: String) {
        let seg = el("project-tabs").buttons[name].firstMatch
        see(seg)
        seg.tap()
    }

    /// iPhone: the Machines tab, or the Agents or Credentials page pushed from its list.
    func openMachines(_ page: String = "machines") {
        tab("Machines")
        if page != "machines" { tap("open-\(page)") }
    }

    /// iPhone: a project's panel from the chat's threads button, on Threads, Files or Schedules; Settings opens from
    /// the chat's title capsule.
    func openPanel(_ page: String = "threads") {
        if page == "settings" {
            tap("project-name-capsule")
            see(el("project-settings"))
            return
        }
        tap("open-threads")
        see(el("project-panel"))
        if page != "threads" { panelTab(page.prefix(1).uppercased() + page.dropFirst()) }
    }

    /// The panel's native tabs: Threads, Files, Schedules.
    func panelTab(_ name: String) {
        let b = app.segmentedControls.buttons[name].firstMatch
        see(b)
        b.tap()
    }

    /// Settings: the account menu at the foot of the sidebar (Mac and iPad), the Account sheet from the Projects
    /// avatar (iPhone).
    func openSettings() {
        if wide {
            tap("account-menu")
            let item = app.buttons["Settings"].firstMatch
            see(item)
            item.tap()
            return
        }
        if !app.tabBars.buttons["Projects"].isSelected || !app.tabBars.buttons["Projects"].isHittable { tab("Projects") }
        tap("open-account")
        see(el("settings-phone"))
    }

    /// Back from the screen with this title (the panel's own bar, not the chat's under the sheet).
    func backFrom(_ title: String) {
        let b = app.navigationBars[title].buttons["BackButton"].firstMatch
        see(b)
        b.tap()
    }

    /// The photo library prompt the composer's + asks once: full access.
    func allowPhotos() {
        #if os(iOS)
        let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let allow = board.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Allow")).firstMatch
        if allow.waitForExistence(timeout: 4) { allow.tap() }
        #endif
    }

    func send(_ message: String) {
        type("composer", message)
        tap("send")
    }
}

import AppRules
import CoreFFI
import Foundation
import Observation
import Wire

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

public typealias Project = Protocol_V1_Project
public typealias AppSettings = Protocol_V1_Settings

/// The app's state above the screens: which broker, whether you're signed in, the open client, projects and settings.
@MainActor
@Observable
public final class AppModel {
    public enum Phase: Equatable {
        case loading
        case needBroker
        /// The server didn't answer at a cold start with nothing cached: the reason, and whether there is no network.
        case unreachable(String, offline: Bool)
        case signedOut(AuthState)
        case needPasskey(AuthState)
        case signedIn(AuthState)
    }

    public private(set) var phase: Phase = .loading
    public private(set) var client: Client?
    public internal(set) var projects: [Project] = []
    /// The project list arrived at least once (from the broker or the disk cache).
    public private(set) var projectsLoaded = false
    /// The archived projects (project.list with archived), for the Archived list.
    public internal(set) var archived: [Project] = []
    /// The last project deleted while the app runs: what shows of it closes (`Archived.swift`).
    public internal(set) var deleted: Project?
    @ObservationIgnored var removedSeen: Set<String> = []
    /// Why the project list could not load, when nothing was cached.
    public private(set) var projectsError: String?
    public private(set) var settings: AppSettings?
    @ObservationIgnored private var settingsSent: Task<String?, Never>?
    /// Design-review states from the `-state` launch argument (Debug builds): cold (skeletons stay), slow (every
    /// first load takes `-slow` seconds, 3 by default), offline, error, failing (sends, approvals and new projects refused).
    public let debugState: String
    public var error = ""
    public var toast: Toast?
    /// The claim token from a setup link, until the owner exists.
    public var setupToken: String?

    public var broker: URL? {
        didSet { UserDefaults.standard.set(broker?.absoluteString, forKey: "broker") }
    }

    @ObservationIgnored private var offChange: (() -> Void)?
    @ObservationIgnored private var reloadTask: Task<Void, Never>?
    @ObservationIgnored private var rowsTask: Task<Void, Never>?

    public struct Toast: Equatable, Identifiable {
        public let id = UUID()
        public var text: String
        public var action: String?
        public var onAction: (@MainActor () -> Void)?
        /// An action that failed: the HUD leads with a red "!".
        public var failed = false
        /// Whose question was answered, where another one stands beside these words. Empty for a machine's.
        public var project: String?

        public static func == (a: Self, b: Self) -> Bool { a.id == b.id }
    }

    public init() {
        #if DEBUG
            debugState = UserDefaults.standard.string(forKey: "state") ?? ""
        #else
            debugState = ""
        #endif
        if let s = UserDefaults.standard.string(forKey: "broker"), let u = URL(string: s) { broker = u }
        restoreCache()
    }

    private var cache: DiskCache? { broker.map { DiskCache(broker: $0) } }

    /// Cache first: with a signed-in session on disk, the app opens on the last projects and streams at once and
    /// checks the session in the background.
    private func restoreCache() {
        guard debugState != "cold", debugState != "error", let cache,
            let st = cache.readJSON("auth.json", as: AuthState.self), st.signedIn
        else { return }
        if let list = cache.readMessage("projects.pb", as: Protocol_V1_Projects.self) {
            projects = list.projects
            projectsLoaded = true
        }
        settings = cache.readMessage("settings.pb", as: AppSettings.self)
        phase = .signedIn(st)
        openClient()
    }

    public var auth: AuthAPI? { broker.map { AuthAPI(base: $0) } }

    public var authState: AuthState? {
        switch phase {
        case .signedOut(let a), .needPasskey(let a), .signedIn(let a): return a
        default: return nil
        }
    }

    /// Reads the session from the broker and opens or closes the client to match.
    public func refresh() async {
        guard let auth else {
            phase = .needBroker
            return
        }
        if debugState == "offline", !projectsLoaded {
            phase = .unreachable("", offline: true)
            return
        }
        do {
            let st = try await stateRetrying(auth)
            if st.signedIn {
                phase = .signedIn(st)
                cache?.writeJSON("auth.json", st)
                openClient()
                await loadProjects()
                await loadSettings()
            } else {
                closeClient()
                cache?.wipe()
                phase = st.needPasskey == true ? .needPasskey(st) : .signedOut(st)
            }
        } catch {
            if case .loading = phase { phase = Self.isNetwork(error) ? .unreachable(Self.cause(error), offline: Self.isOffline(error)) : .needBroker }
            if case .unreachable = phase { phase = .unreachable(Self.cause(error), offline: Self.isOffline(error)) }
            self.error = error.localizedDescription
            if !projectsLoaded { projectsError = Self.cause(error) }
        }
    }

    /// The broker can be briefly out of reach at launch (a VPN coming up, the network waking, the server starting again), so
    /// a failed connection is tried a few more times before the app asks for the server.
    private func stateRetrying(_ auth: AuthAPI) async throws -> AuthState {
        var wait = 0.5
        for _ in 0..<4 {
            do {
                return try await auth.state()
            } catch let e where Self.isNetwork(e) {
                try? await Task.sleep(for: .seconds(wait))
                wait *= 2
            }
        }
        return try await auth.state()
    }

    public func use(broker url: URL) async {
        closeClient()
        broker = url
        phase = .loading
        await refresh()
        if case .unreachable = phase { phase = .needBroker }
    }

    public func forgetBroker() {
        closeClient()
        broker = nil
        phase = .needBroker
    }

    /// Clears what the app keeps outside the client (widget snapshot, Live Activities).
    @ObservationIgnored public var onSignOut: (@MainActor () -> Void)?

    public func signOut() async {
        onSignOut?()
        try? await auth?.signOut()
        cache?.wipe()
        if let b = broker, let cookies = HTTPCookieStorage.shared.cookies(for: b) {
            for c in cookies { HTTPCookieStorage.shared.deleteCookie(c) }
        }
        closeClient()
        await refresh()
    }

    private func openClient() {
        guard client == nil, let broker else { return }
        let c = Client(base: broker, cache: debugState == "cold" || debugState == "error" ? nil : cache)
        c.forceOffline = debugState == "offline" || debugState == "error"
        c.holdLoading = debugState == "cold"
        if debugState == "slow" { c.loadDelay = Self.slow }
        c.failActions = debugState == "failing"
        c.dropAnswers = debugState == "unanswered"
        client = c
        c.start()
        offChange = c.onChange { [weak self] s in
            guard s.hasPrefix("chat:") || s == Streams.inbox || s == Streams.projects else { return }
            if s == Streams.projects { self?.noteRemoved() }
            self?.scheduleReload()
        }
        rowsTask = Task { await c.watching([Streams.projects]) }
        reloadTask = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(30))
                await self?.loadProjects()
            }
        }
    }

    private func closeClient() {
        offChange?()
        offChange = nil
        reloadTask?.cancel()
        reloadTask = nil
        rowsTask?.cancel()
        rowsTask = nil
        client?.close()
        client = nil
        projects = []
        archived = []
        projectsLoaded = false
        settings = nil
    }

    @ObservationIgnored private var pendingReload: Task<Void, Never>?

    private func scheduleReload() {
        pendingReload?.cancel()
        pendingReload = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(600))
            guard !Task.isCancelled else { return }
            await self?.loadProjects()
        }
    }

    public func loadProjects() async {
        guard let client, debugState != "cold" else { return }
        if debugState == "slow", !projectsLoaded { try? await Task.sleep(for: Self.slow) }
        if debugState == "error" {
            projectsError = "The server isn\u{2019}t responding."
            return
        }
        do {
            let p = try await client.call(.projectList(.init()), { if case .projects(let x) = $0 { x } else { nil } })
            projects = p.projects
            projectsLoaded = true
            projectsError = nil
            cache?.writeMessage("projects.pb", p)
            await loadArchived()
        } catch {
            if !projectsLoaded { projectsError = Self.cause(error) }
        }
    }

    /// How long a first load takes under `-state slow`.
    public static var slow: Duration {
        let s = UserDefaults.standard.double(forKey: "slow")
        return .seconds(s > 0 ? s : 3)
    }

    static func isNetwork(_ error: any Error) -> Bool {
        // What is in front of a server that starts again answers with a 5xx, and so does one whose database is away.
        if let e = error as? BrokerError { return e.code.hasPrefix("http_5") }
        guard let e = error as? URLError else { return false }
        return [
            .notConnectedToInternet, .networkConnectionLost, .timedOut, .cannotConnectToHost, .cannotFindHost,
            .dnsLookupFailed, .secureConnectionFailed
        ].contains(e.code)
    }

    static func isOffline(_ error: any Error) -> Bool {
        guard let e = error as? URLError else { return false }
        return e.code == .notConnectedToInternet || e.code == .networkConnectionLost
    }

    /// A failed load's cause in one line.
    public static func cause(_ error: any Error) -> String {
        if let e = error as? BrokerError, isNetwork(e) { return "The server isn\u{2019}t responding: \(e.message)" }
        if let e = error as? URLError {
            switch e.code {
            case .notConnectedToInternet, .networkConnectionLost: return "You\u{2019}re offline."
            case .timedOut, .cannotConnectToHost, .cannotFindHost, .dnsLookupFailed: return "The server isn\u{2019}t responding."
            default: break
            }
        }
        return error.localizedDescription
    }

    /// Try Again on a failed cold load.
    public func retryProjects() async {
        projectsError = nil
        client?.retryNow()
        await loadProjects()
    }

    public func loadSettings() async {
        guard let client else { return }
        let shown = settings
        let got = try? await client.call(.settingsGet(.init())) { if case .settings(let x) = $0 { x } else { nil } }
        guard let got, settings == shown else { return }
        settings = got
        cache?.writeMessage("settings.pb", got)
        await takeZone(for: got)
    }

    /// The account follows the zone of the device you use, and one device never takes the same zone back from another.
    private func takeZone(for got: AppSettings) async {
        let kept = UserDefaults.standard
        let key = "timeZoneTaken"
        let here = TimeZone.current.identifier
        if HomeZone.toTake(got.timeZone, taken: kept.string(forKey: key), here: here) != nil {
            var next = got
            next.timeZone = here
            guard await saveSettings(next, refusal: true) == nil else { return }
        }
        kept.set(here, forKey: key)
    }

    /// Saves the whole Settings message. A refusal is a toast, or with `refusal` the caller's to show in place.
    @discardableResult
    public func saveSettings(_ s: AppSettings, refusal: Bool = false) async -> String? {
        guard let client else { return nil }
        let before = settings
        let last = settingsSent
        settings = s
        let sent = Task { () -> String? in
            _ = await last?.value
            do {
                try await client.send(.settingsSet(s))
                return nil
            } catch {
                return error.localizedDescription
            }
        }
        settingsSent = sent
        let refused = await sent.value
        guard settings == s else { return refused }
        if let refused {
            settings = before
            if !refusal { show(refused) }
        }
        await loadSettings()
        return refused
    }

    public func changeSettings(_ change: (inout AppSettings) -> Void) {
        guard var next = settings else { return }
        change(&next)
        Task { await saveSettings(next) }
    }

    public func project(_ id: String) -> Project? { projects.first { $0.id == id } }

    /// Pin, mute or archive a project row; the row comes back as the broker has it.
    @discardableResult
    public func setFlags(_ id: String, pinned: Bool? = nil, muted: Bool? = nil, archived: Bool? = nil, close: String = "") async -> Bool {
        guard let client else { return false }
        var f = Protocol_V1_ProjectFlags()
        f.id = id
        if let pinned { f.pinned = pinned }
        if let muted { f.muted = muted }
        if let archived { f.archived = archived }
        f.close = close
        do {
            try await client.send(.projectFlags(f))
            if archived == true { projects.removeAll { $0.id == id } }
            await loadProjects()
            return true
        } catch {
            show(error.localizedDescription)
            return false
        }
    }

    @ObservationIgnored private var readSent: [String: UInt64] = [:]

    /// Marks the project chat read up to what this device has, once per new message.
    public func markRead(_ project: String) {
        guard let client else { return }
        let stream = Streams.chat(project)
        guard let seq = client.core.cursors().first(where: { $0.stream == stream })?.sinceSeq, seq > (readSent[project] ?? 0) else { return }
        readSent[project] = seq
        if let i = projects.firstIndex(where: { $0.id == project }), projects[i].unread > 0 { projects[i].unread = 0 }
        var r = Protocol_V1_ProjectRead()
        r.project = project
        r.seq = seq
        Task { _ = try? await client.send(.projectRead(r)) }
    }

    /// One haptic per user action (iPhone only), never for passive updates.
    public enum Haptic: Sendable, Equatable {
        case send, success, deny, stop, warning, error, turnDone
    }

    public struct HapticTick: Equatable, Sendable {
        public let id = UUID()
        public let kind: Haptic
    }

    public private(set) var hapticTick: HapticTick?

    public func haptic(_ kind: Haptic) {
        hapticTick = HapticTick(kind: kind)
    }

    /// An action the broker refused or didn't answer: the glass HUD "! Couldn't approve · Retry" for 4 s, with the
    /// error haptic. Retry repeats the exact action.
    public func failed(_ text: String, retry: @escaping @MainActor () -> Void) {
        haptic(.error)
        var t = Toast(text: text, action: "Retry", onAction: retry)
        t.failed = true
        toast = t
        let id = t.id
        Task { [weak self] in
            try? await Task.sleep(for: .seconds(4))
            if self?.toast?.id == id { self?.toast = nil }
        }
    }

    public func show(_ text: String, action: String? = nil, seconds: Double? = nil, project: String? = nil, onAction: (@MainActor () -> Void)? = nil) {
        toast = Toast(text: text, action: action, onAction: onAction, project: project)
        let id = toast?.id
        Task { [weak self] in
            try? await Task.sleep(for: .seconds(seconds ?? (action == nil ? 4 : 5)))
            if self?.toast?.id == id { self?.toast = nil }
        }
    }

    /// Sends a request, showing its error as a toast. Returns the response, or nil on failure.
    @discardableResult
    public func run(_ params: Params) async -> Response? {
        guard let client else { return nil }
        do {
            return try await client.send(params)
        } catch {
            show(error.localizedDescription)
            return nil
        }
    }

    /// Every thread of every project, from the project chats.
    public func allThreads() -> [ThreadVm] {
        guard let client else { return [] }
        return projects.flatMap { client.threads($0.id) }
    }
}

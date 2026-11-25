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
        case signedOut(AuthState)
        case needPasskey(AuthState)
        case signedIn(AuthState)
    }

    public private(set) var phase: Phase = .loading
    public private(set) var client: Client?
    public private(set) var projects: [Project] = []
    public private(set) var settings: AppSettings?
    public var error = ""
    public var toast: Toast?
    /// The claim token from a setup link, until the owner exists.
    public var setupToken: String?

    public var broker: URL? {
        didSet { UserDefaults.standard.set(broker?.absoluteString, forKey: "broker") }
    }

    @ObservationIgnored private var offChange: (() -> Void)?
    @ObservationIgnored private var reloadTask: Task<Void, Never>?

    public struct Toast: Equatable, Identifiable {
        public let id = UUID()
        public var text: String
        public var action: String?
        public var onAction: (@MainActor () -> Void)?

        public static func == (a: Toast, b: Toast) -> Bool { a.id == b.id }
    }

    public init() {
        if let s = UserDefaults.standard.string(forKey: "broker"), let u = URL(string: s) { broker = u }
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
        do {
            let st = try await stateRetrying(auth)
            if st.signedIn {
                phase = .signedIn(st)
                openClient()
                await loadProjects()
                await loadSettings()
            } else {
                closeClient()
                phase = st.needPasskey == true ? .needPasskey(st) : .signedOut(st)
            }
        } catch {
            if case .loading = phase { phase = .needBroker }
            self.error = error.localizedDescription
        }
    }

    /// The broker can be briefly out of reach at launch (a VPN coming up, the network waking), so a failed connection
    /// is tried a few more times before the app asks for the server.
    private func stateRetrying(_ auth: AuthAPI) async throws -> AuthState {
        let transient: Set<URLError.Code> = [.cannotConnectToHost, .networkConnectionLost, .notConnectedToInternet, .timedOut,
                                             .cannotFindHost, .dnsLookupFailed]
        var wait = 0.5
        for _ in 0..<4 {
            do {
                return try await auth.state()
            } catch let e as URLError where transient.contains(e.code) {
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
        if let b = broker, let cookies = HTTPCookieStorage.shared.cookies(for: b) {
            for c in cookies { HTTPCookieStorage.shared.deleteCookie(c) }
        }
        closeClient()
        await refresh()
    }

    private func openClient() {
        guard client == nil, let broker else { return }
        let c = Client(base: broker)
        client = c
        c.start()
        offChange = c.onChange { [weak self] s in
            guard s.hasPrefix("chat:") || s == Streams.inbox else { return }
            self?.scheduleReload()
        }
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
        client?.close()
        client = nil
        projects = []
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
        guard let client else { return }
        if let p = try? await client.call(.projectList(.init()), { if case .projects(let x) = $0 { x } else { nil } }) {
            projects = p.projects
        }
    }

    public func loadSettings() async {
        guard let client else { return }
        if let s = try? await client.call(.settingsGet(.init()), { if case .settings(let x) = $0 { x } else { nil } }) {
            settings = s
        }
    }

    public func saveSettings(_ s: AppSettings) async {
        guard let client else { return }
        do {
            try await client.send(.settingsSet(s))
            settings = s
        } catch {
            show(error.localizedDescription)
        }
    }

    public func project(_ id: String) -> Project? { projects.first { $0.id == id } }

    public func show(_ text: String, action: String? = nil, onAction: (@MainActor () -> Void)? = nil) {
        toast = Toast(text: text, action: action, onAction: onAction)
        let id = toast?.id
        Task { [weak self] in
            try? await Task.sleep(for: .seconds(4))
            if self?.toast?.id == id { self?.toast = nil }
        }
    }

    /// Sends a request, showing its error as a toast. Returns the response, or nil on failure.
    @discardableResult
    public func run(_ params: Params, idem: String = "") async -> Response? {
        guard let client else { return nil }
        do {
            return try await client.send(params, idem: idem)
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

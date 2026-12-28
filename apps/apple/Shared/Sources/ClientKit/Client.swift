import AppRules
import CoreFFI
import Foundation
import Observation
import SwiftProtobuf
import Wire

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// The socket owner: one WebSocket to /v1/ws, requests with ids, refcounted stream subscriptions, reconnect with
/// backoff and replay from the core's cursors. Every stream event goes through the Rust core; screens read views.
@MainActor
@Observable
public final class Client {
    public enum Connection: Sendable, Equatable {
        case connecting, open, offline, signedOut
    }

    public private(set) var connection: Connection = .connecting {
        didSet {
            if connection == .open { downSince = nil } else if downSince == nil { downSince = Date() }
        }
    }
    /// When the socket last stopped being open (nil while open): 30 s of failed reconnects reads as unreachable.
    public private(set) var downSince: Date? = Date()
    /// Failed connection attempts in a row (0 once open).
    public private(set) var attempts = 0
    /// Streams drawn from the disk cache at launch, before the socket was up.
    public private(set) var restored = false
    /// Debug states for design review: never connect (offline), or never finish loading (cold skeletons).
    @ObservationIgnored public var forceOffline = false
    @ObservationIgnored public var holdLoading = false
    /// Design review (`-state slow`): streams count as loaded only this long after their snapshot, so skeletons show.
    @ObservationIgnored public var loadDelay: Duration?
    /// Design review (`-state failing`): chat sends and approvals are refused, to show Not sent and Couldn't approve.
    @ObservationIgnored public var failActions = false
    /// Tests (`-state unanswered`): a chat send reaches the broker but its answer is lost, as on a socket that dropped.
    @ObservationIgnored public var dropAnswers = false
    public let base: URL
    @ObservationIgnored private let cache: DiskCache?
    @ObservationIgnored private var saveTask: Task<Void, Never>?
    @ObservationIgnored private var saves = Pace(gap: 15)
    @ObservationIgnored public let core = Core()
    @ObservationIgnored var views = Reads<ViewKey, BuiltView>()
    @ObservationIgnored public let auth: AuthAPI

    @ObservationIgnored let session: URLSession
    @ObservationIgnored private var socket: URLSessionWebSocketTask?
    @ObservationIgnored private var generation = 0
    @ObservationIgnored private var seq = 0
    @ObservationIgnored private var pending: [String: CheckedContinuation<Response, any Error>] = [:]
    @ObservationIgnored private var queue: [String] = []
    @ObservationIgnored private var wanted: [String: Int] = [:]
    @ObservationIgnored private var revs: [String: StreamRev] = [:]
    @ObservationIgnored private var dirty: Set<String> = []
    @ObservationIgnored private var flushing = false
    @ObservationIgnored private var retry = 0
    @ObservationIgnored private var closed = false
    @ObservationIgnored private var paused = false
    /// Watchers by desktop id ("run:<run>" for an agent's); the broker keeps one watch per app and desktop, so the
    /// app asks for full frames when any watcher wants them and feeds thumbnail tiles from those too.
    @ObservationIgnored var frameWatchers: [String: [UUID: FrameWatch]] = [:]
    @ObservationIgnored var sentModes: [String: Int] = [:]
    @ObservationIgnored var lastFrames: [String: ScreenFrame] = [:]
    @ObservationIgnored var lastDesktopFrames: [String: ScreenFrame] = [:]
    @ObservationIgnored private var changeListeners: [UUID: (String) -> Void] = [:]

    /// Every machine with the sign-ins its daemon found, as `machine.list` last said (`loadWorkers`).
    public internal(set) var workers: [Protocol_V1_Machine] = []
    @ObservationIgnored var workerWatchers = 0
    @ObservationIgnored var workersPace = Pace(gap: 1)
    /// Bumped when a harness's model list changed (`models.updated`), so an open picker asks again.
    public private(set) var modelRevs: [String: Int] = [:]

    /// Chat messages waiting to go out (queued while offline, or failed after three tries).
    public let outbox = Outbox()
    /// Files for the next message: uploads from the composer and files already in the project.
    public let attachments = Attachments()

    public init(base: URL, session: URLSession = .shared, cache: DiskCache? = nil) {
        self.base = base
        self.session = session
        self.cache = cache
        auth = AuthAPI(base: base, session: session)
        outbox.client = self
        attachments.client = self
        if let d = cache?.read("core.json"), let json = String(data: d, encoding: .utf8) {
            restored = core.restore(json: json)
        }
    }

    /// Writes the folded streams to the disk cache now (also done a moment after changes, and when the app leaves).
    public func saveCache() {
        saveTask?.cancel()
        saves.read(at: ProcessInfo.processInfo.systemUptime)
        guard let cache else { return }
        let core = core
        Task.detached(priority: .utility) {
            let json = core.snapshot(perStream: 2000)
            cache.write("core.json", Data(json.utf8))
        }
    }

    private func scheduleSave() {
        guard cache != nil, let wait = saves.change(at: ProcessInfo.processInfo.systemUptime) else { return }
        saveTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(max(wait, 2)))
            guard !Task.isCancelled else { return }
            self?.saveCache()
        }
    }

    /// Tries the socket again now (the "Can't reach server · Retry" capsule).
    public func retryNow() {
        guard !closed, !paused, connection != .open else { return }
        retry = 0
        attempts = 0
        connect()
    }

    /// Pull to refresh: subscribes the streams again from their cursors and returns once the broker answered.
    public func refresh(_ streams: [String]) async {
        guard connection == .open, !streams.isEmpty else { return }
        let cur = Dictionary(core.cursors().map { ($0.stream, $0.sinceSeq) }, uniquingKeysWith: { a, _ in a })
        var sub = Protocol_V1_Subscribe()
        sub.streams = streams.map { s in
            var c = Protocol_V1_StreamCursor()
            c.stream = s
            c.sinceSeq = cur[s] ?? 0
            return c
        }
        guard (try? await send(.subscribe(sub))) != nil else { return }
        for s in streams {
            core.markLoaded(stream: s)
            markDirty(s)
        }
    }

    public func start() {
        closed = false
        connect()
    }

    public func close() {
        closed = true
        socket?.cancel(with: .goingAway, reason: nil)
        socket = nil
    }

    /// The app went to the background: drop the socket (iOS would anyway). Push covers the gap.
    public func pause() {
        saveCache()
        paused = true
        generation += 1
        socket?.cancel(with: .goingAway, reason: nil)
        socket = nil
        failPending()
    }

    /// Back in the foreground: reconnect now and replay what was missed from the cursors.
    public func resume() {
        guard paused || connection != .open else { return }
        paused = false
        retry = 0
        connect()
    }

    // MARK: socket

    // swiftlint:disable force_unwrapping - a URL built from a valid URL and a fixed path always parses
    private var wsURL: URL {
        var c = URLComponents(url: base, resolvingAgainstBaseURL: false)!
        c.scheme = c.scheme == "https" ? "wss" : "ws"
        c.path = "/v1/ws"
        return c.url!
    }
    // swiftlint:enable force_unwrapping

    private func connect() {
        guard !closed, !paused else { return }
        if forceOffline {
            connection = .offline
            return
        }
        generation += 1
        let gen = generation
        connection = .connecting
        var req = URLRequest(url: wsURL)
        if let cookies = HTTPCookieStorage.shared.cookies(for: base) {
            for (k, v) in HTTPCookie.requestHeaderFields(with: cookies) { req.setValue(v, forHTTPHeaderField: k) }
        }
        let ws = session.webSocketTask(with: req)
        ws.maximumMessageSize = 64 << 20
        socket = ws
        ws.resume()
        ws.sendPing { [weak self] err in
            Task { @MainActor in
                guard let self, err == nil, gen == self.generation, self.connection != .open else { return }
                self.didOpen(ws)
            }
        }
        Task { [weak self] in await self?.receive(ws, gen) }
    }

    /// The broker never speaks first, so the socket counts as open once it answers a ping (or sends anything).
    private func receive(_ ws: URLSessionWebSocketTask, _ gen: Int) async {
        while true {
            let msg: URLSessionWebSocketTask.Message
            do {
                msg = try await ws.receive()
            } catch {
                guard gen == generation else { return }
                await closedSocket(opened: connection == .open)
                return
            }
            guard gen == generation else { return }
            if connection != .open { didOpen(ws) }
            let text: String
            switch msg {
            case .string(let s): text = s
            case .data(let d): text = String(decoding: d, as: UTF8.self)
            @unknown default: continue
            }
            await onFrame(text)
        }
    }

    private func didOpen(_ ws: URLSessionWebSocketTask) {
        retry = 0
        attempts = 0
        connection = .open
        let q = queue
        queue = []
        for m in q { ws.send(.string(m)) { _ in } }
        resubscribe(Array(wanted.keys))
        sentModes = [:]
        for key in frameWatchers.keys { syncWatch(key) }
    }

    private func closedSocket(opened: Bool) async {
        socket = nil
        failPending()
        if closed || paused { return }
        if !opened, let st = try? await auth.state(), !st.signedIn {
            connection = .signedOut
            return
        }
        connection = .offline
        let wait = min(15.0, 0.3 * pow(2.0, Double(retry))) * Double.random(in: 0.75...1.25)
        retry += 1
        attempts = retry
        try? await Task.sleep(for: .seconds(wait))
        if connection == .offline { connect() }
    }

    private func failPending() {
        let p = pending
        pending = [:]
        for (_, c) in p { c.resume(throwing: BrokerError("Lost the connection", code: "unavailable")) }
    }

    private func onFrame(_ text: String) async {
        var opts = JSONDecodingOptions()
        opts.ignoreUnknownFields = true
        guard let frame = try? Protocol_V1_Frame(jsonString: text, options: opts) else { return }
        switch frame.kind {
        case .res(let r):
            guard let c = pending.removeValue(forKey: r.id) else { return }
            if r.ok {
                c.resume(returning: r)
            } else {
                c.resume(
                    throwing: BrokerError(
                        r.error.message.isEmpty ? "Request failed" : r.error.message,
                        code: r.error.code.isEmpty ? "internal" : r.error.code, reason: r.error.reason))
            }
        case .event(let ev):
            switch ev.kind {
            case .streamEvent(let se):
                if case .modelsUpdated(let m) = se.body { modelRevs[m.harness, default: 0] += 1 }
                if se.kind.hasPrefix("computer.") { workerChanged() }
                guard let json = try? se.jsonString() else { return }
                let core = core
                let changed = await Task.detached { try? core.ingest(json: json) }.value
                // swiftlint:disable:next redundant_nil_coalescing - try? on an optional result nests two optionals
                if let changed = changed ?? nil { markDirty(changed) }
            case .screenFrame(let sf):
                let key = sf.desktop.isEmpty ? Self.runKey(sf.run) : sf.desktop
                let f = ScreenFrame(
                    run: sf.run, jpeg: sf.jpeg, width: Int(sf.width), height: Int(sf.height),
                    frame: sf.frame, desktop: key, thumb: sf.thumb)
                if !sf.thumb, !sf.run.isEmpty { lastFrames[sf.run] = f }
                if !sf.thumb || lastDesktopFrames[key]?.thumb != false { lastDesktopFrames[key] = f }
                for (_, w) in frameWatchers[key] ?? [:] where !sf.thumb || w.thumb { w.send(f) }
            default:
                break
            }
        default:
            break
        }
    }

    // MARK: change tracking

    func markDirty(_ stream: String) {
        dirty.insert(stream)
        guard !flushing else { return }
        flushing = true
        Task {
            var rest = Duration.milliseconds(30)
            while !dirty.isEmpty {
                try? await Task.sleep(for: rest)
                rest = max(.milliseconds(30), await flush() * 2)
            }
            flushing = false
        }
    }

    private func flush() async -> Duration {
        let changed = dirty
        dirty = []
        let due = views.due { $0.isOld(after: changed, project: $1.project) }
        let core = core
        let began = ContinuousClock.now
        let built = await Task.detached(priority: .userInitiated) {
            Dictionary(uniqueKeysWithValues: due.map { ($0, $0.build(core)) })
        }.value
        let took = ContinuousClock.now - began
        views.take(built)
        for s in changed {
            revs[s]?.n += 1
            for (_, f) in changeListeners { f(s) }
        }
        scheduleSave()
        return took
    }

    /// Reading a stream's view inside SwiftUI makes the view redraw when that stream changes.
    public func track(_ stream: String) {
        let r: StreamRev
        if let x = revs[stream] {
            r = x
        } else {
            r = StreamRev()
            revs[stream] = r
        }
        _ = r.n
    }

    /// How many times a stream has changed; reading it inside SwiftUI redraws on the next change.
    public func rev(_ stream: String) -> Int {
        track(stream)
        return revs[stream]?.n ?? 0
    }

    /// Called with the stream name after it changed (coalesced).
    public func onChange(_ f: @escaping (String) -> Void) -> () -> Void {
        let id = UUID()
        changeListeners[id] = f
        return { [weak self] in self?.changeListeners[id] = nil }
    }

    // MARK: requests

    /// Sends one request and returns the broker's response (or throws its error).
    @discardableResult
    public func send(_ params: Params) async throws -> Response {
        if failActions {
            switch params {
            case .chatSend, .approvalResolve, .questionAnswer, .projectCreate: throw BrokerError("The server didn't answer", code: "unavailable")
            default: break
            }
        }
        seq += 1
        var req = Request()
        req.id = "q\(seq)"
        req.params = params
        var frame = Protocol_V1_Frame()
        frame.req = req
        let text = try frame.jsonString()
        let id = req.id
        if dropAnswers, case .chatSend = params, let ws = socket, connection == .open {
            ws.send(.string(text)) { _ in }
            throw BrokerError("The server didn't answer", code: "unavailable")
        }
        return try await withCheckedThrowingContinuation { c in
            pending[id] = c
            if let ws = socket, connection == .open {
                ws.send(.string(text)) { _ in }
            } else {
                queue.append(text)
            }
            Task { [weak self] in
                try? await Task.sleep(for: .seconds(30))
                guard let self, let c = pending.removeValue(forKey: id) else { return }
                let why = connection == .open ? "The server didn't answer in 30 seconds" : "Not connected to the server"
                c.resume(throwing: BrokerError(why, code: "unavailable"))
            }
        }
    }

    /// Sends a request and picks the expected result case out of the response.
    public func call<T>(_ params: Params, _ pick: (Result) -> T?) async throws -> T {
        let r = try await send(params)
        guard let res = r.result, let v = pick(res) else {
            throw BrokerError("Unexpected answer from the server")
        }
        return v
    }

    // MARK: subscriptions

    private func resubscribe(_ streams: [String]) {
        guard !streams.isEmpty else { return }
        let cur = Dictionary(core.cursors().map { ($0.stream, $0.sinceSeq) }, uniquingKeysWith: { a, _ in a })
        var sub = Protocol_V1_Subscribe()
        sub.streams = streams.map { s in
            var c = Protocol_V1_StreamCursor()
            c.stream = s
            c.sinceSeq = cur[s] ?? 0
            return c
        }
        Task {
            guard (try? await send(.subscribe(sub))) != nil, !holdLoading else { return }
            if let loadDelay { try? await Task.sleep(for: loadDelay) }
            for s in streams {
                core.markLoaded(stream: s)
                markDirty(s)
            }
        }
    }

    /// Keeps the streams subscribed until the calling task is cancelled (use from `.task(id:)`).
    public func watching(_ streams: [String]) async {
        var fresh: [String] = []
        for s in streams {
            let n = wanted[s] ?? 0
            wanted[s] = n + 1
            if n == 0 { fresh.append(s) }
        }
        if !fresh.isEmpty, connection == .open { resubscribe(fresh) }
        while !Task.isCancelled { try? await Task.sleep(for: .seconds(3600)) }
        for s in streams {
            let n = (wanted[s] ?? 1) - 1
            if n > 0 {
                wanted[s] = n
                continue
            }
            wanted[s] = nil
            Task { [weak self] in
                try? await Task.sleep(for: .seconds(30))
                guard let self, wanted[s] == nil, connection == .open else { return }
                var u = Protocol_V1_Unsubscribe()
                u.streams = [s]
                _ = try? await send(.unsubscribe(u))
            }
        }
    }
}

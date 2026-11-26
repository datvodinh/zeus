import CoreFFI
import Foundation
import Observation
import SwiftProtobuf
import Wire
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

public typealias Request = Protocol_V1_Request
public typealias Response = Protocol_V1_Response
public typealias Params = Protocol_V1_Request.OneOf_Params
public typealias Result = Protocol_V1_Response.OneOf_Result

/// A screen picture: a JPEG frame from the socket. Video (LiveKit) arrives through `LiveScreens`.
public struct ScreenFrame: Sendable, Equatable {
    public var run: String
    public var jpeg: Data
    public var width: Int
    public var height: Int
    public var frame: UInt64
}

@Observable
final class StreamRev {
    var n = 0
}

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
    public let base: URL
    @ObservationIgnored private let cache: DiskCache?
    @ObservationIgnored private var saveTask: Task<Void, Never>?
    @ObservationIgnored public let core = Core()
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
    @ObservationIgnored private var flushScheduled = false
    @ObservationIgnored private var retry = 0
    @ObservationIgnored private var closed = false
    @ObservationIgnored private var paused = false
    @ObservationIgnored private var frameWatchers: [String: [UUID: (ScreenFrame) -> Void]] = [:]
    @ObservationIgnored private var lastFrames: [String: ScreenFrame] = [:]
    @ObservationIgnored private var changeListeners: [UUID: (String) -> Void] = [:]
    @ObservationIgnored public var onScreenLive: ((String, Protocol_V1_ScreenLive) -> Void)?
    /// Called when nothing watches a run's screen any more, so its video room can be left.
    @ObservationIgnored public var onScreenStop: ((String) -> Void)?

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
        saveTask = nil
        guard let cache else { return }
        let core = core
        Task.detached(priority: .utility) {
            let json = core.snapshot(perStream: 2000)
            cache.write("core.json", Data(json.utf8))
        }
    }

    private func scheduleSave() {
        guard cache != nil, saveTask == nil else { return }
        saveTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(2))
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
        sub.detail = "full"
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

    private var wsURL: URL {
        var c = URLComponents(url: base, resolvingAgainstBaseURL: false)!
        c.scheme = c.scheme == "https" ? "wss" : "ws"
        c.path = "/v1/ws"
        return c.url!
    }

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
        for run in frameWatchers.keys { startWatch(run) }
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
                c.resume(throwing: BrokerError(r.error.message.isEmpty ? "Request failed" : r.error.message,
                                               code: r.error.code.isEmpty ? "internal" : r.error.code))
            }
        case .event(let ev):
            switch ev.kind {
            case .streamEvent(let se):
                guard let json = try? se.jsonString() else { return }
                let core = core
                let changed = await Task.detached { try? core.ingest(json: json) }.value
                if let changed = changed ?? nil { markDirty(changed) }
            case .screenFrame(let sf):
                let f = ScreenFrame(run: sf.run, jpeg: sf.jpeg, width: Int(sf.width), height: Int(sf.height),
                                    frame: sf.frame)
                lastFrames[sf.run] = f
                for (_, w) in frameWatchers[sf.run] ?? [:] { w(f) }
            default:
                break
            }
        default:
            break
        }
    }

    // MARK: change tracking

    private func markDirty(_ stream: String) {
        dirty.insert(stream)
        guard !flushScheduled else { return }
        flushScheduled = true
        Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(30))
            self?.flush()
        }
    }

    private func flush() {
        flushScheduled = false
        let d = dirty
        dirty = []
        for s in d {
            revs[s]?.n += 1
            for (_, f) in changeListeners { f(s) }
        }
        if !d.isEmpty { scheduleSave() }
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
    public func send(_ params: Params, idem: String = "") async throws -> Response {
        if failActions {
            switch params {
            case .chatSend, .approvalResolve: throw BrokerError("The broker didn't answer", code: "unavailable")
            default: break
            }
        }
        seq += 1
        var req = Request()
        req.id = "q\(seq)"
        req.idem = idem
        req.params = params
        var frame = Protocol_V1_Frame()
        frame.req = req
        let text = try frame.jsonString()
        let id = req.id
        return try await withCheckedThrowingContinuation { c in
            pending[id] = c
            if let ws = socket, connection == .open {
                ws.send(.string(text)) { _ in }
            } else {
                queue.append(text)
            }
            Task { [weak self] in
                try? await Task.sleep(for: .seconds(30))
                guard let self, let c = self.pending.removeValue(forKey: id) else { return }
                c.resume(throwing: BrokerError("The broker didn't answer", code: "unavailable"))
            }
        }
    }

    /// Sends a request and picks the expected result case out of the response.
    public func call<T>(_ params: Params, _ pick: (Result) -> T?) async throws -> T {
        let r = try await send(params)
        guard let res = r.result, let v = pick(res) else {
            throw BrokerError("Unexpected answer from the broker")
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
        sub.detail = "full"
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
                guard let self, self.wanted[s] == nil, self.connection == .open else { return }
                var u = Protocol_V1_Unsubscribe()
                u.streams = [s]
                _ = try? await self.send(.unsubscribe(u))
            }
        }
    }

    // MARK: views

    public func chat(_ project: String) -> ChatView {
        track(Streams.chat(project))
        return core.chat(project: project)
    }

    public func thread(_ id: String) -> ThreadView {
        track(Streams.thread(id))
        return core.thread(id: id)
    }

    public func threads(_ project: String) -> [ThreadVm] {
        track(Streams.chat(project))
        return core.threads(project: project)
    }

    public func inbox() -> InboxView {
        track(Streams.inbox)
        return core.inbox()
    }

    public func fleet() -> FleetView {
        track(Streams.fleet)
        return core.fleet()
    }

    // MARK: live screens (JPEG frames over the socket)

    /// The last picture of a run, kept after its screen stops so a card shows its final frame.
    public func lastFrame(_ run: String) -> ScreenFrame? { lastFrames[run] }

    /// Frames of a run until the calling task is cancelled.
    public func screenFrames(_ run: String) -> AsyncStream<ScreenFrame> {
        AsyncStream { cont in
            let id = UUID()
            let first = frameWatchers[run] == nil
            frameWatchers[run, default: [:]][id] = { cont.yield($0) }
            if let last = lastFrames[run] { cont.yield(last) }
            if first { startWatch(run) }
            cont.onTermination = { [weak self] _ in
                Task { @MainActor in self?.stopWatch(run, id) }
            }
        }
    }

    private func startWatch(_ run: String, frames: Bool = false) {
        var w = Protocol_V1_ScreenWatch()
        w.run = run
        w.on = true
        w.frames = frames || onScreenLive == nil
        Task {
            guard let r = try? await send(.screenWatch(w)) else { return }
            if case .screenLive(let live)? = r.result, frameWatchers[run] != nil, let f = onScreenLive {
                f(run, live)
            }
        }
    }

    /// Whether anything still watches a run's screen.
    public func isWatching(_ run: String) -> Bool { frameWatchers[run] != nil }

    /// Asks for JPEG frames for a run whose video could not be shown.
    public func fallbackToFrames(_ run: String) {
        guard frameWatchers[run] != nil else { return }
        startWatch(run, frames: true)
    }

    private func stopWatch(_ run: String, _ id: UUID) {
        frameWatchers[run]?[id] = nil
        guard frameWatchers[run]?.isEmpty ?? false else { return }
        frameWatchers[run] = nil
        Task { [weak self] in
            try? await Task.sleep(for: .seconds(1))
            guard let self, self.frameWatchers[run] == nil else { return }
            self.onScreenStop?(run)
            var w = Protocol_V1_ScreenWatch()
            w.run = run
            w.on = false
            _ = try? await self.send(.screenWatch(w))
        }
    }
}

public enum Streams {
    public static func chat(_ project: String) -> String { "chat:\(project)" }
    public static func thread(_ id: String) -> String { "thread:\(id)" }
    public static let inbox = "inbox"
    public static let fleet = "fleet"
    public static func schedules(_ project: String) -> String { "schedules:\(project)" }
}

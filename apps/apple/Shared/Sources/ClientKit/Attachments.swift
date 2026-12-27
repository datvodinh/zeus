import Foundation
import Observation

/// Files on their way into a chat message: photos, camera shots and files from the composer's +, uploaded the moment
/// you add them (to uploads/<date>/), and files already in the project (Project Files, Ask in Chat). The composer
/// shows the project's tray; Send hands the tray to the outbox, which waits until every upload is done.
@MainActor
@Observable
public final class Attachments {
    public enum State: Sendable, Equatable {
        case uploading(Double)
        case ready
        case failed(String)
    }

    public struct Item: Identifiable, Equatable, Sendable {
        public let id: String
        public let project: String
        public let name: String
        public let size: Int64
        public let mime: String
        /// A small JPEG for the tray, for photos and images.
        public let preview: Data?
        /// The file's path in the project: set once the upload is done, or from the start for a project file.
        public var path: String
        public var uploadId: String
        public var state: State
        public var isImage: Bool { mime.hasPrefix("image/") }
    }

    public static let maxBytes: Int64 = 25 << 20
    public static let tooBig = "Files are up to 25 MB"

    public private(set) var items: [Item] = []
    /// Items a sent message holds: no longer in the tray, dropped once the message is in the chat.
    private var held: Set<String> = []
    @ObservationIgnored weak var client: Client?
    @ObservationIgnored private var bodies: [String: Data] = [:]
    @ObservationIgnored private var tasks: [String: Task<Void, Never>] = [:]

    init() {}

    /// What the project's composer shows above the field.
    public func tray(_ project: String) -> [Item] {
        items.filter { $0.project == project && !held.contains($0.id) }
    }

    public func items(_ ids: [String]) -> [Item] {
        ids.compactMap { id in items.first { $0.id == id } }
    }

    /// Starts uploading a file into the project. Returns why it was refused (over 25 MB), or nil.
    @discardableResult
    public func upload(project: String, name: String, data: Data, mime: String, preview: Data? = nil) -> String? {
        guard Int64(data.count) <= Self.maxBytes else { return Self.tooBig }
        let id = "a-\(UUID().uuidString.lowercased())"
        items.append(
            Item(
                id: id, project: project, name: name, size: Int64(data.count), mime: mime, preview: preview,
                path: "", uploadId: "", state: .uploading(0)))
        bodies[id] = data
        start(id)
        return nil
    }

    /// Adds a file already in the project (once per file).
    public func reference(project: String, path: String, size: Int64, mime: String) {
        guard !tray(project).contains(where: { $0.path == path }) else { return }
        let name = path.split(separator: "/").last.map(String.init) ?? path
        items.append(
            Item(
                id: "a-\(UUID().uuidString.lowercased())", project: project, name: name, size: size, mime: mime,
                preview: nil, path: path, uploadId: "", state: .ready))
    }

    public func retry(_ id: String) {
        guard let it = items.first(where: { $0.id == id }), case .failed = it.state else { return }
        start(id)
    }

    public func remove(_ id: String) {
        tasks.removeValue(forKey: id)?.cancel()
        bodies[id] = nil
        held.remove(id)
        items.removeAll { $0.id == id }
    }

    /// Moves the project's tray into a message.
    func take(_ project: String) -> [String] {
        let ids = tray(project).map(\.id)
        held.formUnion(ids)
        return ids
    }

    func giveBack(_ ids: [String]) { held.subtract(ids) }

    func release(_ ids: [String]) {
        for id in ids { remove(id) }
    }

    func uploading(_ ids: [String]) -> Bool {
        items(ids).contains { if case .uploading = $0.state { true } else { false } }
    }

    /// Why the first of these that could not be uploaded failed; nil when none did.
    func failure(_ ids: [String]) -> String? {
        items(ids).lazy.compactMap { if case .failed(let why) = $0.state { why } else { nil } }.first
    }

    func retryFailed(_ ids: [String]) {
        for id in ids { retry(id) }
    }

    func refs(_ ids: [String]) -> [Protocol_V1_ChatAttachment] {
        items(ids).map { it in
            var a = Protocol_V1_ChatAttachment()
            if it.uploadId.isEmpty { a.path = it.path } else { a.uploadID = it.uploadId }
            return a
        }
    }

    private func set(_ id: String, _ f: (inout Item) -> Void) {
        if let i = items.firstIndex(where: { $0.id == id }) { f(&items[i]) }
    }

    public func put(project: String, name: String, data: Data, mime: String) async throws -> String {
        guard Int64(data.count) <= Self.maxBytes else { throw BrokerError(Self.tooBig) }
        guard let client, let req = Self.request(client, project: project, name: name, mime: mime) else { return "" }
        let (out, res) = try await client.session.upload(for: req, from: data)
        let code = (res as? HTTPURLResponse)?.statusCode ?? 0
        guard code == 200 else {
            let why = String(data: out, encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
            throw BrokerError(code == 413 ? Self.tooBig : why.isEmpty ? "Upload failed" : why)
        }
        return (try? JSONDecoder().decode(Uploaded.self, from: out))?.path ?? ""
    }

    private static func request(_ client: Client, project: String, name: String, mime: String) -> URLRequest? {
        var c = URLComponents(url: client.base.appending(path: "v1/files/\(project)/upload"), resolvingAgainstBaseURL: false)
        c?.queryItems = [URLQueryItem(name: "name", value: name)]
        guard let url = c?.url else { return nil }
        var req = URLRequest(url: url)
        req.httpMethod = "POST"
        req.setValue(mime, forHTTPHeaderField: "Content-Type")
        if let scheme = client.base.scheme, let host = client.base.host() {
            req.setValue("\(scheme)://\(host)\(client.base.port.map { ":\($0)" } ?? "")", forHTTPHeaderField: "Origin")
        }
        return req
    }

    private func start(_ id: String) {
        guard let client, let it = items.first(where: { $0.id == id }), let body = bodies[id] else { return }
        set(id) { $0.state = .uploading(0) }
        guard let req = Self.request(client, project: it.project, name: it.name, mime: it.mime) else { return }
        let progress = UploadProgress { [weak self] p in
            Task { @MainActor in
                self?.set(id) { if case .uploading = $0.state { $0.state = .uploading(p) } }
            }
        }
        let session = client.session
        tasks[id] = Task { [weak self] in
            do {
                let (data, res) = try await session.upload(for: req, from: body, delegate: progress)
                let code = (res as? HTTPURLResponse)?.statusCode ?? 0
                guard code == 200 else {
                    let why = String(data: data, encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
                    throw BrokerError(code == 413 ? Self.tooBig : why.isEmpty ? "Upload failed" : why)
                }
                let out = try JSONDecoder().decode(Uploaded.self, from: data)
                self?.set(id) {
                    $0.path = out.path
                    $0.uploadId = out.upload_id
                    $0.state = .ready
                }
                self?.bodies[id] = nil
            } catch {
                if Task.isCancelled { return }
                self?.set(id) { $0.state = .failed(error.localizedDescription) }
            }
            self?.tasks[id] = nil
        }
    }

    private struct Uploaded: Decodable {
        // The broker's JSON key.
        // swift-format-ignore: AlwaysUseLowerCamelCase
        let upload_id: String  // swiftlint:disable:this identifier_name
        let path: String
    }
}

private final class UploadProgress: NSObject, URLSessionTaskDelegate, @unchecked Sendable {
    let report: @Sendable (Double) -> Void

    init(_ report: @escaping @Sendable (Double) -> Void) {
        self.report = report
    }

    func urlSession(
        _ session: URLSession, task: URLSessionTask, didSendBodyData bytesSent: Int64, totalBytesSent: Int64,
        totalBytesExpectedToSend: Int64
    ) {
        guard totalBytesExpectedToSend > 0 else { return }
        report(Double(totalBytesSent) / Double(totalBytesExpectedToSend))
    }
}

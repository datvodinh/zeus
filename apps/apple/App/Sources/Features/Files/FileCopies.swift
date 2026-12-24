import AppRules
import ClientKit
import Foundation
import Observation

@MainActor
enum FileCopies {
    private static var held: [URL: Bool] = [:]

    static func place(_ client: Client, _ project: String, _ path: String, version: Int32) -> URL {
        DiskCache(broker: client.base).dir.appending(path: "files/\(project)/v\(version)/\(path)")
    }

    static func has(_ client: Client, _ project: String, _ e: Protocol_V1_FileEntry) -> Bool {
        let at = place(client, project, e.path, version: e.version)
        if held[at] == true { return true }
        let here = FileManager.default.fileExists(atPath: at.path)
        if here { held[at] = true }
        return here
    }

    static func keep(_ data: Data, at url: URL) {
        try? FileManager.default.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
        if (try? data.write(to: url, options: .atomic)) != nil { held[url] = true }
    }

    static func moved(_ client: Client, _ project: String, _ from: String, _ to: Protocol_V1_FileEntry, version: Int32) {
        let old = place(client, project, from, version: version)
        if let data = try? Data(contentsOf: old) { keep(data, at: place(client, project, to.path, version: to.version)) }
    }
}

@MainActor
@Observable
final class FileLoad {
    static let most = 2 << 20

    private(set) var data: Data?
    private(set) var text = ""
    private(set) var kind: FileKind?
    private(set) var error = ""
    @ObservationIgnored private var shown: Int32 = -1

    func load(_ client: Client, _ spot: FileSpot, version: Int32, latest: Int32, mime: String) async {
        let (project, path) = (spot.project, spot.path)
        let v = version > 0 ? version : latest
        if data != nil, v > 0, shown == v || (shown == 0 && version == 0) {
            if shown == 0, let data { FileCopies.keep(data, at: FileCopies.place(client, project, path, version: v)) }
            shown = v
            return
        }
        error = ""
        let copy = FileCopies.place(client, project, path, version: v)
        if v > 0, let kept = try? Data(contentsOf: copy) {
            show(kept, path, mime, v)
            return
        }
        guard let url = FileLink.raw(client.base, project, path, version: version) else { return }
        do {
            let (got, answer) = try await URLSession.shared.data(from: url)
            let code = (answer as? HTTPURLResponse)?.statusCode ?? 200
            guard code < 400 else { throw BrokerError(code == 404 ? "It\u{2019}s no longer there." : "The server isn\u{2019}t responding.") }
            if v > 0 { FileCopies.keep(got, at: copy) }
            show(got, path, mime.isEmpty ? answer.mimeType ?? "" : mime, v)
        } catch is CancellationError {
            return
        } catch {
            guard !Task.isCancelled else { return }
            self.error = (error as? BrokerError)?.message ?? "The server isn\u{2019}t responding."
        }
    }

    func again() { shown = -1 }

    private func show(_ data: Data, _ path: String, _ mime: String, _ version: Int32) {
        let kind = FileKind(path, mime: mime)
        shown = version
        self.data = data
        text = ""
        guard kind == .doc || kind == .text || kind == .table else {
            self.kind = kind
            return
        }
        guard kind == .doc || data.count < Self.most, let words = String(data: data, encoding: .utf8) else {
            self.kind = .other
            return
        }
        text = words
        self.kind = kind
    }
}

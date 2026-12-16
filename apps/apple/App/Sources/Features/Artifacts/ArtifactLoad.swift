import AppRules
import ClientKit
import CoreFFI
import Foundation

/// What the viewer fetches (docs/product/artifacts.md): a doc's text and pictures from the project's computer, and a
/// page's address on the content host, which the broker gives for an hour and the app keeps until ten minutes before.
@MainActor
enum ArtifactLoad {
    private struct Kept {
        let url: URL
        let until: Date
    }

    private static var pages: [URL: Kept] = [:]
    private static let unreachable = "Couldn\u{2019}t reach the project\u{2019}s computer."

    static func text(_ base: URL, _ a: ArtifactVm) async throws -> String {
        guard let url = ArtifactWords.raw(base, a.project, a.name, version: a.version) else { throw BrokerError(unreachable) }
        let (data, res) = try await URLSession.shared.data(from: url)
        try check(res)
        return String(decoding: data, as: UTF8.self)
    }

    static func page(_ base: URL, _ a: ArtifactVm) async throws -> URL {
        guard let open = ArtifactWords.open(base, a.project, a.name, version: a.version) else { throw BrokerError(unreachable) }
        if let k = pages[open], k.until.timeIntervalSinceNow > 600 { return k.url }
        let (data, res) = try await URLSession.shared.data(from: open)
        try check(res)
        guard let j = try? JSONSerialization.jsonObject(with: data) as? [String: Any], let s = j["url"] as? String, let url = URL(string: s)
        else { throw BrokerError(unreachable) }
        let ms = (j["expires_ms"] as? NSNumber)?.doubleValue ?? 0
        pages[open] = Kept(url: url, until: Date(timeIntervalSince1970: ms / 1000))
        return url
    }

    /// Where a version's pictures are: its own files, and nothing on another host.
    nonisolated static func pictures(_ base: URL, _ a: ArtifactVm) -> (String) -> URL? {
        { src in
            ArtifactWords.bundlePath(entry: a.entry, src: src).flatMap { ArtifactWords.raw(base, a.project, a.name, version: a.version, path: $0) }
        }
    }

    /// What a failed fetch says: gone, or the computer out of reach.
    static func words(_ error: Error) -> String {
        (error as? BrokerError)?.message ?? unreachable
    }

    private static func check(_ res: URLResponse) throws {
        let code = (res as? HTTPURLResponse)?.statusCode ?? 200
        if code == 404 { throw BrokerError("It\u{2019}s no longer there.") }
        if code >= 400 { throw BrokerError(unreachable) }
    }
}

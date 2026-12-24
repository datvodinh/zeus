import AppRules
import ClientKit
import CoreFFI
import Foundation

@MainActor
enum ArtifactLoad {
    private struct Kept {
        let url: URL
        let at: Date
    }

    private static var pages: [URL: Kept] = [:]
    private static var bodies: [URL: ArtifactBodyVm] = [:]
    private static let unreachable = "Couldn\u{2019}t reach the project\u{2019}s machine."

    static func text(_ base: URL, _ a: ArtifactVm) async throws -> String {
        guard let url = ArtifactWords.raw(base, a.project, a.name, version: a.version) else { throw BrokerError(unreachable) }
        let (data, res) = try await URLSession.shared.data(from: url)
        try check(res)
        return String(decoding: data, as: UTF8.self)
    }

    static func body(_ base: URL, _ a: ArtifactVm) async throws -> ArtifactBodyVm {
        let at = ArtifactWords.raw(base, a.project, a.name, version: a.version)
        if let at, let kept = bodies[at] { return kept }
        let lone = a.kind == "media" && a.entry != "media.json"
        let words = lone ? "" : try await text(base, a)
        let body = artifactBody(kind: a.kind, entry: a.entry, text: words)
        if bodies.count > 60 { bodies = [:] }
        if let at { bodies[at] = body }
        return body
    }

    static func page(_ base: URL, _ a: ArtifactVm) async throws -> URL {
        guard let open = ArtifactWords.open(base, a.project, a.name, version: a.version) else { throw BrokerError(unreachable) }
        if let k = pages[open], -k.at.timeIntervalSinceNow < 60 { return k.url }
        let (data, res) = try await URLSession.shared.data(from: open)
        try check(res)
        guard let j = try? JSONSerialization.jsonObject(with: data) as? [String: Any], let s = j["url"] as? String, let url = URL(string: s)
        else { throw BrokerError(unreachable) }
        pages[open] = Kept(url: url, at: Date())
        return url
    }

    nonisolated static func pictures(_ base: URL, _ a: ArtifactVm) -> (String) -> URL? {
        { src in
            ArtifactWords.bundlePath(entry: a.entry, src: src).flatMap { ArtifactWords.raw(base, a.project, a.name, version: a.version, path: $0) }
        }
    }

    static func words(_ error: Error) -> String {
        (error as? BrokerError)?.message ?? unreachable
    }

    private static func check(_ res: URLResponse) throws {
        let code = (res as? HTTPURLResponse)?.statusCode ?? 200
        if code == 404 { throw BrokerError("It\u{2019}s no longer there.") }
        if code >= 400 { throw BrokerError(unreachable) }
    }
}

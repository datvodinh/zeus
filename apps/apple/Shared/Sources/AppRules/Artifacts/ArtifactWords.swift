import Foundation

/// An artifact's words and addresses (docs/product/artifacts.md): what its kind is called, the line on its card,
/// where a version's files and its page are fetched, and which pictures a doc may show.
public enum ArtifactWords {
    /// What a person calls the kind: a doc, or a page an agent made in HTML.
    public static func kind(_ kind: String) -> String { kind == "html" ? "Page" : "Doc" }

    /// The kind's symbol.
    public static func icon(_ kind: String) -> String { kind == "html" ? "chevron.left.forwardslash.chevron.right" : "doc.text" }

    /// The line under an artifact's title: "Doc · v3 · 15:18", without the time when there is none.
    public static func line(kind: String, version: Int32, ms: Int64 = 0, now: Date = Date()) -> String {
        [Self.kind(kind), "v\(version)", Fmt.mark(ms, now: now)].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
    }

    /// One file of a version, from the project's computer: the entry when the path is empty.
    public static func raw(_ base: URL, _ project: String, _ name: String, version: Int32, path: String = "") -> URL? {
        var q = [URLQueryItem(name: "version", value: "\(version)")]
        if !path.isEmpty { q.append(URLQueryItem(name: "path", value: path)) }
        return link(base, project, name, "raw", q)
    }

    /// Where a version's page opens: the broker answers with an address on the content host.
    public static func open(_ base: URL, _ project: String, _ name: String, version: Int32) -> URL? {
        link(base, project, name, "open", [URLQueryItem(name: "version", value: "\(version)")])
    }

    private static func link(_ base: URL, _ project: String, _ name: String, _ what: String, _ q: [URLQueryItem]) -> URL? {
        var c = URLComponents(url: base.appending(path: "v1/artifacts/\(project)/\(name)/\(what)"), resolvingAgainstBaseURL: false)
        c?.queryItems = q
        return c?.url
    }

    /// Whether a page may go to an address: its own files, under its own address on the content host, or a blank
    /// frame of its own. Anything else, another site or another page on the host, is refused.
    public static func inside(_ url: URL, home: URL) -> Bool {
        if url.scheme == "about" { return true }
        let own = home.absoluteString
        guard let slash = own.lastIndex(of: "/") else { return false }
        return url.absoluteString.hasPrefix(own[...slash])
    }

    /// A picture a doc names, as a path in its own folder beside the entry; nil for an address anywhere else, which
    /// the doc then shows as words.
    public static func bundlePath(entry: String, src: String) -> String? {
        if src.hasPrefix("/") || src.hasPrefix("#") || src.firstMatch(of: /^[A-Za-z][A-Za-z0-9+.\-]*:/) != nil { return nil }
        var dir = ""
        if let slash = entry.lastIndex(of: "/") { dir = String(entry[...slash]) }
        let file = src.split(omittingEmptySubsequences: false) { $0 == "?" || $0 == "#" }.first.map(String.init) ?? ""
        var out: [String] = []
        for part in (dir + file).split(separator: "/", omittingEmptySubsequences: false) {
            if part.isEmpty || part == "." { continue }
            if part == ".." {
                if out.popLast() == nil { return nil }
                continue
            }
            out.append(String(part))
        }
        return out.isEmpty ? nil : out.map { $0.removingPercentEncoding ?? $0 }.joined(separator: "/")
    }
}

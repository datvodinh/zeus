import Foundation

/// An artifact's words and addresses (docs/product/artifacts.md): what its kind is called, the line on its card,
/// where a version's files and its page are fetched, and which pictures a doc may show.
public enum ArtifactWords {
    private static let kinds: [String: (word: String, icon: String, part: String)] = [
        "doc": ("Doc", "doc.text", "a section"),
        "html": ("Page", "chevron.left.forwardslash.chevron.right", "the page"),
        "deck": ("Deck", "display", "a slide"),
        "table": ("Table", "tablecells", "a row"),
        "chart": ("Chart", "chart.bar", "the chart"),
        "diagram": ("Diagram", "point.3.connected.trianglepath.dotted", "a box"),
        "media": ("Media", "photo", "an item")
    ]

    /// What a person calls the kind: a doc, a page an agent made in HTML, a deck, a table, a chart, a diagram or media.
    public static func kind(_ kind: String) -> String { kinds[kind]?.word ?? "Doc" }

    /// The kind's symbol.
    public static func icon(_ kind: String) -> String { kinds[kind]?.icon ?? "doc.text" }

    /// What comment mode asks for: "Tap a slide to comment"; with a pointer, "Click a row to comment".
    public static func pickHint(_ kind: String, click: Bool) -> String {
        "\(click ? "Click" : "Tap") \(kinds[kind]?.part ?? "the page") to comment"
    }

    /// A pin's name: how many comments it holds, and whether every one sent to the agent is answered.
    public static func pinLabel(count: Int, done: Bool) -> String {
        "\(count) comment\(count == 1 ? "" : "s")\(done ? ", answered" : "")"
    }

    /// The line under an artifact's title: "Doc · v3 · 15:18", without the time when there is none.
    public static func line(kind: String, version: Int32, ms: Int64 = 0, now: Int64 = Fmt.nowMs()) -> String {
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

import Foundation

enum FileLink {
    static func raw(_ base: URL, _ project: String, _ path: String, version: Int32 = 0) -> URL? {
        link(base, project, "raw", path, version)
    }

    static func thumb(_ base: URL, _ project: String, _ path: String) -> URL? { link(base, project, "thumb", path, 0) }

    private static func link(_ base: URL, _ project: String, _ what: String, _ path: String, _ version: Int32) -> URL? {
        var parts = URLComponents(url: base.appending(path: "v1/files/\(project)/\(what)"), resolvingAgainstBaseURL: false)
        parts?.queryItems = [URLQueryItem(name: "path", value: path)] + (version > 0 ? [URLQueryItem(name: "v", value: "\(version)")] : [])
        return parts?.url
    }
}

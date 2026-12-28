import Foundation

public enum FileKind: Sendable, Equatable {
    case picture, doc, table, text, pdf, archive, other

    /// What a text is called by its ending.
    private static let written = [
        "txt": "Text", "log": "Log", "json": "JSON", "yaml": "YAML", "yml": "YAML", "toml": "TOML", "go": "Go", "rs": "Rust", "swift": "Swift",
        "ts": "TypeScript", "tsx": "TypeScript", "js": "JavaScript", "jsx": "JavaScript", "mjs": "JavaScript", "py": "Python", "rb": "Ruby",
        "java": "Java", "kt": "Kotlin", "c": "C", "h": "C", "cpp": "C++", "sh": "Shell", "sql": "SQL", "html": "HTML", "css": "CSS", "xml": "XML",
        "ini": "Settings", "env": "Settings"
    ]
    private static let pictures: Set = ["png", "jpg", "jpeg", "gif", "webp", "heic", "svg"]
    private static let archives: Set = ["zip", "gz", "tgz", "tar", "bz2", "xz", "zst", "7z", "rar"]
    private static let plain: Set = ["", "txt", "log"]

    public static func ext(_ name: String) -> String {
        guard let dot = name.lastIndex(of: "."), dot > name.startIndex else { return "" }
        return name[name.index(after: dot)...].lowercased()
    }

    public init(_ path: String, mime: String = "") {
        let ext = Self.ext(path)
        self =
            switch ext {
            case "md", "markdown": .doc
            case "csv", "tsv": .table
            case "pdf": .pdf
            case _ where mime.hasPrefix("image/") || Self.pictures.contains(ext): .picture
            case _ where Self.archives.contains(ext): .archive
            case _ where mime.hasPrefix("text/") || ["json", "xml", "javascript"].contains(where: mime.contains) || Self.written[ext] != nil:
                .text
            default: .other
            }
    }

    public static func icon(_ path: String, mime: String = "") -> KindIcon {
        switch Self(path, mime: mime) {
        case .picture: .photo
        case .table: .table
        case .pdf: .pdf
        case .text: plain.contains(ext(path)) ? .doc : .code
        case .doc: .doc
        case .archive: .zip
        case .other: .file
        }
    }

    /// What a file is, in a word.
    public static func word(_ path: String, mime: String = "") -> String {
        switch Self(path, mime: mime) {
        case .picture: "Picture"
        case .table: "Table"
        case .pdf: "PDF"
        case .text: written[ext(path)] ?? "Text"
        case .doc: "Document"
        case .archive: "Archive"
        case .other: "File"
        }
    }
}

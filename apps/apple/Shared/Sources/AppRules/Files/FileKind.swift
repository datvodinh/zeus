import Foundation

public enum FileKind: Sendable, Equatable {
    case picture, doc, table, text, pdf, other

    private static let texts = Set(
        "txt log json yaml yml toml go rs swift ts tsx js jsx mjs py rb java kt c h cpp sh sql html css xml ini env"
            .split(separator: " ").map(String.init))
    private static let pictures: Set = ["png", "jpg", "jpeg", "gif", "webp", "heic", "svg"]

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
            case _ where mime.hasPrefix("text/") || ["json", "xml", "javascript"].contains(where: mime.contains) || Self.texts.contains(ext):
                .text
            default: .other
            }
    }

    public static func icon(_ path: String, mime: String = "") -> String {
        switch FileKind(path, mime: mime) {
        case .picture: "photo"
        case .table: "tablecells"
        case .pdf: "doc.richtext"
        case .text where !["", "txt", "log"].contains(ext(path)): "chevron.left.forwardslash.chevron.right"
        case .doc, .text: "doc.text"
        case .other: "doc"
        }
    }
}

import AppRules
import ClientKit
import Foundation

extension Protocol_V1_FileEntry: @retroactive Filed {
    public var isDir: Bool { kind == "dir" }
    var isImage: Bool { mime.hasPrefix("image/") }
    var ext: String { (name as NSString).pathExtension.lowercased() }
    var parent: String { FileWords.parent(path) }
    var title: String { isDir ? FileWords.folder(path) : name }
    var icon: KindIcon { path == ".trash" ? .trash : isDir ? .folder : FileKind.icon(path, mime: mime) }
    func made(in project: String) -> String { isDir ? FileWords.count(Int(childCount)) : madeBy(in: project) }
    func madeBy(in project: String) -> String { FileWords.line([conflictOf.isEmpty ? "" : "Second version", FileWords.who(by, in: project)]) }
    public var isFixed: Bool { readOnly || path == "README.md" || path == "memory" || path.hasPrefix("memory/") }
}

enum FileWords {
    private static let named = ["": "Files", "outputs": "From agents", "uploads": "From you", "memory": "Memory", ".trash": "Recently Deleted"]

    static func who(_ by: Protocol_V1_FileBy, in project: String) -> String {
        switch by.kind {
        case "human": "You"
        case "thread": by.threadTitle.isEmpty ? "A thread" : by.threadTitle
        default: project
        }
    }

    static func size(_ b: Int64) -> String {
        if b < 1024 { return "\(b) B" }
        if b < 1024 * 1024 { return "\(Int((Double(b) / 1024).rounded())) KB" }
        let mb = Double(b) / 1024 / 1024
        return mb < 10 ? String(format: "%.1f MB", mb) : "\(Int(mb.rounded())) MB"
    }

    static func base(_ path: String) -> String { (path as NSString).lastPathComponent }
    static func parent(_ path: String) -> String { (path as NSString).deletingLastPathComponent }

    static func folder(_ path: String) -> String {
        if let name = named[path] { return name }
        return path.hasPrefix(".trash/") ? "Recently Deleted" : base(path)
    }

    static func trail(_ path: String) -> String {
        let at = parent(path)
        return at.hasPrefix("uploads/") ? "From you" : folder(at)
    }

    /// What a file is and how large, for the line under its name.
    static func about(_ path: String, mime: String, size: Int64) -> String {
        line([FileKind.word(path, mime: mime), size > 0 ? self.size(size) : ""])
    }

    static func line(_ parts: [String]) -> String { parts.filter { !$0.isEmpty }.joined(separator: ", ") }
    static func count(_ n: Int) -> String { Fmt.count(n, "file") }
}

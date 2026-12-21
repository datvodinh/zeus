import ClientKit
import DesignSystem
import SwiftUI

/// A file to open full screen: its project and path, an earlier version, the line search found, and its entry when the
/// list that opened it had one.
struct FileOpen: Identifiable, Hashable {
    var project: String
    var path: String
    var version: Int32 = 0
    var line = 0
    var entry: Protocol_V1_FileEntry?
    var id: String { "\(project):\(path):\(version):\(line)" }
}

extension Protocol_V1_FileEntry {
    var isDir: Bool { kind == "dir" }
    var isImage: Bool { mime.hasPrefix("image/") }
    var ext: String { (name as NSString).pathExtension.lowercased() }
    var parent: String { (path as NSString).deletingLastPathComponent }
    var who: String { FileWords.who(by) }
}

enum FileWords {
    static func who(_ by: Protocol_V1_FileBy) -> String {
        switch by.kind {
        case "human": "You"
        case "thread": by.threadTitle.isEmpty ? "A thread" : by.threadTitle
        default: "Coordinator"
        }
    }

    /// 24-hour "10:06" today, "Yesterday", or "Nov 24".
    static func when(_ ms: Int64, now: Int64 = Fmt.nowMs()) -> String {
        guard ms > 0 else { return "" }
        let cal = Calendar.current
        let d = Fmt.date(ms)
        let n = Fmt.date(now)
        let f = DateFormatter()
        if cal.isDate(d, inSameDayAs: n) {
            f.dateFormat = "HH:mm"
            return f.string(from: d)
        }
        if let y = cal.date(byAdding: .day, value: -1, to: n), cal.isDate(d, inSameDayAs: y) { return "Yesterday" }
        f.setLocalizedDateFormatFromTemplate("MMM d")
        return f.string(from: d)
    }

    static func size(_ b: Int64) -> String {
        if b < 1024 { return "\(b) B" }
        if b < 1024 * 1024 { return "\(Int((Double(b) / 1024).rounded())) KB" }
        let mb = Double(b) / 1024 / 1024
        return mb < 10 ? String(format: "%.1f MB", mb) : "\(Int(mb.rounded())) MB"
    }

    /// A folder as the apps name it: Outputs, Uploads, Memory, Root, or its own name.
    static func folder(_ path: String) -> String {
        let top = path.split(separator: "/").first.map(String.init) ?? ""
        switch top {
        case "": return "Root"
        case "outputs": return "Outputs"
        case "uploads": return "Uploads"
        case "memory": return "Memory"
        case ".trash": return "Recently Deleted"
        default: return (path as NSString).lastPathComponent
        }
    }

    /// "Memory › Knowledge": the folders above a file.
    static func trail(_ path: String) -> String {
        let parts = (path as NSString).deletingLastPathComponent.split(separator: "/").map(String.init)
        if parts.isEmpty { return "Root" }
        var out = [folder(parts[0])]
        out += parts.dropFirst().map { $0.prefix(1).uppercased() + $0.dropFirst() }
        if parts.first == "uploads", out.count > 1 { out = [out[0]] }
        return out.joined(separator: " \u{203A} ")
    }

    static func icon(_ e: Protocol_V1_FileEntry) -> String {
        if e.isDir { return e.path == ".trash" ? "trash" : "folder" }
        return icon(name: e.name)
    }

    static func icon(name: String) -> String {
        let code = ["csv", "json", "js", "ts", "tsx", "jsx", "go", "rs", "swift", "py", "sh", "yaml", "yml", "toml", "sql", "html", "css", "xml"]
        let ext = (name as NSString).pathExtension.lowercased()
        if code.contains(ext) { return "chevron.left.forwardslash.chevron.right" }
        if ["png", "jpg", "jpeg", "gif", "webp", "heic"].contains(ext) { return "photo" }
        return "doc.text"
    }

    /// Words with their times and sizes in Geist Mono, joined by " · ".
    static func line(_ parts: [String], size: CGFloat = 14) -> Text {
        var out = Text(verbatim: "")
        for (i, p) in parts.filter({ !$0.isEmpty }).enumerated() {
            if i > 0 { out = Text("\(out)\(Text(verbatim: " \u{00B7} "))") }
            if let r = p.range(of: #"^[\d.]+(?= (B|KB|MB)$)"#, options: .regularExpression) {
                out = Text("\(out)\(Text(verbatim: String(p[r])).font(Theme.mono(size)))\(Text(verbatim: String(p[r.upperBound...])))")
                continue
            }
            let mono = p.range(of: #"^(\d{1,2}:\d{2}|v\d+)$"#, options: .regularExpression) != nil
            out = Text("\(out)\(mono ? Text(verbatim: p).font(Theme.mono(size)) : Text(verbatim: p))")
        }
        return out
    }
}

enum FileLink {
    static func raw(_ base: URL, _ project: String, _ path: String, version: Int32 = 0) -> URL? {
        link(base, project, "raw", path, version)
    }

    static func thumb(_ base: URL, _ project: String, _ path: String, version: Int32 = 0) -> URL? {
        link(base, project, "thumb", path, version)
    }

    private static func link(_ base: URL, _ project: String, _ what: String, _ path: String, _ version: Int32) -> URL? {
        var c = URLComponents(url: base.appending(path: "v1/files/\(project)/\(what)"), resolvingAgainstBaseURL: false)
        c?.queryItems = [URLQueryItem(name: "path", value: path)] + (version > 0 ? [URLQueryItem(name: "v", value: "\(version)")] : [])
        return c?.url
    }

    /// Where a downloaded file is kept, so it opens offline.
    static func local(_ project: String, _ path: String, version: Int32) -> URL {
        let dir = FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("files/\(project)/v\(version)", isDirectory: true)
        return dir.appendingPathComponent(path)
    }

    static func saved(_ e: Protocol_V1_FileEntry, project: String) -> Bool {
        FileManager.default.fileExists(atPath: local(project, e.path, version: e.version).path)
    }
}

/// The square on the left of a file row: a thumbnail for images, else a glyph for the kind of file.
struct FileIcon: View {
    @Environment(Client.self) private var client
    var project: String
    var path: String
    var symbol: String
    var image = false
    var side: CGFloat = 44

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: 10, style: .continuous)
        ZStack {
            shape.fill(Theme.fill3)
            if image, let u = FileLink.thumb(client.base, project, path) {
                AsyncImage(url: u) { img in
                    img.resizable().scaledToFill()
                } placeholder: {
                    glyph
                }
            } else {
                glyph
            }
        }
        .frame(width: side, height: side)
        .clipShape(shape)
        .accessibilityHidden(true)
    }

    private var glyph: some View {
        Image(systemName: symbol).font(.scaled(size: 16, weight: .medium)).foregroundStyle(Theme.text2).accessibilityHidden(true)
    }
}

/// One file or folder: 68 pt, the icon, the name over its line, a count for folders, and a chevron. On the Mac it
/// is the dense row.
struct FileRow: View {
    let project: String
    let entry: Protocol_V1_FileEntry
    var title: String?
    var sub: Text?
    var lock = false
    var copy = false
    var count: Int?
    var dim = false
    var highlight = false
    var symbol: String?
    var id: String?
    let action: () -> Void

    var body: some View {
        Button(action: action) { if DeskLook.pointer { dense } else { stacked } }
            .buttonStyle(.plain)
            .animation(.easeOut(duration: 0.4), value: highlight)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier(id ?? (entry.isDir ? "file-folder" : copy ? "file-conflict" : "file-row"))
            .fileDrag(project: project, path: entry.path, on: !entry.isDir && !dim)
    }

    private var dense: some View {
        FileDenseRow(
            name: title ?? entry.name, symbol: symbol ?? FileWords.icon(entry), sub: sub, lock: lock, copy: copy, count: count, dim: dim,
            highlight: highlight)
    }

    private var stacked: some View {
        HStack(spacing: 14) {
            FileIcon(project: project, path: entry.path, symbol: symbol ?? FileWords.icon(entry), image: entry.isImage && !dim)
            VStack(alignment: .leading, spacing: 2) {
                Text(title ?? entry.name).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                if let sub {
                    HStack(spacing: 4) {
                        if lock { Image(systemName: "lock").font(.scaled(size: 11, weight: .semibold)).accessibilityLabel("Read only") }
                        if copy { Image(systemName: "square.on.square").font(.scaled(size: 11, weight: .semibold)).accessibilityLabel("Conflict copy") }
                        sub.lineLimit(1)
                    }
                    .font(Theme.F.status)
                    .foregroundStyle(Theme.text2)
                }
            }
            Spacer(minLength: 6)
            if let count { Text("\(count)").font(Theme.F.body).monospacedDigit().foregroundStyle(Theme.text2) }
            Image(systemName: dim ? "icloud" : "chevron.right")
                .font(.scaled(size: 14, weight: .semibold))
                .foregroundStyle(Theme.text3)
                .accessibilityLabel(dim ? "Not downloaded" : "")
                .accessibilityHidden(!dim)
        }
        .padding(.horizontal, Theme.S.cell)
        .frame(height: CGFloat(68).grown)
        .background(highlight ? Theme.fill3 : Color.clear)
        .contentShape(Rectangle())
        .opacity(dim ? 0.45 : 1)
    }
}

/// The line under a file's name in lists: who wrote it, when, and its size; "Conflict copy · who" for a conflict copy.
func fileSub(_ e: Protocol_V1_FileEntry, size: Bool = true) -> Text {
    if !e.conflictOf.isEmpty { return FileWords.line(["Conflict copy", e.who, FileWords.when(e.modifiedMs)]) }
    return FileWords.line([e.who, FileWords.when(e.modifiedMs), size ? FileWords.size(e.size) : ""])
}

extension EnvironmentValues {
    /// Opens a file full screen, from the nearest screen that hosts the viewer.
    @Entry var openFile: (@MainActor @Sendable (FileOpen) -> Void)?
}

private struct FileHost: ViewModifier {
    @State private var open: FileOpen?

    func body(content: Content) -> some View {
        content
            .environment(\.openFile, { open = $0 })
            #if os(iOS)
                .fullScreenCover(item: $open) { FileViewer(target: $0) }
            #else
                .sheet(item: $open) { FileViewer(target: $0) }
            #endif
    }
}

extension View {
    /// Lets the screens inside open files full screen.
    func fileHost() -> some View { modifier(FileHost()) }
}

import AppRules
import ClientKit
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

#if os(iOS)
    import UIKit
#endif

/// A file dropped on the app, copied out of the drag before the system takes its copy away.
struct DroppedFile: Transferable {
    let url: URL

    static var transferRepresentation: some TransferRepresentation {
        FileRepresentation(importedContentType: .item) { received in
            let dir = FileManager.default.temporaryDirectory.appending(path: "drops/\(UUID().uuidString)", directoryHint: .isDirectory)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            let to = dir.appending(path: received.file.lastPathComponent)
            try FileManager.default.copyItem(at: received.file, to: to)
            return DroppedFile(url: to)
        }
    }
}

extension View {
    /// Files dropped on a chat join its composer's tray (prototype "Drop files on the chat"): a dashed outline and
    /// "Drop to attach" while a drag is over it.
    func fileDrop(project: String, on: Bool = true) -> some View { modifier(FileDropZone(project: project, on: on)) }
}

private struct FileDropZone: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    let on: Bool
    @State private var over = false

    func body(content: Content) -> some View {
        if on {
            content
                .dropDestination(for: DroppedFile.self) { files, _ in
                    take(files)
                    return true
                } isTargeted: {
                    over = $0
                }
                .overlay {
                    if over {
                        RoundedRectangle(cornerRadius: 14, style: .continuous)
                            .strokeBorder(Theme.text3, style: StrokeStyle(lineWidth: 2, dash: [6, 4]))
                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg.opacity(0.6)))
                            .overlay {
                                Text("Drop to attach").font(.scaled(size: 15, weight: .semibold)).foregroundStyle(Theme.text)
                            }
                            .padding(10)
                            .allowsHitTesting(false)
                            .accessibilityIdentifier("drop-to-attach")
                    }
                }
        } else {
            content
        }
    }

    /// Each file goes up as the plus's Files sends it; what is left out gets one toast.
    private func take(_ files: [DroppedFile]) {
        var verdicts: [FileDrop.Verdict] = []
        for f in files {
            defer { try? FileManager.default.removeItem(at: f.url.deletingLastPathComponent()) }
            let values = try? f.url.resourceValues(forKeys: [.fileSizeKey, .isDirectoryKey])
            let v = FileDrop.verdict(
                DroppedItem(size: Int64(values?.fileSize ?? 0), folder: values?.isDirectory ?? false), limit: Attachments.maxBytes)
            verdicts.append(v)
            guard v == .attach, let d = try? Data(contentsOf: f.url) else { continue }
            let mime = UTType(filenameExtension: f.url.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
            if let why = client.attachments.upload(project: project, name: f.url.lastPathComponent, data: d, mime: mime, preview: Self.preview(d, mime)) {
                model.show(why)
            }
        }
        if let why = FileDrop.refusal(verdicts, tooBig: Attachments.tooBig) { model.show(why) }
    }

    /// A small JPEG for the tray, as the plus's Photos makes; the Mac's tray shows the thumbnail once it is up.
    private static func preview(_ d: Data, _ mime: String) -> Data? {
        #if os(iOS)
            guard mime.hasPrefix("image/"), let img = UIImage(data: d) else { return nil }
            return img.preparingThumbnail(of: CGSize(width: 160, height: 160 * img.size.height / max(1, img.size.width)))?
                .jpegData(compressionQuality: 0.7)
        #else
            nil
        #endif
    }
}

import ClientKit
import SwiftUI
import UniformTypeIdentifiers

/// A project's file dragged out of the app: the file itself, downloaded when it is dropped.
struct ProjectFileDrag: Transferable {
    let url: URL
    let name: String

    static var transferRepresentation: some TransferRepresentation {
        FileRepresentation(exportedContentType: .data) { f in
            let (tmp, res) = try await URLSession.shared.download(from: f.url)
            let code = (res as? HTTPURLResponse)?.statusCode ?? 200
            guard code < 400 else { throw BrokerError(code == 404 ? "It\u{2019}s no longer there." : "The server isn\u{2019}t responding.") }
            let dir = FileManager.default.temporaryDirectory.appending(path: "drags/\(UUID().uuidString)", directoryHint: .isDirectory)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            let to = dir.appending(path: f.name)
            try FileManager.default.moveItem(at: tmp, to: to)
            return SentTransferredFile(to)
        }
        .suggestedFileName { $0.name }
    }
}

extension View {
    /// On the desk an attachment or a file row drags out to Finder or another app as the file.
    func fileDrag(project: String, path: String, on: Bool = true) -> some View {
        modifier(FileDragOut(project: project, path: path, on: on))
    }
}

private struct FileDragOut: ViewModifier {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let path: String
    let on: Bool

    func body(content: Content) -> some View {
        if on, nav.desk, !path.isEmpty, let url = FileLink.raw(client.base, project, path) {
            content.draggable(ProjectFileDrag(url: url, name: (path as NSString).lastPathComponent))
        } else {
            content
        }
    }
}

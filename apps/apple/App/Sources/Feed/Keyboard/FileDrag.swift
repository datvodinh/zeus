import ClientKit
import CoreTransferable
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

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
    func fileDrag(project: String, path: String, on: Bool = true) -> some View {
        modifier(FileDragOut(project: project, path: path, on: on))
    }
}

private struct FileDragOut: ViewModifier {
    @Environment(Client.self) private var client
    let project: String
    let path: String
    let on: Bool

    func body(content: Content) -> some View {
        if on, Kit.wide, !path.isEmpty, let url = FileLink.raw(client.base, project, path) {
            content.draggable(ProjectFileDrag(url: url, name: FileWords.base(path)))
        } else {
            content
        }
    }
}

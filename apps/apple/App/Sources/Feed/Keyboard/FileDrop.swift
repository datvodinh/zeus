import AppRules
import ClientKit
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

struct DroppedFile: Transferable {
    let url: URL

    static var transferRepresentation: some TransferRepresentation {
        FileRepresentation(importedContentType: .item) { received in
            let dir = FileManager.default.temporaryDirectory.appending(path: "drops/\(UUID().uuidString)", directoryHint: .isDirectory)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            let to = dir.appending(path: received.file.lastPathComponent)
            try FileManager.default.copyItem(at: received.file, to: to)
            return Self(url: to)
        }
    }
}

extension View {
    func fileDrop(project: String, on: Bool = true) -> some View { modifier(FileDropZone(project: project, on: on)) }
}

private struct FileDropZone: ViewModifier {
    @Environment(AppModel.self) private var model
    let project: String
    let on: Bool
    @State private var over = false

    func body(content: Content) -> some View {
        if on {
            content
                .dropDestination(for: DroppedFile.self) { files, _ in
                    model.attach(files.map(\.url), to: project) {
                        for f in files { try? FileManager.default.removeItem(at: f.url.deletingLastPathComponent()) }
                    }
                    return true
                } isTargeted: {
                    over = $0
                }
                .overlay {
                    if over {
                        Theme.rounded(Kit.now.radius.card)
                            .strokeBorder(Theme.accent, lineWidth: 2)
                            .padding(8)
                            .allowsHitTesting(false)
                            .transition(.opacity)
                            .region("drop-to-attach")
                    }
                }
                .animation(.fade, value: over)
        } else {
            content
        }
    }
}

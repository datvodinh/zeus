import ClientKit
import SwiftUI
import UniformTypeIdentifiers

struct AddFile: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    var folder = ""
    @State private var picking = false

    var body: some View {
        Button {
            picking = true
        } label: {
            Image(systemName: "plus")
        }
        .accessibilityLabel("Add a File")
        .accessibilityIdentifier("add-file")
        .onChange(of: nav.addingFile, initial: true) { _, to in
            guard to == project, folder.isEmpty else { return }
            nav.addingFile = nil
            picking = true
        }
        .fileImporter(isPresented: $picking, allowedContentTypes: [.item], allowsMultipleSelection: true) { picked in
            guard case .success(let urls) = picked else { return }
            for url in urls { Task { await put(url) } }
        }
    }

    private func put(_ url: URL) async {
        let scoped = url.startAccessingSecurityScopedResource()
        defer { if scoped { url.stopAccessingSecurityScopedResource() } }
        let size = (try? url.resourceValues(forKeys: [.fileSizeKey]))?.fileSize ?? 0
        guard Int64(size) <= Attachments.maxBytes else {
            model.show(Attachments.tooBig)
            return
        }
        do {
            let data = try Data(contentsOf: url)
            let mime = UTType(filenameExtension: url.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
            let path = try await client.attachments.put(project: project, name: url.lastPathComponent, data: data, mime: mime)
            guard !path.isEmpty, !folder.isEmpty, folder != "uploads" else { return }
            _ = await model.move(path, to: "\(folder)/\(FileWords.base(path))", in: project)
        } catch {
            model.show(error.localizedDescription)
        }
    }
}

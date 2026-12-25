import AppRules
import ClientKit
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

#if os(iOS)
    import PhotosUI
    import UIKit
#endif

enum Adding: String, Identifiable {
    case photos, camera, files, project
    var id: String { rawValue }
}

extension AppModel {
    func attach(_ urls: [URL], to project: String, then done: @escaping () -> Void = {}) {
        let scoped = urls.filter { $0.startAccessingSecurityScopedResource() }
        Task {
            var verdicts: [FileDrop.Verdict] = []
            for url in urls {
                let file = await Outgoing.read(url, limit: Attachments.maxBytes)
                verdicts.append(file.verdict)
                if let out = file.out { attach(out, to: project) }
            }
            if let why = FileDrop.refusal(verdicts, tooBig: Attachments.tooBig) { show(why) }
            for url in scoped { url.stopAccessingSecurityScopedResource() }
            done()
        }
    }

    func attach(_ out: Outgoing, to project: String) {
        if let why = client?.attachments.upload(project: project, name: out.name, data: out.data, mime: out.mime, preview: out.small) { show(why) }
    }
}

struct Outgoing: Sendable {
    let name: String
    let data: Data
    let mime: String
    let small: Data?

    nonisolated static func read(_ url: URL, limit: Int64) async -> (verdict: FileDrop.Verdict, out: Self?) {
        let values = try? url.resourceValues(forKeys: [.fileSizeKey, .isDirectoryKey])
        let item = DroppedItem(size: Int64(values?.fileSize ?? 0), folder: values?.isDirectory ?? false)
        let verdict = FileDrop.verdict(item, limit: limit)
        guard verdict == .attach, let data = try? Data(contentsOf: url) else { return (verdict, nil) }
        let mime = UTType(filenameExtension: url.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
        #if os(iOS)
            let small = mime.hasPrefix("image/") ? UIImage(data: data).flatMap(Self.small) : nil
        #else
            let small: Data? = nil
        #endif
        return (verdict, Self(name: url.lastPathComponent, data: data, mime: mime, small: small))
    }

    #if os(iOS)
        nonisolated static func photo(_ data: Data, name: String) async -> Self? {
            guard let image = UIImage(data: data) else { return nil }
            return await photo(image, name: name)
        }

        nonisolated static func photo(_ image: UIImage, name: String) async -> Self? {
            guard let data = image.jpegData(compressionQuality: 0.85) else { return nil }
            return Self(name: name, data: data, mime: "image/jpeg", small: small(image))
        }

        static func name(_ part: Int, of all: Int) -> String {
            let stamp = DateFormatter()
            stamp.dateFormat = "yyyy-MM-dd HH.mm.ss"
            return "Photo \(stamp.string(from: Date()))\(all > 1 ? " \(part)" : "").jpg"
        }

        private nonisolated static func small(_ image: UIImage) -> Data? {
            let high = 320 * image.size.height / max(1, image.size.width)
            return image.preparingThumbnail(of: CGSize(width: 320, height: high))?.jpegData(compressionQuality: 0.7)
        }
    #endif
}

struct Adds: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @Binding var adding: Adding?
    var done: () -> Void = {}
    #if os(iOS)
        @State private var photos: [PhotosPickerItem] = []
    #endif

    private func shows(_ what: Adding) -> Binding<Bool> {
        Binding(get: { adding == what }, set: { if !$0, adding == what { adding = nil } })
    }

    func body(content: Content) -> some View {
        content
            .fileImporter(isPresented: shows(.files), allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
                guard case .success(let urls) = result, !urls.isEmpty else { return }
                model.attach(urls, to: project)
                done()
            }
            .sheet(isPresented: shows(.project)) {
                ProjectFilesSheet(project: project) { f in
                    client.attachments.reference(project: project, path: f.path, size: f.size, mime: f.mime)
                    adding = nil
                    done()
                }
            }
            #if os(iOS)
                .photosPicker(isPresented: shows(.photos), selection: $photos, matching: .images)
                .onChange(of: photos) { _, items in if !items.isEmpty { add(items) } }
                .fullScreenCover(isPresented: shows(.camera)) {
                    CameraPicker { image in
                        adding = nil
                        if let image { add(image) }
                    }
                    .ignoresSafeArea()
                }
            #endif
    }

    #if os(iOS)
        private func add(_ items: [PhotosPickerItem]) {
            photos = []
            Task { [model, project] in
                for (i, item) in items.enumerated() {
                    guard let data = try? await item.loadTransferable(type: Data.self) else { continue }
                    if let out = await Outgoing.photo(data, name: Outgoing.name(i + 1, of: items.count)) { model.attach(out, to: project) }
                }
            }
            done()
        }

        private func add(_ image: UIImage) {
            Task { [model, project] in
                if let out = await Outgoing.photo(image, name: Outgoing.name(1, of: 1)) { model.attach(out, to: project) }
            }
            done()
        }
    #endif
}

#if os(iOS)
    private struct CameraPicker: UIViewControllerRepresentable {
        let done: (UIImage?) -> Void

        func makeUIViewController(context: Context) -> UIImagePickerController {
            let picker = UIImagePickerController()
            picker.sourceType = .camera
            picker.delegate = context.coordinator
            return picker
        }

        func updateUIViewController(_ picker: UIImagePickerController, context: Context) {}

        func makeCoordinator() -> Coordinator { Coordinator(done) }

        @MainActor
        final class Coordinator: NSObject, UIImagePickerControllerDelegate, UINavigationControllerDelegate {
            let done: (UIImage?) -> Void

            init(_ done: @escaping (UIImage?) -> Void) { self.done = done }

            func imagePickerController(_ picker: UIImagePickerController, didFinishPickingMediaWithInfo info: [UIImagePickerController.InfoKey: Any]) {
                done(info[.originalImage] as? UIImage)
            }

            func imagePickerControllerDidCancel(_ picker: UIImagePickerController) { done(nil) }
        }
    }
#endif

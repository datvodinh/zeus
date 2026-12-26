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
    case photos, camera, files, project, model
    var id: String { rawValue }
}

extension AppModel {
    func attach(_ urls: [URL], to project: String) {
        var verdicts: [FileDrop.Verdict] = []
        for url in urls {
            let scoped = url.startAccessingSecurityScopedResource()
            defer { if scoped { url.stopAccessingSecurityScopedResource() } }
            let values = try? url.resourceValues(forKeys: [.fileSizeKey, .isDirectoryKey])
            let verdict = FileDrop.verdict(
                DroppedItem(size: Int64(values?.fileSize ?? 0), folder: values?.isDirectory ?? false), limit: Attachments.maxBytes)
            verdicts.append(verdict)
            guard verdict == .attach, let data = try? Data(contentsOf: url) else { continue }
            let mime = UTType(filenameExtension: url.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
            attach(data, named: url.lastPathComponent, mime: mime, to: project)
        }
        if let why = FileDrop.refusal(verdicts, tooBig: Attachments.tooBig) { show(why) }
    }

    func attach(_ data: Data, named name: String, mime: String, to project: String) {
        #if os(iOS)
            let image = mime.hasPrefix("image/") ? UIImage(data: data) : nil
            let small = image?.preparingThumbnail(of: CGSize(width: 320, height: 320 * (image?.size.height ?? 1) / max(1, image?.size.width ?? 1)))
            let preview = small?.jpegData(compressionQuality: 0.7)
        #else
            let preview: Data? = nil
        #endif
        if let why = client?.attachments.upload(project: project, name: name, data: data, mime: mime, preview: preview) { show(why) }
    }
}

struct Adds: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @Binding var adding: Adding?
    #if os(iOS)
        @State private var photos: [PhotosPickerItem] = []
    #endif

    private func shows(_ what: Adding) -> Binding<Bool> {
        Binding(get: { adding == what }, set: { if !$0, adding == what { adding = nil } })
    }

    func body(content: Content) -> some View {
        content
            .fileImporter(isPresented: shows(.files), allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
                if case .success(let urls) = result { model.attach(urls, to: project) }
            }
            .sheet(isPresented: shows(.project)) {
                ProjectFilesSheet(project: project) { f in
                    client.attachments.reference(project: project, path: f.path, size: f.size, mime: f.mime)
                    adding = nil
                }
            }
            #if os(iOS)
                .photosPicker(isPresented: shows(.photos), selection: $photos, matching: .images)
                .onChange(of: photos) { _, items in if !items.isEmpty { add(items) } }
                .fullScreenCover(isPresented: shows(.camera)) {
                    CameraPicker { image in
                        adding = nil
                        if let image { add(image, "") }
                    }
                    .ignoresSafeArea()
                }
            #endif
    }

    #if os(iOS)
        private func add(_ items: [PhotosPickerItem]) {
            photos = []
            Task {
                for (i, item) in items.enumerated() {
                    guard let data = try? await item.loadTransferable(type: Data.self), let image = UIImage(data: data) else { continue }
                    add(image, items.count > 1 ? " \(i + 1)" : "")
                }
            }
        }

        private func add(_ image: UIImage, _ mark: String) {
            guard let data = image.jpegData(compressionQuality: 0.85) else { return }
            let stamp = DateFormatter()
            stamp.dateFormat = "yyyy-MM-dd HH.mm.ss"
            model.attach(data, named: "Photo \(stamp.string(from: Date()))\(mark).jpg", mime: "image/jpeg", to: project)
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

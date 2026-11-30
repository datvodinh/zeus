import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI
import UniformTypeIdentifiers

#if os(iOS)
    import Photos
    import PhotosUI
#endif

/// Files in a message you sent, above your bubble: photos as thumbnails, other files as cards with their size.
struct SentFiles: View {
    @Environment(\.openFile) private var openFile
    let project: String
    let files: [FileRefVm]

    var body: some View {
        let images = files.filter { $0.mime.hasPrefix("image/") }
        let others = files.filter { !$0.mime.hasPrefix("image/") }
        VStack(alignment: .trailing, spacing: 6) {
            if !images.isEmpty {
                HStack(spacing: 6) {
                    ForEach(images, id: \.path) { f in
                        Button {
                            open(f)
                        } label: {
                            FileIcon(project: project, path: f.path, symbol: "photo", image: true, side: images.count == 1 ? 160 : 100)
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("sent-image")
                    }
                }
            }
            ForEach(others, id: \.path) { f in
                Button {
                    open(f)
                } label: {
                    HStack(spacing: 10) {
                        Image(systemName: FileWords.icon(name: f.path)).font(.scaled(size: 15, weight: .medium)).foregroundStyle(Theme.text2)
                        VStack(alignment: .leading, spacing: 1) {
                            Text((f.path as NSString).lastPathComponent).font(Theme.F.callout).foregroundStyle(Theme.text).lineLimit(1)
                            Text(FileWords.size(f.size)).font(Theme.mono(13)).foregroundStyle(Theme.text2)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 9)
                    .background(RoundedRectangle(cornerRadius: Theme.R.bubble, style: .continuous).fill(Theme.mac ? Theme.bg2 : Theme.bg3))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("sent-file")
            }
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
    }

    private func open(_ f: FileRefVm) { openFile?(FileOpen(project: project, path: f.path)) }
}

/// Files the coordinator points at, under its words: name, then folder and size; opens the file.
struct FileCards: View {
    @Environment(\.openFile) private var openFile
    let project: String
    let files: [FileRefVm]

    var body: some View {
        if !files.isEmpty {
            VStack(spacing: 8) {
                ForEach(files, id: \.path) { f in
                    Button {
                        openFile?(FileOpen(project: project, path: f.path))
                    } label: {
                        HStack(spacing: 12) {
                            FileIcon(project: project, path: f.path, symbol: FileWords.icon(name: f.path), image: f.mime.hasPrefix("image/"))
                            VStack(alignment: .leading, spacing: 2) {
                                Text((f.path as NSString).lastPathComponent).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1)
                                FileWords.line([FileWords.folder(f.path.contains("/") ? f.path : ""), f.size > 0 ? FileWords.size(f.size) : ""])
                                    .font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1)
                            }
                            Spacer(minLength: 6)
                            Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                        }
                        .padding(.horizontal, 12)
                        .frame(height: CGFloat(64).grown)
                        .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.bg2))
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("file-card")
                }
            }
        }
    }
}

/// The composer's tray: what goes with the next message. Uploads show a ring until done; a failed one shows a red ×
/// and retries on tap; × on the corner takes it out.
struct ComposerTray: View {
    @Environment(Client.self) private var client
    let project: String

    var body: some View {
        let items = client.attachments.tray(project)
        if !items.isEmpty {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    ForEach(items) { tile($0) }
                }
                .padding(.horizontal, 12)
                .padding(.top, 12)
            }
            .region("composer-tray")
        }
    }

    private func tile(_ it: Attachments.Item) -> some View {
        let shape = RoundedRectangle(cornerRadius: 12, style: .continuous)
        return ZStack(alignment: .topTrailing) {
            Group {
                if it.isImage {
                    ZStack {
                        shape.fill(Theme.fill3)
                        if let p = it.preview, let img = image(p) {
                            img.resizable().scaledToFill()
                        } else if !it.path.isEmpty {
                            FileIcon(project: project, path: it.path, symbol: "photo", image: true, side: 62)
                        }
                    }
                    .frame(width: 62, height: 62)
                    .clipShape(shape)
                } else {
                    HStack(spacing: 8) {
                        Image(systemName: FileWords.icon(name: it.name)).font(.scaled(size: 15, weight: .medium)).foregroundStyle(Theme.text2)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(it.name).font(Theme.F.footnote).foregroundStyle(Theme.text).lineLimit(1)
                            if it.size > 0 { Text(FileWords.size(it.size)).font(Theme.mono(12)).foregroundStyle(Theme.text2) }
                        }
                        .frame(maxWidth: 96, alignment: .leading)
                    }
                    .padding(.horizontal, 12)
                    .frame(height: 62)
                    .background(shape.fill(Theme.fill3))
                }
            }
            .overlay { state(it) }
            .onTapGesture { if case .failed = it.state { client.attachments.retry(it.id) } }
            Button {
                client.attachments.remove(it.id)
            } label: {
                Image(systemName: "xmark").font(.scaled(size: 9, weight: .heavy)).foregroundStyle(Theme.text)
                    .frame(width: 20, height: 20)
                    .background(Circle().fill(Theme.bg4))
            }
            .buttonStyle(.plain)
            .offset(x: 6, y: -6)
            .accessibilityLabel("Remove \(it.name)")
            .accessibilityIdentifier("tray-remove")
        }
        .padding(.top, 6)
        .padding(.trailing, 6)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(stateID(it))
    }

    @ViewBuilder
    private func state(_ it: Attachments.Item) -> some View {
        switch it.state {
        case .uploading(let p):
            ZStack {
                RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.bg.opacity(0.45))
                Circle().stroke(Theme.text.opacity(0.25), lineWidth: 3).frame(width: 26, height: 26)
                Circle().trim(from: 0, to: max(0.05, p)).stroke(Theme.text, style: StrokeStyle(lineWidth: 3, lineCap: .round))
                    .rotationEffect(.degrees(-90)).frame(width: 26, height: 26)
            }
        case .failed:
            ZStack {
                RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.bg.opacity(0.45))
                Image(systemName: "xmark").font(.scaled(size: 10, weight: .heavy)).foregroundStyle(Color.white)
                    .frame(width: 24, height: 24)
                    .background(Circle().fill(Theme.danger))
            }
            .accessibilityLabel("Upload failed, tap to retry")
        case .ready:
            EmptyView()
        }
    }

    private func stateID(_ it: Attachments.Item) -> String {
        switch it.state {
        case .uploading: "tray-uploading"
        case .failed: "tray-failed"
        case .ready: "tray-item"
        }
    }

    private func image(_ d: Data) -> Image? {
        #if os(iOS)
            UIImage(data: d).map { Image(uiImage: $0) }
        #else
            NSImage(data: d).map { Image(nsImage: $0) }
        #endif
    }
}

#if os(iOS)
    /// The composer's +: recent photos to tap, then Camera, Photos, Files and Project Files, and New Schedule. Add N
    /// Photos uploads the photos you tapped; everything else is added as you pick it. Files are up to 25 MB.
    struct AttachSheet: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.dismiss) private var dismiss
        let project: String

        @State private var recent: [PHAsset] = []
        @State private var picked: [String] = []
        @State private var photos: [PhotosPickerItem] = []
        @State private var showPhotos = false
        @State private var showFiles = false
        @State private var showCamera = false
        @State private var path: [String] = []

        var body: some View {
            NavigationStack(path: $path) {
                VStack(spacing: 14) {
                    if !recent.isEmpty { strip }
                    Group2 {
                        row("Camera", "camera", id: "attach-camera") { showCamera = true }
                            .disabled(!UIImagePickerController.isSourceTypeAvailable(.camera))
                        Sep()
                        row("Photos", "photo.on.rectangle", id: "attach-photos") { showPhotos = true }
                        Sep()
                        row("Files", "doc", id: "attach-files") { showFiles = true }
                        Sep()
                        row("Project Files", "folder", id: "attach-project-files") { path.append("") }
                    }
                    Group2 {
                        row("New Schedule", "calendar.badge.plus", id: "composer-new-schedule") {
                            dismiss()
                            nav.newScheduleProject = project
                            nav.newSchedule = true
                        }
                    }
                    Spacer(minLength: 0)
                    if !picked.isEmpty {
                        Button("Add \(picked.count) Photo\(picked.count == 1 ? "" : "s")") { addPicked() }
                            .buttonStyle(.pillLarge)
                            .accessibilityIdentifier("attach-add-photos")
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 14)
                .padding(.bottom, 8)
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
                .background(Theme.bg2.ignoresSafeArea())
                .toolbar(.hidden, for: .navigationBar)
                .navigationDestination(for: String.self) { p in
                    FilesScreen(
                        project: project, path: p,
                        pick: { e in
                            client.attachments.reference(project: project, path: e.path, size: e.size, mime: e.mime)
                            dismiss()
                        }, push: { path.append($0) }
                    )
                    .toolbar(.visible, for: .navigationBar)
                }
            }
            .sheetStyle()
            .presentationDetents([.medium, .large])
            .presentationDragIndicator(.visible)
            .region("attach-sheet")
            .photosPicker(isPresented: $showPhotos, selection: $photos, matching: .images)
            .onChange(of: photos) { _, items in
                guard !items.isEmpty else { return }
                Task { await addPhotos(items) }
            }
            .fileImporter(isPresented: $showFiles, allowedContentTypes: [.item], allowsMultipleSelection: true) { r in
                if case .success(let urls) = r { addFiles(urls) }
            }
            .fullScreenCover(isPresented: $showCamera) {
                CameraPicker { img in
                    showCamera = false
                    if let img { add(name: "Photo \(stamp()).jpg", image: img) }
                    dismiss()
                }
                .ignoresSafeArea()
            }
            .task { await loadRecent() }
        }

        private var strip: some View {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 6) {
                    ForEach(recent, id: \.localIdentifier) { a in
                        let on = picked.contains(a.localIdentifier)
                        Button {
                            if on { picked.removeAll { $0 == a.localIdentifier } } else { picked.append(a.localIdentifier) }
                        } label: {
                            AssetThumb(asset: a)
                                .frame(width: 78, height: 78)
                                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                                .overlay(alignment: .topTrailing) {
                                    Image(systemName: on ? "checkmark.circle.fill" : "circle")
                                        .font(.scaled(size: 20))
                                        .foregroundStyle(Theme.text)
                                        .padding(5)
                                }
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel(on ? "Photo, selected" : "Photo")
                        .accessibilityIdentifier("attach-recent")
                    }
                }
            }
            .frame(height: 78)
        }

        private func row(_ title: String, _ symbol: String, id: String, _ action: @escaping () -> Void) -> some View {
            Button(action: action) {
                HStack(spacing: 14) {
                    Image(systemName: symbol).font(.scaled(size: 16)).foregroundStyle(Theme.text2).frame(width: 24)
                    Text(title).font(Theme.F.body).foregroundStyle(Theme.text)
                    Spacer()
                }
                .padding(.horizontal, Theme.S.cell)
                .frame(minHeight: Theme.S.cellHeight)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier(id)
        }

        // MARK: adding

        private func loadRecent() async {
            var status = PHPhotoLibrary.authorizationStatus(for: .readWrite)
            if status == .notDetermined { status = await PHPhotoLibrary.requestAuthorization(for: .readWrite) }
            guard status == .authorized || status == .limited else { return }
            let opts = PHFetchOptions()
            opts.sortDescriptors = [NSSortDescriptor(key: "creationDate", ascending: false)]
            opts.fetchLimit = 24
            let r = PHAsset.fetchAssets(with: .image, options: opts)
            var out: [PHAsset] = []
            r.enumerateObjects { a, _, _ in out.append(a) }
            recent = out
        }

        private func addPicked() {
            let chosen = picked.compactMap { id in recent.first { $0.localIdentifier == id } }
            let names = chosen.map { PHAssetResource.assetResources(for: $0).first?.originalFilename ?? "Photo \(stamp()).jpg" }
            dismiss()
            Task {
                for (a, name) in zip(chosen, names) {
                    guard let d = await Self.imageData(a), let img = UIImage(data: d) else { continue }
                    add(name: name, image: img)
                }
            }
        }

        private static func imageData(_ a: PHAsset) async -> Data? {
            let opts = PHImageRequestOptions()
            opts.isNetworkAccessAllowed = true
            opts.deliveryMode = .highQualityFormat
            return await withCheckedContinuation { c in
                PHImageManager.default().requestImageDataAndOrientation(for: a, options: opts) { data, _, _, _ in c.resume(returning: data) }
            }
        }

        private func addPhotos(_ items: [PhotosPickerItem]) async {
            photos = []
            dismiss()
            for (i, it) in items.enumerated() {
                guard let d = try? await it.loadTransferable(type: Data.self), let img = UIImage(data: d) else { continue }
                add(name: "Photo \(stamp())\(items.count > 1 ? " \(i + 1)" : "").jpg", image: img)
            }
        }

        private func addFiles(_ urls: [URL]) {
            dismiss()
            for u in urls {
                let scoped = u.startAccessingSecurityScopedResource()
                defer { if scoped { u.stopAccessingSecurityScopedResource() } }
                let size = (try? u.resourceValues(forKeys: [.fileSizeKey]).fileSize).flatMap { $0 } ?? 0
                if Int64(size) > Attachments.maxBytes {
                    model.show(Attachments.tooBig)
                    continue
                }
                guard let d = try? Data(contentsOf: u) else { continue }
                let mime = UTType(filenameExtension: u.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
                let preview = mime.hasPrefix("image/") ? UIImage(data: d).flatMap(Self.preview) : nil
                if let why = client.attachments.upload(project: project, name: u.lastPathComponent, data: d, mime: mime, preview: preview) {
                    model.show(why)
                }
            }
        }

        /// Photos go up as JPEG (named .jpg), with a small preview for the tray.
        private func add(name: String, image: UIImage) {
            guard let d = image.jpegData(compressionQuality: 0.85) else { return }
            let base = (name as NSString).deletingPathExtension
            if let why = client.attachments.upload(project: project, name: base + ".jpg", data: d, mime: "image/jpeg", preview: Self.preview(image)) {
                model.show(why)
            }
        }

        private static func preview(_ img: UIImage) -> Data? {
            img.preparingThumbnail(of: CGSize(width: 160, height: 160 * img.size.height / max(1, img.size.width)))?.jpegData(compressionQuality: 0.7)
        }

        private func stamp() -> String {
            let f = DateFormatter()
            f.dateFormat = "yyyy-MM-dd HH.mm.ss"
            return f.string(from: Date())
        }
    }

    private struct AssetThumb: View {
        let asset: PHAsset
        @State private var image: UIImage?

        var body: some View {
            ZStack {
                Theme.fill3
                if let image { Image(uiImage: image).resizable().scaledToFill() }
            }
            .task(id: asset.localIdentifier) {
                let opts = PHImageRequestOptions()
                opts.deliveryMode = .highQualityFormat
                opts.isNetworkAccessAllowed = true
                image = await withCheckedContinuation { c in
                    PHImageManager.default().requestImage(
                        for: asset, targetSize: CGSize(width: 200, height: 200), contentMode: .aspectFill,
                        options: opts
                    ) { img, _ in c.resume(returning: img) }
                }
            }
        }
    }

    /// The camera, for one photo.
    private struct CameraPicker: UIViewControllerRepresentable {
        let done: (UIImage?) -> Void

        func makeUIViewController(context: Context) -> UIImagePickerController {
            let c = UIImagePickerController()
            c.sourceType = .camera
            c.delegate = context.coordinator
            return c
        }

        func updateUIViewController(_ c: UIImagePickerController, context: Context) {}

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

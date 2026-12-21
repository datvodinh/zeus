import ClientKit
import DesignSystem
import PDFKit
import SwiftUI

/// A file full screen: close on the left, its name, More on the right, and "who · version · time · size" under the
/// bar. Markdown reads at chat size, code and text in wrapped mono, a PDF scrolls with a page counter, an image fits
/// and zooms. Ask in Chat puts the file in the composer; a conflict copy offers Delete Copy and Use This One.
struct FileViewer: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss
    let target: FileOpen

    @State private var entry: Protocol_V1_FileEntry?
    @State private var version: Int32 = 0
    @State private var file: URL?
    @State private var data: Data?
    @State private var err = ""
    @State private var versions = false
    @State private var moving = false
    @State private var renaming = false
    @State private var newName = ""
    @State private var busy = false

    private var path: String { entry?.path ?? target.path }
    private var name: String { (path as NSString).lastPathComponent }
    private var ext: String { (name as NSString).pathExtension.lowercased() }
    private var readOnly: Bool { entry?.readOnly == true || path == "README.md" || path.hasPrefix("memory/") }
    private var deleted: Bool { path.hasPrefix(".trash/") }
    private var conflict: Bool { !(entry?.conflictOf.isEmpty ?? true) }
    /// A project with a repository keeps its history in git: no Versions here, and a delete has no trash to undo from.
    private var inGit: Bool { !(model.projects.first { $0.id == target.project }?.repository.isEmpty ?? true) }

    var body: some View {
        NavigationStack {
            content
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Theme.bg.ignoresSafeArea())
                .safeAreaInset(edge: .top, spacing: 0) { status }
                .safeAreaInset(edge: .bottom, spacing: 0) { bottom }
                .navigationTitle(name)
                .inlineTitle()
                .toolbar {
                    ToolbarItem(placement: .principal) {
                        Text(name)
                            .font(.scaled(size: 17, weight: .semibold))
                            .foregroundStyle(Theme.text)
                            .lineLimit(1)
                            .truncationMode(.middle)
                            .frame(maxWidth: 240)
                    }
                    ToolbarItem(placement: .cancellationAction) {
                        Button {
                            dismiss()
                        } label: {
                            Image(systemName: "xmark")
                        }
                        .accessibilityLabel("Close")
                        .accessibilityIdentifier("file-close")
                    }
                    ToolbarItem(placement: .primaryAction) { more }
                }
        }
        .region("file-viewer")
        .sheet(isPresented: $versions) {
            FileVersionsSheet(project: target.project, path: path, current: entry?.version ?? 0) { v in
                versions = false
                Task { await show(v) }
            }
        }
        .sheet(isPresented: $moving) {
            FileMoveSheet(project: target.project, path: path) { dir in
                moving = false
                Task { await move(to: dir.isEmpty ? name : "\(dir)/\(name)") }
            }
        }
        .alert("Rename", isPresented: $renaming) {
            TextField("Name", text: $newName).accessibilityIdentifier("file-rename-field")
            Button("Cancel", role: .cancel) {}
            Button("Rename") {
                let n = newName.trimmingCharacters(in: .whitespaces)
                let dir = (path as NSString).deletingLastPathComponent
                if !n.isEmpty, n != name { Task { await move(to: dir.isEmpty ? n : "\(dir)/\(n)") } }
            }
        }
        .task {
            entry = target.entry
            version = target.version
            if entry == nil { await findEntry() }
            await download()
        }
    }

    // MARK: bars

    private var status: some View {
        let e = entry
        let v = version > 0 ? version : (e?.version ?? 0)
        let words: [String] =
            e.map { e in
                let who = conflict ? ["Conflict copy", e.who] : [e.who]
                return who + [FileWords.trail(e.path), v > 1 ? "v\(v)" : "", FileWords.when(e.modifiedMs), FileWords.size(e.size)]
            } ?? []
        return HStack(spacing: 4) {
            if conflict { Image(systemName: "square.on.square").font(.scaled(size: 11, weight: .semibold)).accessibilityHidden(true) }
            FileWords.line(words, size: 14).lineLimit(1)
        }
        .font(Theme.F.status)
        .foregroundStyle(Theme.text2)
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, 8)
        .frame(maxWidth: .infinity)
        .background(Theme.bg)
        .accessibilityIdentifier("file-status")
    }

    @ViewBuilder
    private var bottom: some View {
        HStack(spacing: 10) {
            if conflict {
                Button("Delete Copy") { Task { await resolve("original") } }
                    .buttonStyle(.pillLarge)
                    .accessibilityIdentifier("file-delete-copy")
                Button("Use This One") { Task { await resolve("copy") } }
                    .buttonStyle(.pillLarge)
                    .accessibilityIdentifier("file-use-copy")
            } else if !deleted {
                if kind == .none, let file {
                    ShareLink(item: file) { Text("Share") }
                        .buttonStyle(.pillLarge)
                        .accessibilityIdentifier("file-share")
                }
                Button("Ask in Chat", action: ask)
                    .buttonStyle(.pillLarge)
                    .accessibilityIdentifier("file-ask")
            }
        }
        .fixedSize()
        .disabled(busy)
        .padding(.bottom, Theme.S.ctaBottom)
        .padding(.top, 8)
    }

    private var more: some View {
        Menu {
            if let file {
                ShareLink(item: file) { Label("Share", systemImage: "square.and.arrow.up") }
            }
            if !deleted, !inGit {
                Button {
                    versions = true
                } label: {
                    Label("Versions", systemImage: "clock")
                }
                .accessibilityIdentifier("file-versions")
            }
            if !readOnly, !deleted {
                Button {
                    newName = name
                    renaming = true
                } label: {
                    Label("Rename", systemImage: "doc")
                }
                .accessibilityIdentifier("file-rename")
                Button {
                    moving = true
                } label: {
                    Label("Move", systemImage: "folder")
                }
                .accessibilityIdentifier("file-move")
                Section {
                    Button(role: .destructive) {
                        Task { await delete() }
                    } label: {
                        Label("Delete", systemImage: "trash")
                    }
                    .accessibilityIdentifier("file-delete")
                }
            }
        } label: {
            Image(systemName: "ellipsis")
        }
        .accessibilityLabel("More")
        .accessibilityIdentifier("file-more")
    }

    // MARK: content

    private enum Kind { case markdown, text, pdf, image, none }

    private var kind: Kind {
        guard let data else { return .none }
        if ["md", "markdown"].contains(ext) { return .markdown }
        if ext == "pdf" { return .pdf }
        if entry?.isImage == true || ["png", "jpg", "jpeg", "gif", "webp", "heic"].contains(ext) { return .image }
        let mime = entry?.mime ?? ""
        let texty =
            mime.hasPrefix("text/") || mime.contains("json") || mime.contains("xml") || mime.contains("javascript")
            || ["csv", "txt", "log", "json", "yaml", "yml", "toml", "go", "rs", "swift", "ts", "tsx", "js", "py", "sh", "sql", "html", "css"].contains(ext)
        if texty, data.count < 2 << 20, String(data: data, encoding: .utf8) != nil { return .text }
        return .none
    }

    @ViewBuilder
    private var content: some View {
        if data == nil, err.isEmpty {
            Dots(size: 6, ink: Theme.text2)
        } else if !err.isEmpty {
            StateView(scene: .error, title: "Couldn\u{2019}t open \(name)", button: "Try Again", buttonID: "try-again", glass: true) {
                await download()
            }
        } else if let data {
            switch kind {
            case .markdown:
                MarkdownDoc(text: String(decoding: data, as: UTF8.self), line: target.line)
            case .text:
                TextDoc(text: String(decoding: data, as: UTF8.self), line: target.line)
            case .pdf:
                PDFDoc(data: data)
            case .image:
                ZoomImage(data: data, name: name)
            case .none:
                VStack(spacing: 18) {
                    FileIcon(project: target.project, path: path, symbol: "doc.text", side: 88)
                    Text("No preview for .\(ext.isEmpty ? "file" : ext)")
                        .font(.scaled(size: 22, weight: .semibold))
                        .foregroundStyle(Theme.text)
                }
                .accessibilityIdentifier("file-no-preview")
            }
        }
    }

    // MARK: loading

    private func findEntry() async {
        let dir = (target.path as NSString).deletingLastPathComponent
        guard
            let list = try? await client.call(
                .filesList(
                    .with {
                        $0.project = target.project
                        $0.prefix = dir
                    }), { if case .files(let x) = $0 { x.files } else { nil } })
        else { return }
        entry = list.first { $0.path == target.path }
    }

    private func show(_ v: Int32) async {
        version = v == entry?.version ? 0 : v
        data = nil
        await download()
    }

    private func download() async {
        err = ""
        let v = version > 0 ? version : (entry?.version ?? 0)
        let local = FileLink.local(target.project, path, version: v)
        if v > 0, let d = try? Data(contentsOf: local) {
            file = local
            data = d
            return
        }
        guard let url = FileLink.raw(client.base, target.project, path, version: version) else { return }
        do {
            let (d, res) = try await URLSession.shared.data(from: url)
            let code = (res as? HTTPURLResponse)?.statusCode ?? 200
            guard code < 400 else { throw BrokerError(code == 404 ? "It\u{2019}s no longer there." : "The server isn\u{2019}t responding.") }
            try? FileManager.default.createDirectory(at: local.deletingLastPathComponent(), withIntermediateDirectories: true)
            try? d.write(to: local)
            file = local
            data = d
        } catch {
            if let d = try? Data(contentsOf: local) {
                file = local
                data = d
            } else {
                err = error.localizedDescription
            }
        }
    }

    // MARK: actions

    private func ask() {
        client.attachments.reference(project: target.project, path: path, size: entry?.size ?? 0, mime: entry?.mime ?? "")
        dismiss()
        nav.returnToChat(target.project)
        nav.focusComposer += 1
    }

    private func move(to: String) async {
        busy = true
        defer { busy = false }
        do {
            let e = try await client.call(
                .fileMove(
                    .with {
                        $0.project = target.project
                        $0.from = path
                        $0.to = to
                    }), { if case .file(let x) = $0 { x } else { nil } })
            entry = e
            model.show(to.hasSuffix("/" + name) || to == name ? "Moved" : "Renamed")
        } catch {
            model.show(AppModel.cause(error))
        }
    }

    private func delete() async {
        let p = path
        let project = target.project
        do {
            try await client.send(
                .fileDelete(
                    .with {
                        $0.project = project
                        $0.path = p
                    }))
            dismiss()
            if inGit {
                model.show("Deleted")
                return
            }
            model.show("Deleted", action: "Undo") { [client] in
                Task {
                    _ = try? await client.send(
                        .fileRestore(
                            .with {
                                $0.project = project
                                $0.path = p
                            }))
                }
            }
        } catch {
            model.show(AppModel.cause(error))
        }
    }

    private func resolve(_ keep: String) async {
        busy = true
        defer { busy = false }
        do {
            _ = try await client.call(
                .conflictResolve(
                    .with {
                        $0.project = target.project
                        $0.copyPath = path
                        $0.keep = keep
                    }), { if case .file(let x) = $0 { x } else { nil } })
            dismiss()
            model.show(keep == "copy" ? "Using the copy" : "Copy deleted")
        } catch {
            model.show(AppModel.cause(error))
        }
    }
}

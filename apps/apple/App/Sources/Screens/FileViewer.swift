import ClientKit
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
                        Button { dismiss() } label: { Image(systemName: "xmark") }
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
        let words: [String] = e.map { e in
            let who = conflict ? ["Conflict copy", e.who] : [e.who]
            return who + [FileWords.trail(e.path), v > 1 ? "v\(v)" : "", FileWords.when(e.modifiedMs), FileWords.size(e.size)]
        } ?? []
        return HStack(spacing: 4) {
            if conflict { Image(systemName: "square.on.square").font(.scaled(size: 11, weight: .semibold)) }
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
            if !deleted {
                Button { versions = true } label: { Label("Versions", systemImage: "clock") }
                    .accessibilityIdentifier("file-versions")
            }
            if !readOnly, !deleted {
                Button {
                    newName = name
                    renaming = true
                } label: { Label("Rename", systemImage: "doc") }
                    .accessibilityIdentifier("file-rename")
                Button { moving = true } label: { Label("Move", systemImage: "folder") }
                    .accessibilityIdentifier("file-move")
                Section {
                    Button(role: .destructive) { Task { await delete() } } label: { Label("Delete", systemImage: "trash") }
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
        let texty = mime.hasPrefix("text/") || mime.contains("json") || mime.contains("xml") || mime.contains("javascript")
            || ["csv", "txt", "log", "json", "yaml", "yml", "toml", "go", "rs", "swift", "ts", "tsx", "js", "py", "sh", "sql", "html", "css"].contains(ext)
        if texty, data.count < 2 << 20, String(data: data, encoding: .utf8) != nil { return .text }
        return .none
    }

    @ViewBuilder
    private var content: some View {
        if data == nil, err.isEmpty {
            ProgressView().tint(Theme.text2)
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
                ZoomImage(data: data)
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
        guard let list = try? await client.call(.filesList(.with {
            $0.project = target.project
            $0.prefix = dir
        }), { if case .files(let x) = $0 { x.files } else { nil } }) else { return }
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
        let underChat = nav.panel == target.project
        dismiss()
        nav.panel = nil
        if !underChat { nav.open(.chat(target.project)) }
        nav.focusComposer += 1
    }

    private func move(to: String) async {
        busy = true
        defer { busy = false }
        do {
            let e = try await client.call(.fileMove(.with {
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
            try await client.send(.fileDelete(.with {
                $0.project = project
                $0.path = p
            }))
            dismiss()
            model.show("Deleted", action: "Undo") { [client] in
                Task {
                    _ = try? await client.send(.fileRestore(.with {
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
            _ = try await client.call(.conflictResolve(.with {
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

// MARK: documents

/// Markdown in blocks (headings, lists, code, paragraphs) at chat size; scrolls to the block holding `line`.
private struct MarkdownDoc: View {
    let text: String
    var line = 0

    private struct Block: Identifiable {
        enum Kind { case h1, h2, h3, code, para }
        let id: Int
        let kind: Kind
        let text: String
    }

    var body: some View {
        let blocks = parse()
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    ForEach(blocks) { b in block(b).id(b.id) }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 12)
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .onAppear {
                guard line > 0, let b = blocks.last(where: { $0.id <= line }) else { return }
                proxy.scrollTo(b.id, anchor: .top)
            }
        }
        .accessibilityIdentifier("file-markdown")
    }

    @ViewBuilder
    private func block(_ b: Block) -> some View {
        switch b.kind {
        case .h1: Text(inline(b.text)).font(Theme.F.title2).foregroundStyle(Theme.text)
        case .h2: Text(inline(b.text)).font(Theme.F.title3).foregroundStyle(Theme.text)
        case .h3: Text(inline(b.text)).font(Theme.F.headline).foregroundStyle(Theme.text)
        case .code:
            Text(b.text)
                .font(Theme.F.code)
                .foregroundStyle(Theme.text)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(14)
                .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.bg2))
        case .para:
            Text(inline(b.text)).font(Theme.F.chat).lineSpacing(5).foregroundStyle(Theme.text)
        }
    }

    private func inline(_ s: String) -> AttributedString {
        (try? AttributedString(markdown: s, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(s)
    }

    private func parse() -> [Block] {
        var out: [Block] = []
        var para: [String] = []
        var start = 0
        var code: [String]?
        func flush() {
            if !para.isEmpty { out.append(Block(id: start, kind: .para, text: para.joined(separator: "\n"))) }
            para = []
        }
        for (i, raw) in text.components(separatedBy: "\n").enumerated() {
            let n = i + 1
            let l = raw.trimmingCharacters(in: .whitespaces)
            if var c = code {
                if l.hasPrefix("```") {
                    out.append(Block(id: start, kind: .code, text: c.joined(separator: "\n")))
                    code = nil
                } else {
                    c.append(raw)
                    code = c
                }
                continue
            }
            if l.hasPrefix("```") {
                flush()
                start = n
                code = []
            } else if l.isEmpty {
                flush()
            } else if let m = l.wholeMatch(of: /(#{1,6})\s+(.*)/) {
                flush()
                out.append(Block(id: n, kind: m.1.count == 1 ? .h1 : m.1.count == 2 ? .h2 : .h3, text: String(m.2)))
            } else {
                if para.isEmpty { start = n }
                let item = l.wholeMatch(of: /[-*+]\s+(.*)/).map { "\u{2022} " + $0.1 } ?? l
                para.append(item)
            }
        }
        if let c = code { out.append(Block(id: start, kind: .code, text: c.joined(separator: "\n"))) }
        flush()
        return out
    }
}

/// Code and text in wrapped mono, line by line; scrolls to `line`.
private struct TextDoc: View {
    let text: String
    var line = 0

    var body: some View {
        let lines = text.components(separatedBy: "\n")
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 2) {
                    ForEach(Array(lines.enumerated()), id: \.offset) { i, l in
                        Text(l.isEmpty ? " " : l)
                            .font(Theme.F.code)
                            .foregroundStyle(Theme.text)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(i + 1 == line ? Theme.fill3 : Color.clear)
                            .id(i + 1)
                    }
                }
                .textSelection(.enabled)
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 12)
            }
            .onAppear { if line > 0 { proxy.scrollTo(line, anchor: .center) } }
        }
        .accessibilityIdentifier("file-text")
    }
}

/// A PDF scrolling top to bottom, with "1 / 6" that fades a second after the page changes.
private struct PDFDoc: View {
    let data: Data
    @State private var page = 1
    @State private var pages = 1
    @State private var shown = true

    var body: some View {
        PDFKitView(data: data, page: $page, pages: $pages)
            .overlay(alignment: .bottom) {
                Text("\(page) / \(pages)")
                    .font(Theme.mono(13, .medium))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 12)
                    .frame(height: 28)
                    .glassEffect(.regular, in: .capsule)
                    .padding(.bottom, 12)
                    .opacity(shown ? 1 : 0)
                    .animation(.easeOut(duration: 0.3), value: shown)
            }
            .task(id: page) {
                shown = true
                try? await Task.sleep(for: .seconds(1))
                if !Task.isCancelled { shown = false }
            }
            .accessibilityIdentifier("file-pdf")
    }
}

#if os(iOS)
private struct PDFKitView: UIViewRepresentable {
    let data: Data
    @Binding var page: Int
    @Binding var pages: Int

    func makeUIView(context: Context) -> PDFView {
        let v = PDFView()
        v.displayMode = .singlePageContinuous
        v.displayDirection = .vertical
        v.autoScales = true
        v.backgroundColor = .clear
        v.document = PDFDocument(data: data)
        NotificationCenter.default.addObserver(context.coordinator, selector: #selector(Coordinator.changed(_:)), name: .PDFViewPageChanged, object: v)
        let n = v.document?.pageCount ?? 1
        Task { @MainActor in pages = n }
        return v
    }

    func updateUIView(_ v: PDFView, context: Context) {}

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    @MainActor
    final class Coordinator: NSObject {
        let parent: PDFKitView
        init(_ p: PDFKitView) { parent = p }
        @objc func changed(_ n: Notification) {
            guard let v = n.object as? PDFView, let p = v.currentPage, let doc = v.document else { return }
            parent.page = doc.index(for: p) + 1
        }
    }
}
#else
private struct PDFKitView: NSViewRepresentable {
    let data: Data
    @Binding var page: Int
    @Binding var pages: Int

    func makeNSView(context: Context) -> PDFView {
        let v = PDFView()
        v.displayMode = .singlePageContinuous
        v.autoScales = true
        v.document = PDFDocument(data: data)
        let n = v.document?.pageCount ?? 1
        Task { @MainActor in pages = n }
        return v
    }

    func updateNSView(_ v: PDFView, context: Context) {}
}
#endif

/// An image that fits the screen; pinch to zoom, double-tap to fill.
private struct ZoomImage: View {
    let data: Data
    @State private var scale: CGFloat = 1
    @State private var base: CGFloat = 1
    @State private var offset: CGSize = .zero
    @State private var last: CGSize = .zero
    @State private var fill = false

    var body: some View {
        GeometryReader { g in
            if let img = image {
                img.resizable()
                    .aspectRatio(contentMode: fill ? .fill : .fit)
                    .frame(width: g.size.width, height: g.size.height)
                    .clipped()
                    .scaleEffect(scale)
                    .offset(offset)
                    .gesture(MagnifyGesture()
                        .onChanged { scale = max(1, base * $0.magnification) }
                        .onEnded { _ in
                            base = scale
                            if scale == 1 { offset = .zero; last = .zero }
                        })
                    .simultaneousGesture(DragGesture()
                        .onChanged { v in
                            guard scale > 1 else { return }
                            offset = CGSize(width: last.width + v.translation.width, height: last.height + v.translation.height)
                        }
                        .onEnded { _ in last = offset })
                    .onTapGesture(count: 2) {
                        withAnimation(.snappy(duration: 0.25)) {
                            fill.toggle()
                            scale = 1
                            base = 1
                            offset = .zero
                            last = .zero
                        }
                    }
            }
        }
        .accessibilityIdentifier("file-image")
    }

    private var image: Image? {
        #if os(iOS)
        UIImage(data: data).map { Image(uiImage: $0) }
        #else
        NSImage(data: data).map { Image(nsImage: $0) }
        #endif
    }
}

// MARK: sheets

/// Every version of a file, newest first; tapping one opens it.
struct FileVersionsSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: String
    let path: String
    let current: Int32
    let open: (Int32) -> Void
    @State private var list: [Protocol_V1_FileVersion] = []
    @State private var loaded = false

    var body: some View {
        NavigationStack {
            Page(spacing: 22) {
                if loaded, list.isEmpty {
                    Text("Only this version").font(Theme.F.body).foregroundStyle(Theme.text2).frame(maxWidth: .infinity).padding(.top, 40)
                } else {
                    Group2 {
                        ForEach(Array(list.enumerated()), id: \.element.version) { i, v in
                            if i > 0 { Sep() }
                            Button { open(v.version) } label: {
                                HStack(spacing: 14) {
                                    VStack(alignment: .leading, spacing: 2) {
                                        HStack(spacing: 6) {
                                            Text("v\(v.version)").font(Theme.mono(17, .medium))
                                            if v.version == current { Text("Current").font(Theme.F.status).foregroundStyle(Theme.text2) }
                                        }
                                        .foregroundStyle(Theme.text)
                                        FileWords.line([FileWords.who(v.by), FileWords.when(v.atMs), FileWords.size(v.size)])
                                            .font(Theme.F.status).foregroundStyle(Theme.text2)
                                    }
                                    Spacer()
                                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                                }
                                .padding(.horizontal, Theme.S.cell)
                                .frame(height: CGFloat(68).grown)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("file-version")
                        }
                    }
                }
            }
            .navigationTitle("Versions")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button { dismiss() } label: { Image(systemName: "xmark") }.accessibilityLabel("Close")
                }
            }
        }
        .sheetStyle()
        .presentationDetents([.medium, .large])
        .region("file-versions-sheet")
        .task {
            list = (try? await client.call(.fileVersions(.with {
                $0.project = project
                $0.path = path
            }), { if case .fileVersions(let x) = $0 { x.versions } else { nil } })) ?? []
            loaded = true
        }
    }
}

/// The project's folders to move a file into.
struct FileMoveSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: String
    let path: String
    let move: (String) -> Void
    @State private var dirs: [String] = []

    var body: some View {
        let here = (path as NSString).deletingLastPathComponent
        NavigationStack {
            Page(spacing: 22) {
                Group2 {
                    ForEach(Array(([""] + dirs).enumerated()), id: \.element) { i, d in
                        if i > 0 { Sep() }
                        Button { move(d) } label: {
                            HStack(spacing: 14) {
                                FileIcon(project: project, path: d, symbol: "folder")
                                Text(d.isEmpty ? "Root" : d).font(Theme.F.body).foregroundStyle(Theme.text).lineLimit(1)
                                Spacer()
                                if d == here { Image(systemName: "checkmark").foregroundStyle(Theme.text2) }
                            }
                            .padding(.horizontal, Theme.S.cell)
                            .frame(height: CGFloat(68).grown)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .disabled(d == here)
                        .accessibilityIdentifier("file-move-to")
                    }
                }
            }
            .navigationTitle("Move")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button { dismiss() } label: { Image(systemName: "xmark") }.accessibilityLabel("Close")
                }
            }
        }
        .sheetStyle()
        .presentationDetents([.medium, .large])
        .task {
            let all: [Protocol_V1_FileEntry] = (try? await client.call(.filesList(.with {
                $0.project = project
                $0.recursive = true
            }), { if case .files(let x) = $0 { x.files } else { nil } })) ?? []
            var set = Set<String>()
            for f in all where !f.path.hasPrefix(".trash/") && !f.path.hasPrefix("memory/") {
                var d = (f.path as NSString).deletingLastPathComponent
                while !d.isEmpty {
                    set.insert(d)
                    d = (d as NSString).deletingLastPathComponent
                }
            }
            dirs = set.sorted { $0.localizedCaseInsensitiveCompare($1) == .orderedAscending }
        }
    }
}

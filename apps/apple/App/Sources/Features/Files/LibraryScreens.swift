import ClientKit
import DesignSystem
import SwiftUI

#if os(iOS)
    import QuickLook
#endif

private struct LibraryItem: Identifiable {
    var project: String
    var item: Protocol_V1_OutputItem
    var id: String { "\(item.thread):\(item.output.id):\(item.output.name)" }
    var o: Protocol_V1_Output { item.output }
    var isImage: Bool { o.name.range(of: #"\.(png|jpe?g|webp|gif)$"#, options: [.regularExpression, .caseInsensitive]) != nil }
}

private enum LibraryFilter: String, CaseIterable {
    case all = "All"
    case files = "Files"
    case prs = "PRs"
}

/// Every output threads made (PRs, files, screenshots), for one project or all of them.
struct LibraryScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    let project: String?
    var embedded = false
    @State private var items: [LibraryItem] = []
    @State private var loaded = false
    @State private var failed: String?
    @State private var query = ""
    @State private var filter = LibraryFilter.all
    @State private var preview: URL?

    var body: some View {
        let ids = project.map { [$0] } ?? model.projects.map(\.id)
        let list =
            items
            .filter { filter == .all || (filter == .prs ? $0.o.kind == "pr" : $0.o.kind != "pr") }
            .filter { query.isEmpty || $0.o.name.localizedCaseInsensitiveContains(query) }
            .sorted { $0.item.createdMs > $1.item.createdMs }
        let failure = failed.map { cause in
            Connectivity.shared.pathOK
                ? LoadFailure(title: "Couldn\u{2019}t load Library", cause: cause) { await load(ids) }
                : LoadFailure(title: "You\u{2019}re offline", cause: "", retry: { await load(ids) }, offline: true)
        }
        Loading(ready: loaded, failed: loaded ? nil : failure) {
            if items.isEmpty {
                StateView(scene: .files, title: "No files yet")
            } else if list.isEmpty {
                StateView(scene: query.isEmpty ? .files : .search, title: query.isEmpty ? "No files yet" : "No results for \u{201C}\(query)\u{201D}")
            } else {
                ScrollView {
                    LazyVGrid(
                        columns: [GridItem(.adaptive(minimum: Theme.mac ? 200 : 150), spacing: Theme.mac ? 18 : 12)],
                        alignment: .leading, spacing: Theme.mac ? 18 : 20
                    ) {
                        ForEach(list) { it in
                            Button {
                                open(it)
                            } label: {
                                tile(it)
                            }
                            .buttonStyle(.card)
                            .accessibilityIdentifier("library-tile")
                        }
                    }
                    .padding(.horizontal, Theme.mac ? 24 : Theme.S.edge)
                    .padding(.vertical, 8)
                    .region("library-grid")
                }
                .refreshable { await load(ids) }
            }
        } skeleton: {
            GridSkeleton(header: true)
        }
        .screen()
        .libraryChrome(embedded ? nil : (project, model.project(project ?? "")?.name))
        .searchable(!embedded, text: $query)
        .toolbar {
            if !embedded, !items.isEmpty {
                ToolbarItem(placement: .primaryAction) { FilterMenu(value: $filter, all: .all) }
            }
        }
        .sheet(item: $preview) { FilePreview(url: $0) }
        .task(id: ids.joined(separator: ",")) {
            restore(ids)
            await load(ids)
        }
    }

    private func tile(_ it: LibraryItem) -> some View {
        let shape = RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous)
        let ext = it.o.kind == "pr" ? "PR" : (it.o.name.split(separator: ".").last.map { $0.uppercased() } ?? "")
        return VStack(alignment: .leading, spacing: 0) {
            ZStack {
                shape.fill(Theme.bg2)
                if it.isImage, let u = url(it.o) {
                    AsyncImage(url: u) { img in
                        img.resizable().scaledToFill()
                    } placeholder: {
                        Color.clear
                    }
                } else {
                    Text(ext.count <= 4 ? ext : "")
                        .font(Theme.mono(17, .medium))
                        .foregroundStyle(Theme.text2)
                }
            }
            .aspectRatio(16 / 10, contentMode: .fit)
            .clipShape(shape)
            Text(it.o.name).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1).padding(.top, 9)
            Text(it.item.threadTitle).font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1).padding(.top, 2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func url(_ o: Protocol_V1_Output) -> URL? {
        guard !o.url.isEmpty, !o.url.hasPrefix("schedule:") else { return nil }
        if let u = URL(string: o.url), u.scheme != nil { return u }
        return model.broker.flatMap { URL(string: o.url, relativeTo: $0)?.absoluteURL }
    }

    private func open(_ it: LibraryItem) {
        if let m = it.o.url.wholeMatch(of: /schedule:([^:]+):(.+)/) {
            nav.open(.scheduleRun(it.project, String(m.1), String(m.2)))
        } else if let u = url(it.o) {
            if let b = model.broker, u.host == b.host { preview = u } else { openURL(u) }
        } else {
            nav.open(.thread(it.item.thread))
        }
    }

    /// Cache first: the last lists from disk, when every project in scope has one.
    private func restore(_ ids: [String]) {
        guard !loaded, let broker = model.broker, model.debugState != "cold", model.debugState != "error" else { return }
        let cache = DiskCache(broker: broker)
        var out: [LibraryItem] = []
        for id in ids {
            guard let r = cache.readMessage("outputs-\(id).pb", as: Protocol_V1_Outputs.self) else { return }
            out += r.outputs.filter { $0.hasOutput }.map { LibraryItem(project: id, item: $0) }
        }
        items = out
        loaded = true
    }

    private func load(_ ids: [String]) async {
        if model.debugState == "cold" { return }
        if model.debugState == "slow", !loaded { try? await Task.sleep(for: AppModel.slow) }
        if model.debugState == "error" {
            failed = "The server isn\u{2019}t responding."
            return
        }
        failed = nil
        var out: [LibraryItem] = []
        let cache = model.broker.map { DiskCache(broker: $0) }
        for id in ids {
            do {
                let r = try await client.call(.outputList(.with { $0.project = id }), { if case .outputs(let x) = $0 { x } else { nil } })
                cache?.writeMessage("outputs-\(id).pb", r)
                out += r.outputs.filter { $0.hasOutput }.map { LibraryItem(project: id, item: $0) }
            } catch {
                if !loaded { failed = AppModel.cause(error) }
                return
            }
        }
        items = out
        loaded = true
    }
}

// swift-format-ignore: AvoidRetroactiveConformances
extension URL: @retroactive Identifiable {
    public var id: String { absoluteString }
}

/// A broker file, fetched with the session cookie, shown in place and shareable.
struct FilePreview: View {
    @Environment(\.dismiss) private var dismiss
    let url: URL
    @State private var file: URL?
    @State private var err = ""

    var body: some View {
        NavigationStack {
            Group {
                if let file {
                    #if os(iOS)
                        QuickLookView(url: file)
                    #else
                        if let img = NSImage(contentsOf: file) {
                            Image(nsImage: img).resizable().scaledToFit()
                        } else {
                            ScrollView { Text((try? String(contentsOf: file, encoding: .utf8)) ?? "").font(Theme.F.monoBody).textSelection(.enabled).padding() }
                        }
                    #endif
                } else if !err.isEmpty {
                    EmptyState(title: err)
                } else {
                    ProgressView()
                }
            }
            .navigationTitle(url.lastPathComponent)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Done") { dismiss() } }
                if let file { ToolbarItem(placement: .primaryAction) { ShareLink(item: file) } }
            }
        }
        .sheetSize(640, 480)
        .task {
            do {
                let (tmp, res) = try await URLSession.shared.download(from: url)
                guard (res as? HTTPURLResponse)?.statusCode ?? 200 < 400 else { throw BrokerError("Not found") }
                let name = (res.suggestedFilename?.isEmpty == false ? res.suggestedFilename! : url.lastPathComponent)
                let dest = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString).appendingPathComponent(name)
                try FileManager.default.createDirectory(at: dest.deletingLastPathComponent(), withIntermediateDirectories: true)
                try FileManager.default.moveItem(at: tmp, to: dest)
                file = dest
            } catch {
                err = error.localizedDescription
            }
        }
    }
}

#if os(iOS)
    struct QuickLookView: UIViewControllerRepresentable {
        let url: URL

        func makeUIViewController(context: Context) -> QLPreviewController {
            let c = QLPreviewController()
            c.dataSource = context.coordinator
            return c
        }

        func updateUIViewController(_ c: QLPreviewController, context: Context) {}

        func makeCoordinator() -> Source { Source(url: url) }

        final class Source: NSObject, QLPreviewControllerDataSource {
            let url: URL
            init(url: URL) { self.url = url }
            func numberOfPreviewItems(in controller: QLPreviewController) -> Int { 1 }
            func previewController(_ controller: QLPreviewController, previewItemAt index: Int) -> QLPreviewItem { url as NSURL }
        }
    }
#endif

/// Projects and threads by name. The iPhone's search tab; ⌘F elsewhere.
struct SearchScreen: View {
    var field = true
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    var body: some View {
        let k = nav.query.trimmingCharacters(in: .whitespaces)
        let ps = k.isEmpty ? [] : model.projects.filter { $0.name.localizedCaseInsensitiveContains(k) }
        let ts = k.isEmpty ? [] : Array(model.allThreads().filter { $0.title.localizedCaseInsensitiveContains(k) }.prefix(30))
        List {
            if !ps.isEmpty {
                Section("Projects") {
                    ForEach(ps, id: \.id) { p in
                        Button(p.name) { nav.open(.chat(p.id)) }
                            .foregroundStyle(Theme.text)
                            .accessibilityIdentifier("search-project")
                    }
                }
            }
            if !ts.isEmpty {
                Section("Threads") {
                    ForEach(ts) { t in
                        Button {
                            nav.open(.thread(t.id))
                        } label: {
                            LabeledContent(t.title, value: t.stateLine)
                        }
                        .foregroundStyle(Theme.text)
                        .accessibilityIdentifier("search-thread")
                    }
                }
            }
        }
        .boardForm()
        .overlay {
            if !k.isEmpty, ps.isEmpty, ts.isEmpty {
                StateView(scene: .search, title: "No results for \u{201C}\(k)\u{201D}").background(Theme.bg)
            }
        }
        .region("search")
        .navigationTitle("Search")
        .modifier(SearchField(on: field))
        .task(id: "chats") { await client.watching(model.projects.map { Streams.chat($0.id) }) }
    }
}

private struct SearchField: ViewModifier {
    let on: Bool
    @Environment(Nav.self) private var nav

    func body(content: Content) -> some View {
        @Bindable var nav = nav
        if on {
            content.searchable(text: $nav.query, prompt: "Projects and threads")
        } else {
            content
        }
    }
}

extension View {
    /// The Library's own title and connection capsule; inside a project's panel the panel keeps its own.
    @ViewBuilder fileprivate func libraryChrome(_ title: (project: String?, name: String?)?) -> some View {
        if let title {
            libraryTitle(title.project, title.name).inlineTitle().connectionCapsule()
        } else {
            self
        }
    }

    @ViewBuilder fileprivate func libraryTitle(_ project: String?, _ name: String?) -> some View {
        if let project {
            projectTabs(project, .library, title: name ?? "Library")
        } else {
            navigationTitle("Library")
        }
    }
}

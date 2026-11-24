import ClientKit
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

private enum LibraryFilter: String, CaseIterable, CustomStringConvertible {
    case all = "All", files = "Files", prs = "PRs"
    var description: String { rawValue }
}

/// Every output threads made (PRs, files, screenshots), for one project or all of them.
struct LibraryScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    let project: String?
    @State private var items: [LibraryItem] = []
    @State private var filter = LibraryFilter.all
    @State private var query = ""
    @State private var preview: URL?

    var body: some View {
        let ids = project.map { [$0] } ?? model.projects.map(\.id)
        let list = items
            .filter { filter == .all || (filter == .prs ? $0.o.kind == "pr" : $0.o.kind != "pr") }
            .filter { query.isEmpty || $0.o.name.localizedCaseInsensitiveContains(query) }
            .sorted { $0.item.createdMs > $1.item.createdMs }
        ScrollView {
            LazyVGrid(columns: [GridItem(.adaptive(minimum: 160), spacing: 12)], spacing: 12) {
                ForEach(list) { it in
                    Button { open(it) } label: { tile(it) }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("library-tile")
                }
            }
            .padding(16)
            .accessibilityIdentifier("library-grid")
        }
        .overlay { if list.isEmpty { EmptyState(title: "Nothing yet") } }
        .navigationTitle(project.flatMap { model.project($0)?.name } ?? "Library")
        .searchable(text: $query)
        .filterBar(LibraryFilter.allCases, $filter)
        .sheet(item: $preview) { FilePreview(url: $0) }
        .task(id: ids.joined(separator: ",")) { await load(ids) }
    }

    private func tile(_ it: LibraryItem) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            ZStack {
                RoundedRectangle(cornerRadius: 10).fill(Theme.surface2)
                if it.isImage, let u = url(it.o) {
                    AsyncImage(url: u) { img in img.resizable().scaledToFill() } placeholder: { Color.clear }
                } else {
                    Image(systemName: it.o.kind == "pr" ? "arrow.triangle.pull" : it.o.kind == "link" ? "link" : "doc")
                        .font(.title2)
                        .foregroundStyle(Theme.text2)
                }
            }
            .aspectRatio(4 / 3, contentMode: .fit)
            .clipShape(RoundedRectangle(cornerRadius: 10))
            Text(it.o.name).font(.subheadline.weight(.semibold)).lineLimit(1)
            Text(it.item.threadTitle).font(.caption).foregroundStyle(Theme.text2).lineLimit(1)
        }
        .padding(8)
        .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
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

    private func load(_ ids: [String]) async {
        var out: [LibraryItem] = []
        for id in ids {
            let r = try? await client.call(.outputList(.with { $0.project = id }), { if case .outputs(let x) = $0 { x } else { nil } })
            out += (r?.outputs ?? []).filter { $0.hasOutput }.map { LibraryItem(project: id, item: $0) }
        }
        items = out
    }
}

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
                        ScrollView { Text((try? String(contentsOf: file, encoding: .utf8)) ?? "").font(.system(.body, design: .monospaced)).textSelection(.enabled).padding() }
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
        .frame(minWidth: 640, minHeight: 480)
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
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""

    var body: some View {
        let k = query.trimmingCharacters(in: .whitespaces)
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
                        Button { nav.open(.thread(t.id)) } label: { LabeledContent(t.title, value: t.stateLine) }
                            .foregroundStyle(Theme.text)
                            .accessibilityIdentifier("search-thread")
                    }
                }
            }
        }
        .accessibilityIdentifier("search")
        .navigationTitle("Search")
        .searchable(text: $query, prompt: "Projects and threads")
        .task(id: "chats") { await client.watching(model.projects.map { Streams.chat($0.id) }) }
    }
}

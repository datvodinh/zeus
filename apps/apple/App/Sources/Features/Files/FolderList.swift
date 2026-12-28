import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct FolderList: View {
    @Environment(Client.self) private var client
    let project: String
    let folder: String
    @State private var words = ""
    @State private var all = false
    @State private var seen: Set<String>?
    @State private var fresh: Set<String> = []

    private static let many = 8
    private static let shown = 5
    private static let names = [
        ("memory/rules.md", "Rules"), ("memory/commitments.md", "Promises"), ("memory/knowledge.md", "Knowledge")
    ]

    private var query: FileQuery { FileQuery(project: project, prefix: folder) }
    private var newest: FileQuery? { folder.isEmpty ? .newest(project) : nil }
    private var newer: [Protocol_V1_FileEntry]? { newest.map { FilesStore.shared.list($0) } ?? [] }

    var body: some View {
        let list = FilesStore.shared.list(query)
        let artifacts = folder.isEmpty ? client.chat(project).artifacts.sorted { $0.updatedMs > $1.updatedMs } : []
        let why = FilesStore.shared.failed(query)
        Group {
            if list == nil, !why.isEmpty, artifacts.isEmpty {
                Nothing("Couldn\u{2019}t load Files", mood: .error, size: 128) {
                    Text(why).words(.sub).foregroundStyle(Theme.text2).multilineTextAlignment(.center)
                }
                .region("files-failed")
            } else {
                Loading(ready: FilesStore.shared.answered(query, newest)) {
                    shown(list ?? [], artifacts)
                } skeleton: {
                    ThreadBones(marked: true)
                }
            }
        }
        .screen()
        .onChange(of: list.flatMap { a in newer.map { Self.marks(a + $0) } }, initial: true) { _, now in light(now) }
        .task(id: fresh) {
            guard !fresh.isEmpty else { return }
            try? await Task.sleep(for: .seconds(2))
            if !Task.isCancelled { withAnimation(.fade) { fresh = [] } }
        }
    }

    @ViewBuilder private func shown(_ list: [Protocol_V1_FileEntry], _ artifacts: [ArtifactVm]) -> some View {
        if folder.isEmpty {
            root(list, artifacts)
        } else if list.isEmpty {
            Nothing("Nothing in this folder", item: "books", size: 128).region("files-empty")
        } else {
            Listed { if folder == "memory" { memory(list) } else { rows(FileOrder.inside(list)) } }
                .refreshable { await again() }
                .region("files-folder")
        }
    }

    @ViewBuilder private func group(_ head: String, _ list: [Protocol_V1_FileEntry], first: Bool = false, id: String? = nil) -> some View {
        if !list.isEmpty {
            ListHead(head, first: first)
            rows(list, id: id)
        }
    }

    private func rows(_ list: [Protocol_V1_FileEntry], id: String? = nil) -> some View {
        ForEach(list.map { (key: "\(id ?? "file") \($0.path)", e: $0) }, id: \.key) { one in
            FileItem(project: project, e: one.e, fresh: fresh.contains(Self.mark(one.e)), id: id)
        }
    }

    @ViewBuilder private func memory(_ list: [Protocol_V1_FileEntry]) -> some View {
        ForEach(Self.names, id: \.0) { path, name in
            if let e = list.first(where: { $0.path == path }) { FileItem(project: project, e: e, title: name) }
        }
        rows(list.filter { e in !Self.names.contains { $0.0 == e.path } })
    }

    @ViewBuilder private func root(_ list: [Protocol_V1_FileEntry], _ artifacts: [ArtifactVm]) -> some View {
        let q = words.trimmingCharacters(in: .whitespacesAndNewlines)
        let inside = list.reduce(artifacts.count) { $0 + ($1.isDir ? Int($1.childCount) : 1) }
        if inside == 0, list.isEmpty {
            Empty("No files yet", project: project, item: "books").region("files-empty")
        } else {
            Listed {
                if inside > Self.many {
                    SearchField(text: $words, prompt: "Search Files", id: "files-search")
                        .padding(.horizontal, RowSpace.side)
                        .padding(.top, Kit.wide ? RowSpace.high : 0)
                        .padding(.bottom, Kit.pick(10, pad: 8, mac: 8))
                }
                if q.isEmpty {
                    whole(list, artifacts)
                } else {
                    FileFinds(project: project, words: q, artifacts: artifacts.filter { $0.title.localizedCaseInsensitiveContains(q) })
                }
            }
            .scrollDismissesKeyboard(.interactively)
            .refreshable { await again() }
            .region("files-root")
        }
    }

    @ViewBuilder private func whole(_ list: [Protocol_V1_FileEntry], _ artifacts: [ArtifactVm]) -> some View {
        let recent = FileOrder.recent(newer ?? [])
        let few = !all && artifacts.count > Self.shown + 1
        group("Recent", recent, first: true, id: "file-recent")
        group("Folders", FileOrder.folders(list), first: recent.isEmpty)
        if !artifacts.isEmpty { ListHead("Artifacts") }
        ForEach(few ? Array(artifacts.prefix(Self.shown)) : artifacts, id: \.name) { ArtifactItem(a: $0) }
        if few { More(artifacts.count - Self.shown, icons: true) { all = true }.accessibilityIdentifier("files-more-artifacts") }
        group("Files", FileOrder.files(list))
        Results(project: project)
        if let trash = list.first(where: { $0.path == ".trash" }) { FileItem(project: project, e: trash).padding(.top, 18) }
    }

    private func again() async { await FilesStore.shared.load(query, and: newest, client) }

    private static func mark(_ e: Protocol_V1_FileEntry) -> String { "\(e.path)@\(e.version)" }
    private static func marks(_ list: [Protocol_V1_FileEntry]) -> Set<String> { Set(list.filter { !$0.isDir }.map(mark)) }

    private func light(_ now: Set<String>?) {
        guard let now else { return }
        if let seen { fresh = now.subtracting(seen) }
        seen = now
    }
}

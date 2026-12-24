import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct FilesList: View {
    private enum Made: Identifiable {
        case artifact(ArtifactVm)
        case file(Protocol_V1_FileEntry)

        var id: String {
            switch self {
            case .artifact(let a): "a:\(a.name)"
            case .file(let e): "f:\(e.path)"
            }
        }

        var at: Int64 {
            switch self {
            case .artifact(let a): a.updatedMs
            case .file(let e): e.modifiedMs
            }
        }
    }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var seen: Set<String>?
    @State private var fresh: Set<String> = []

    private var query: FileQuery { .newest(project) }

    var body: some View {
        let files = FilesStore.shared.list(query)
        let made = newest(files ?? [])
        let away = client.fleet().host(of: model.project(project))?.online == false
        let why = FilesStore.shared.failed(query)
        Group {
            if made.isEmpty, !why.isEmpty, !away {
                Nothing("Couldn\u{2019}t load Files", look: model.look(project), mood: .error) {
                    Text(why).words(.sub).foregroundStyle(Theme.text2).multilineTextAlignment(.center)
                }
                .region("files-failed")
            } else {
                Loading(ready: files != nil || !made.isEmpty || away) {
                    if made.isEmpty {
                        Empty("No files yet", project: project, item: "books") { if files?.isEmpty == false { all } }.region("files-empty")
                    } else {
                        list(made, whole: files != nil)
                    }
                } skeleton: {
                    if Kit.wide { ThreadBones(count: 4) } else { TileBones() }
                }
            }
        }
        .screen()
        .loads(query)
        .onChange(of: files?.map { "\($0.path)@\($0.version)" }, initial: true) { _, now in lights(now, files ?? []) }
        .task(id: fresh) {
            guard !fresh.isEmpty else { return }
            try? await Task.sleep(for: .seconds(2))
            if !Task.isCancelled { withAnimation(.fade) { fresh = [] } }
        }
    }

    private func list(_ made: [Made], whole: Bool) -> some View {
        Listed(spacing: Kit.wide ? 2 : 0) {
            if Kit.wide {
                ForEach(made) { item($0) }
            } else {
                FileGrid { ForEach(made) { item($0) } }.padding(.horizontal, 16)
            }
            if whole { all.padding(.top, Kit.pick(24, pad: 16, mac: 14)).padding(.horizontal, Kit.pick(16, pad: 12, mac: 12)) }
        }
        .refreshable { await FilesStore.shared.load(query, client) }
        .region("files-list")
    }

    @ViewBuilder private func item(_ m: Made) -> some View {
        switch m {
        case .artifact(let a): ArtifactMade(a: a)
        case .file(let e): FileItem(project: project, e: e, shape: .made, fresh: fresh.contains(e.path))
        }
    }

    private var all: some View {
        Button("All Files") { nav.open(.files(project, "")) }
            .buttonStyle(Kit.wide ? .quiet : .quiet.wide)
            .accessibilityIdentifier("all-files")
    }

    private func newest(_ files: [Protocol_V1_FileEntry]) -> [Made] {
        let own = files.filter { !$0.isDir && !$0.isFixed }.map(Made.file)
        return Array((client.chat(project).artifacts.map(Made.artifact) + own).sorted { $0.at > $1.at }.prefix(24))
    }

    private func lights(_ now: [String]?, _ files: [Protocol_V1_FileEntry]) {
        guard let now else { return }
        if let seen {
            let lit = files.filter { !seen.contains("\($0.path)@\($0.version)") }.map(\.path)
            if !lit.isEmpty { fresh = Set(lit) }
        }
        seen = Set(now)
    }
}

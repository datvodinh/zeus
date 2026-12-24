import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct TrashList: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String

    private var query: FileQuery { .trash(project) }

    var body: some View {
        let list = FilesStore.shared.list(query)
        Loading(ready: list != nil) {
            if let list, !list.isEmpty {
                List {
                    ForEach(list.sorted { $0.deletedMs > $1.deletedMs }, id: \.path) { row($0) }
                }
                .listStyle(.plain)
                .environment(\.defaultMinListRowHeight, 0)
                .contentMargins(.bottom, 40, for: .scrollContent)
                .scrollContentBackground(.hidden)
            } else {
                Nothing("Nothing was deleted", size: 128)
            }
        } skeleton: {
            ThreadBones(count: 3)
        }
        .region("files-trash")
        .loads(query)
    }

    private func row(_ e: Protocol_V1_FileEntry) -> some View {
        Button {
            nav.open(.file(FileSpot(project: project, path: e.path)))
        } label: {
            ThreadLines(title: Text(verbatim: e.name), line: Text(verbatim: FileWords.line([FileWords.who(e.by), left(e)]))) { EmptyView() }
        }
        .buttonStyle(.row(Kit.wide ? Kit.now.radius.row : 0))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("file-row")
        .modifier(BareRow())
        .swipeActions(edge: .trailing) {
            Button("Restore") { restore(e) }.tint(Theme.bg4).accessibilityIdentifier("file-swipe-restore")
        }
        .contextMenu {
            Button("Restore") { restore(e) }.accessibilityIdentifier("hold-restore")
            Section {
                Button("Delete Now", role: .destructive) { model.remove(e, from: project) }.accessibilityIdentifier("hold-delete-now")
            }
        }
    }

    private func left(_ e: Protocol_V1_FileEntry) -> String {
        let days = FileOrder.daysLeft(e.deletedMs, now: Fmt.nowMs())
        return "\(Fmt.count(days, "day")) left"
    }

    private func restore(_ e: Protocol_V1_FileEntry) {
        Task {
            guard await model.restore(e.path, in: project) else { return }
            model.show("\(FileWords.base(e.path)) is back")
            await FilesStore.shared.load(query, client)
        }
    }
}

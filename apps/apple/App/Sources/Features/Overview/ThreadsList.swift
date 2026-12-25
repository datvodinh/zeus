import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadsList: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: String
    @State private var all = false
    private static let shown = 5

    private var query: FileQuery { .newest(project) }

    var body: some View {
        let chat = client.chat(project)
        let asked = Set(chat.items.openQuestions.map(\.thread))
        let groups = groups(chat.threads, asked)
        Loading(ready: chat.loaded, failed: client.loadFailure("the threads", loaded: chat.loaded, model: model)) {
            if chat.threads.isEmpty {
                Empty("No threads yet", project: project, item: "pencil").screen()
            } else {
                list(groups, asked, chat.artifacts)
            }
        } skeleton: {
            ThreadBones(marked: !Kit.wide)
        }
        .region("threads-grid")
        .loads(query)
    }

    private func list(_ groups: [(group: ThreadGroup, threads: [ThreadVm])], _ asked: Set<String>, _ artifacts: [ArtifactVm]) -> some View {
        let files = Dictionary(grouping: (FilesStore.shared.list(query) ?? []).filter { !$0.isDir && !$0.isFixed }, by: \.by.threadID)
        return Listed {
            ForEach(groups, id: \.group) { group, threads in
                let few = group == .done && !all && threads.count > Self.shown + 1
                ListHead(group.rawValue, count: threads.count, first: group == groups.first?.group)
                ForEach(few ? Array(threads.prefix(Self.shown)) : threads, id: \.id) { t in
                    OverviewThread(t: t, asked: asked.contains(t.id), artifacts: artifacts.filter { $0.thread == t.id }, files: files[t.id] ?? [])
                }
                if few { More(threads.count - Self.shown) { all = true }.accessibilityIdentifier("overview-more-done") }
            }
        }
        .animation(.settle, value: groups.map { "\($0.group) \($0.threads.map(\.id))" })
        .refreshable { await client.refresh([Streams.chat(project)]) }
    }

    private func groups(_ threads: [ThreadVm], _ asked: Set<String>) -> [(group: ThreadGroup, threads: [ThreadVm])] {
        let sorted = Dictionary(grouping: threads.sorted { $0.updatedMs > $1.updatedMs }) { ThreadGroup($0.phase(asked: asked.contains($0.id))) }
        return ThreadGroup.allCases.compactMap { group in sorted[group].map { (group, $0) } }
    }
}

private struct OverviewThread: View {
    @Environment(Client.self) private var client
    let t: ThreadVm
    let asked: Bool
    let artifacts: [ArtifactVm]
    let files: [Protocol_V1_FileEntry]

    var body: some View {
        let run = Kit.wide ? nil : client.liveRun(t, asked: asked)
        let made = run != nil || !artifacts.isEmpty || !files.isEmpty
        VStack(alignment: .leading, spacing: 0) {
            ThreadRow(t: t, asked: asked, marked: !Kit.wide).modifier(HoldsThread(t: t, asked: asked))
            if made {
                ThreadMade(t: t, run: run, artifacts: artifacts, files: files)
                    .padding(.leading, Kit.pick(16 + RowIcon.wide + RowIcon.gap, pad: 16, mac: 12))
                    .padding(.trailing, Kit.pick(16, pad: 16, mac: 12))
                    .padding(.top, Kit.pick(-1, pad: 0, mac: 0))
                    .padding(.bottom, Self.under)
            }
        }
        .background(alignment: .topLeading) { if made, !Kit.wide { branch } }
        .geometryGroup()
        .modifier(WatchesRun(t: t, asked: asked))
    }

    private static var under: CGFloat { Kit.pick(12, pad: 10, mac: 7) }

    private var branch: some View {
        Branch()
            .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
            .frame(width: RowIcon.wide / 2 + RowIcon.gap - 6)
            .padding(.leading, 16 + RowIcon.wide / 2)
            .padding(.top, 11 + Role.strong.line + 7)
            .padding(.bottom, Self.under + ThreadMade.high / 2)
            .accessibilityHidden(true)
    }
}

private struct Branch: Shape {
    func path(in r: CGRect) -> Path {
        var path = Path()
        path.move(to: r.origin)
        path.addArc(tangent1End: CGPoint(x: r.minX, y: r.maxY), tangent2End: CGPoint(x: r.maxX, y: r.maxY), radius: 10)
        path.addLine(to: CGPoint(x: r.maxX, y: r.maxY))
        return path
    }
}

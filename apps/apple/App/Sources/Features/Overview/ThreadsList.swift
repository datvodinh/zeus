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
    @State private var room = Self.last
    /// The room of the list before, so that a new one has its rows at once.
    private static var last = CGSize(width: 392, height: 640)

    private var query: FileQuery { .newest(project) }

    var body: some View {
        let chat = client.chat(project)
        Loading(ready: chat.loaded, failed: client.loadFailure("the threads", loaded: chat.loaded, model: model)) {
            if chat.threads.isEmpty {
                Empty("No threads yet", project: project, item: "pencil").screen()
            } else {
                list(chat.threads, chat.items.asking, chat.artifacts)
            }
        } skeleton: {
            ThreadBones(marked: !Kit.wide)
        }
        .region("threads-grid")
    }

    private func list(_ threads: [ThreadVm], _ asking: Set<String>, _ artifacts: [ArtifactVm]) -> some View {
        let files = Dictionary(grouping: (FilesStore.shared.list(query) ?? []).filter { !$0.isDir && !$0.isFixed }, by: \.by.threadID)
        let newest = threads.sorted { $0.updatedMs > $1.updatedMs }
        let group: (ThreadVm) -> ThreadGroup = { ThreadGroup($0.phase(asked: asking.contains($0.id))) }
        let made = Set(files.keys).union(artifacts.map(\.thread))
        let fits = Kit.wide && !all ? ThreadGroup.fits(newest, room: room.height, sizes: ListHead.sizes, group: group) { high($0, made) } : ThreadGroup.least
        let lines = ThreadGroup.lines(newest, most: all ? nil : fits, group: group)
        return Listed {
            ForEach(lines) { line in
                switch line {
                case .head(let group, let count, let first): ListHead(group.rawValue, count: count, first: first)
                case .row(let t):
                    OverviewThread(t: t, asked: asking.contains(t.id), artifacts: artifacts.filter { $0.thread == t.id }, files: files[t.id] ?? [])
                case .more(let count): More(count) { all = true }.accessibilityIdentifier("overview-more-done")
                }
            }
        }
        .animation(.settle, value: lines.map(\.id))
        .refreshable { await client.refresh([Streams.chat(project)]) }
        .onGeometryChange(for: CGSize.self) {
            Kit.wide ? CGSize(width: ($0.size.width / 40).rounded() * 40, height: $0.size.height.rounded()) : .zero
        } action: { now in
            guard now != .zero, now != room else { return }
            Self.last = now
            withTransaction(\.disablesAnimations, true) { room = now }
        }
    }

    /// About as high as its row is, told from how long its line is: the rows out of sight are not laid out to be measured.
    private func high(_ t: ThreadVm, _ made: Set<String>) -> Double {
        let line = CGFloat(t.line().count) * Role.sub.size * 0.49
        let wide: CGFloat = room.width - Kit.pick(140, pad: 104, mac: 96)
        let words = ThreadLines<EmptyView, EmptyView>.high(lines: line > wide ? 2 : 1)
        return Double(made.contains(t.id) ? words + OverviewThread.made : words)
    }
}

private struct OverviewThread: View {
    @Environment(Client.self) private var client
    let t: ThreadVm
    let asked: Bool
    let artifacts: [ArtifactVm]
    let files: [Protocol_V1_FileEntry]

    var body: some View {
        // With the room of a desk the picture of a screen stands in the row itself (`ThreadFace`).
        let run = Kit.wide ? nil : client.liveRun(t, asked: asked)
        let made = run != nil || !artifacts.isEmpty || !files.isEmpty
        VStack(alignment: .leading, spacing: 0) {
            ThreadRow(t: t, asked: asked, marked: true).modifier(HoldsThread(t: t, asked: asked))
            if made, Kit.wide {
                ThreadMade(t: t, artifacts: artifacts, files: files)
                    .padding(.horizontal, RowSpace.side)
                    .padding(.top, 8 - RowSpace.high)
                    .padding(.bottom, RowSpace.high)
            } else if made {
                ThreadMade(t: t, run: run, artifacts: artifacts, files: files)
                    .padding(.leading, RowSpace.side + RowIcon.wide + RowIcon.gap)
                    .padding(.trailing, RowSpace.side)
                    .padding(.top, -1)
                    .padding(.bottom, Self.under)
            }
        }
        .background(alignment: .topLeading) { if made, !Kit.wide { branch } }
        .geometryGroup()
        .modifier(WatchesRun(t: t, asked: asked))
    }

    static var made: CGFloat { ThreadMade.high + (Kit.wide ? 8 : under - 1) }
    private static let under: CGFloat = 12

    private var branch: some View {
        Branch()
            .stroke(Theme.bg4, style: StrokeStyle(lineWidth: 2, lineCap: .round))
            .frame(width: RowIcon.wide / 2 + RowIcon.gap - 6)
            .padding(.leading, RowSpace.side + RowIcon.wide / 2)
            .padding(.top, RowSpace.high + Role.strong.line + 7)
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
